/*
Copyright (c) 2026 Dell Inc. or its subsidiaries. All Rights Reserved.

Licensed under the Mozilla Public License Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

	http://mozilla.org/MPL/2.0/

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package helper

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"terraform-provider-powerflex/client"
	"terraform-provider-powerflex/powerflex/models"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// Regression tests for issue #132 (CWE-78). A fake SSH server runs every received command
// through a real /bin/sh, with stub scli/curl/rpm/dpkg/esxcli binaries that log their arguments.
// Each payload tries to create a marker file; the tests assert it never appears.

var injectionTemplates = []string{
	"10.0.0.1; touch MARK #",
	"10.0.0.1 && touch MARK",
	"10.0.0.1 || touch MARK",
	"10.0.0.1 | touch MARK",
	"$(touch MARK)",
	"`touch MARK`",
	"x'; touch MARK; echo '",
	"x\ntouch MARK",
}

const stubScript = `#!/bin/sh
name=$(basename "$0")
{ printf '%s' "$name"; for a in "$@"; do printf ' [%s]' "$a"; done; echo; } >> "$FAKE_LOG"
case "$name" in
scli)
  # Like the real scli: prompt for the password when --password is not given.
  case " $* " in *" --login "*) case " $* " in *" --password "*) ;; *) printf 'Enter user password: '; IFS= read -r pw; printf 'scli-password [%s]\n' "$pw" >> "$FAKE_LOG" ;; esac ;; esac
  # Mimic the real scli, which passes --management_system_ip to a shell itself (seen on 4.8.0.1).
  while [ $# -gt 0 ]; do [ "$1" = "--management_system_ip" ] && sh -c "true $2"; shift; done ;;
curl)
  case " $* " in *" -K - "*) printf 'curl-config [%s]\n' "$(cat)" >> "$FAKE_LOG" ;; esac ;;
rpm) [ "$1" = "-qa" ] && printf '%s\n' "$FAKE_PKG" ;;
dpkg) [ "$1" = "-l" ] && printf '%s\n' "$FAKE_PKG" ;;
esac
exit 0
`

type fakeSSH struct {
	host, port, hostKey string
	root, log, marker   string
	env                 []string
}

func newFakeSSH(t *testing.T) *fakeSSH {
	t.Helper()
	root := t.TempDir()
	bin := filepath.Join(root, "bin")
	if err := os.Mkdir(bin, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range []string{"scli", "curl", "rpm", "dpkg", "esxcli"} {
		if err := os.WriteFile(filepath.Join(bin, n), []byte(stubScript), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	_, priv, _ := ed25519.GenerateKey(rand.Reader)
	signer, err := ssh.NewSignerFromKey(priv)
	if err != nil {
		t.Fatal(err)
	}
	cfg := &ssh.ServerConfig{PasswordCallback: func(ssh.ConnMetadata, []byte) (*ssh.Permissions, error) { return nil, nil }}
	cfg.AddHostKey(signer)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	f := &fakeSSH{root: root, log: filepath.Join(root, "calls.log"), marker: filepath.Join(root, "pwned")}
	f.host, f.port, _ = net.SplitHostPort(ln.Addr().String())
	f.hostKey = base64.StdEncoding.EncodeToString(ssh.MarshalAuthorizedKey(signer.PublicKey()))
	f.env = append(os.Environ(), "PATH="+bin+":"+os.Getenv("PATH"), "FAKE_LOG="+f.log)

	// AddCertificate does not take a host key, so trust the fake server through known_hosts.
	home := filepath.Join(root, "home")
	_ = os.MkdirAll(filepath.Join(home, ".ssh"), 0o700)
	line := knownhosts.Line([]string{ln.Addr().String()}, signer.PublicKey())
	if err := os.WriteFile(filepath.Join(home, ".ssh", "known_hosts"), []byte(line+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("HOME", home)

	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go f.serve(c, cfg)
		}
	}()
	return f
}

func (f *fakeSSH) serve(c net.Conn, cfg *ssh.ServerConfig) {
	_, chans, reqs, err := ssh.NewServerConn(c, cfg)
	if err != nil {
		return
	}
	go ssh.DiscardRequests(reqs)
	for nc := range chans {
		ch, creqs, err := nc.Accept()
		if err != nil {
			continue
		}
		go func() {
			defer ch.Close()
			pty := false
			for req := range creqs {
				if req.Type == "pty-req" {
					pty = true
					_ = req.Reply(true, nil)
					continue
				}
				if req.Type != "exec" {
					_ = req.Reply(false, nil)
					continue
				}
				var p struct{ Command string }
				_ = ssh.Unmarshal(req.Payload, &p)
				_ = req.Reply(true, nil)
				cmd := exec.Command("sh", "-c", p.Command)
				cmd.Dir, cmd.Env = f.root, f.env
				cmd.Stdout, cmd.Stderr = ch, ch
				stdin, _ := cmd.StdinPipe()
				if err := cmd.Start(); err != nil {
					return
				}
				go func() {
					// A terminal turns the typed Enter (\r) into \n, as the real pty does.
					buf := make([]byte, 1024)
					for {
						n, rErr := ch.Read(buf)
						if pty {
							copy(buf[:n], strings.ReplaceAll(string(buf[:n]), "\r", "\n"))
						}
						if _, wErr := stdin.Write(buf[:n]); wErr != nil || rErr != nil {
							stdin.Close()
							return
						}
					}
				}()
				runErr := cmd.Wait()
				status := uint32(0)
				if ee, ok := runErr.(*exec.ExitError); ok {
					status = uint32(ee.ExitCode())
				}
				_, _ = ch.SendRequest("exit-status", false, ssh.Marshal(struct{ Status uint32 }{status}))
				return
			}
		}()
	}
}

func (f *fakeSSH) payloads() []string {
	var p []string
	for _, tpl := range injectionTemplates {
		p = append(p, strings.ReplaceAll(tpl, "MARK", f.marker))
	}
	return p
}

func (f *fakeSSH) assertNoInjection(t *testing.T, payload string) {
	t.Helper()
	if _, err := os.Stat(f.marker); err == nil {
		t.Errorf("payload %q executed an injected command", payload)
		os.Remove(f.marker)
	}
}

func (f *fakeSSH) calls() string {
	b, _ := os.ReadFile(f.log)
	os.Remove(f.log)
	return string(b)
}

func (f *fakeSSH) provisioner(t *testing.T) *client.SSHProvisioner {
	t.Helper()
	pw := "pw"
	p, err := client.NewSSHProvisioner(client.SSHProvisionerConfig{IP: f.host, Port: f.port, Username: "root", Password: &pw, HostKey: &f.hostKey}, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { p.Close() })
	return p
}

type mdmInfo map[string]string

func (f *fakeSSH) mdmObject(over mdmInfo) types.Object {
	v := mdmInfo{"ip": f.host, "ssh_username": "root", "ssh_password": "pw", "ssh_port": f.port,
		"management_ip": "10.0.0.1", "management_username": "admin", "management_password": "Password123!"}
	for k, val := range over {
		v[k] = val
	}
	typesMap, vals := map[string]attr.Type{}, map[string]attr.Value{}
	for k, val := range v {
		typesMap[k], vals[k] = types.StringType, types.StringValue(val)
	}
	o, _ := types.ObjectValue(typesMap, vals)
	return o
}

func TestAddCertificateCommandInjection(t *testing.T) {
	f := newFakeSSH(t)
	ctx := context.Background()

	// Hosts and user names are validated: payloads are rejected before any SSH connection or scli call.
	for _, field := range []string{"management_ip", "ip", "management_username", "ssh_username"} {
		for _, side := range []string{"destination", "source"} {
			for _, payload := range f.payloads() {
				plan := models.PeerMdmResourceModel{DestinationPrimaryMdmInfo: f.mdmObject(nil), SourcePrimaryMdmInfo: f.mdmObject(nil)}
				if side == "destination" {
					plan.DestinationPrimaryMdmInfo = f.mdmObject(mdmInfo{field: payload})
				} else {
					plan.SourcePrimaryMdmInfo = f.mdmObject(mdmInfo{field: payload})
				}
				err := AddCertificate(ctx, nil, plan)
				if err == nil || !strings.Contains(err.Error(), "invalid value for "+side+"_primary_mdm_information."+field) {
					t.Errorf("%s %s %q: expected validation error, got %v", side, field, payload, err)
				}
				f.assertNoInjection(t, payload)
				if c := f.calls(); c != "" {
					t.Errorf("%s %s %q: no remote command expected, got %s", side, field, payload, c)
				}
			}
		}
	}

	// Passwords are free text: they must be passed literally and never appear on a command line.
	for _, field := range []string{"management_password", "ssh_password"} {
		for _, payload := range f.payloads() {
			plan := models.PeerMdmResourceModel{DestinationPrimaryMdmInfo: f.mdmObject(mdmInfo{field: payload}), SourcePrimaryMdmInfo: f.mdmObject(mdmInfo{field: payload})}
			err := AddCertificate(ctx, nil, plan)
			f.assertNoInjection(t, payload)
			c := f.calls()
			if field == "management_password" && strings.Contains(payload, "\n") {
				if err == nil || !strings.Contains(err.Error(), "control characters") {
					t.Errorf("%s %q: expected control character error, got %v", field, payload, err)
				}
				continue
			}
			if err != nil {
				t.Errorf("%s %q: unexpected error %v", field, payload, err)
			}
			want := "scli-password [" + payload + "]"
			if field == "ssh_password" {
				want = "curl-config [user = " + client.CurlConfigQuote("root:"+payload) + "]"
			}
			if !strings.Contains(c, want) {
				t.Errorf("%s %q: password not passed literally, want %q in:\n%s", field, payload, want, c)
			}
			for _, line := range strings.Split(c, "\n") {
				if strings.HasPrefix(line, "scli [") || strings.HasPrefix(line, "curl [") {
					if strings.Contains(line, f.marker) || strings.Contains(line, "[--password]") || strings.Contains(line, "[--user]") {
						t.Errorf("%s %q: password on command line: %s", field, payload, line)
					}
				}
			}
		}
	}

	// Happy path: expected scli/curl sequence with valid input, and no password in any argument.
	if err := AddCertificate(ctx, nil, models.PeerMdmResourceModel{DestinationPrimaryMdmInfo: f.mdmObject(mdmInfo{"management_ip": "10.0.0.2"}), SourcePrimaryMdmInfo: f.mdmObject(nil)}); err != nil {
		t.Fatal(err)
	}
	c := f.calls()
	for _, want := range []string{
		"scli [--login] [--management_system_ip] [10.0.0.2] [--username] [admin]\n",
		"scli-password [Password123!]",
		"scli [--extract_root_ca] [--certificate_file] [10.0.0.2_root.pem]",
		"curl [--insecure] [-K] [-] [-T] [10.0.0.2_root.pem] [sftp://" + f.host + "/root/10.0.0.2_root.pem]",
		`curl-config [user = "root:pw"]`,
		"scli [--add_trusted_ca] [--certificate_file] [10.0.0.2_root.pem] [--comment] [Adding Peer Mdm 10.0.0.2_root.pem]",
	} {
		if !strings.Contains(c, want) {
			t.Errorf("missing expected call %q in:\n%s", want, c)
		}
	}
}

func (f *fakeSSH) sdcPlan(drvCfg string, mdms []string) models.SdcHostModel {
	s := types.StringType
	remote, _ := types.ObjectValue(map[string]attr.Type{"port": s, "user": s, "password": s, "private_key": s, "certificate": s, "host_key": s, "dir": s},
		map[string]attr.Value{"port": types.StringValue(f.port), "user": types.StringValue("root"), "password": types.StringValue("pw"),
			"private_key": types.StringNull(), "certificate": types.StringNull(), "host_key": types.StringValue(f.hostKey), "dir": types.StringNull()})
	var vals []attr.Value
	for _, m := range mdms {
		vals = append(vals, types.StringValue(m))
	}
	l, _ := types.ListValue(s, vals)
	return models.SdcHostModel{Remote: remote, Host: types.StringValue(f.host), LinuxDrvCfg: types.StringValue(drvCfg), MdmIPs: l}
}

func TestUpdateLinuxMdmsCommandInjection(t *testing.T) {
	f := newFakeSSH(t)
	ctx := context.Background()
	r := &SdcHostResource{}
	drvDir := filepath.Join(f.root, "drv cfg dir")
	if err := os.Mkdir(drvDir, 0o755); err != nil {
		t.Fatal(err)
	}
	drvCfg := "#!/bin/sh\n{ printf drv_cfg; for a in \"$@\"; do printf ' [%s]' \"$a\"; done; echo; } >> \"$FAKE_LOG\"\ncase \"$1\" in --query_mdms) echo 'IPs [0]-10.0.0.1 [1]-10.0.0.2'; cat \"$0.added\" 2>/dev/null;; --add_mdm) echo \"${2#--ip=}\" >> \"$0.added\";; esac\nexit 0\n"
	if err := os.WriteFile(filepath.Join(drvDir, "drv_cfg"), []byte(drvCfg), 0o755); err != nil {
		t.Fatal(err)
	}

	// Vector 2: linux_drv_cfg
	for _, payload := range f.payloads() {
		_ = r.UpdateLinuxMdms(ctx, f.sdcPlan(payload, nil))
		f.assertNoInjection(t, payload)
		f.calls()
	}

	// clusters_mdm_ips: rejected before any drv_cfg call uses them
	for _, payload := range f.payloads() {
		d := r.UpdateLinuxMdms(ctx, f.sdcPlan(drvDir, []string{payload}))
		if !d.HasError() {
			t.Errorf("mdm %q: expected validation error", payload)
		}
		f.assertNoInjection(t, payload)
		if c := f.calls(); strings.Contains(c, "--add_mdm") || strings.Contains(c, "--mod_mdm_ip") {
			t.Errorf("mdm %q: drv_cfg must not be called with it:\n%s", payload, c)
		}
	}

	// Happy path, including a drv_cfg directory containing spaces
	d := r.UpdateLinuxMdms(ctx, f.sdcPlan(drvDir, []string{"10.0.0.1,10.0.0.2", "10.0.1.1,10.0.1.2"}))
	if d.HasError() {
		t.Fatalf("unexpected diagnostics: %v", d)
	}
	c := f.calls()
	for _, want := range []string{"drv_cfg [--query_mdms]", "drv_cfg [--mod_mdm_ip] [--ip=10.0.0.1] [--new_mdm_ip=10.0.0.1,10.0.0.2]", "drv_cfg [--add_mdm] [--ip=10.0.1.1,10.0.1.2]"} {
		if !strings.Contains(c, want) {
			t.Errorf("missing expected call %q in:\n%s", want, c)
		}
	}
}

func TestDeleteSdcMaliciousPackageName(t *testing.T) {
	f := newFakeSSH(t)
	ctx := context.Background()
	r := &SdcHostResource{}
	p := f.provisioner(t)
	for _, payload := range f.payloads() {
		pkg := "EMC-ScaleIO-sdc-" + payload
		if strings.Contains(pkg, "\n") {
			continue // package names are read line by line
		}
		f.env = append(f.env, "FAKE_PKG="+pkg)
		for name, del := range map[string]func() bool{
			"rpm":  func() bool { return r.DeleteRhel(ctx, models.SdcHostModel{}, p).HasError() },
			"dpkg": func() bool { return r.DeleteUbuntu(ctx, models.SdcHostModel{}, p).HasError() },
		} {
			if del() {
				t.Errorf("%s %q: unexpected error", name, pkg)
			}
			f.assertNoInjection(t, pkg)
			if c := f.calls(); !strings.Contains(c, "["+pkg+"]") {
				t.Errorf("%s %q: package not removed as a single argument:\n%s", name, pkg, c)
			}
		}
		f.env = f.env[:len(f.env)-1]
	}
}

func TestEsxCliCommandInjection(t *testing.T) {
	f := newFakeSSH(t)
	esx := client.NewEsxCli(f.provisioner(t))
	for _, payload := range f.payloads() {
		_, _ = esx.SetModuleParameters("scini", map[string]string{"IoctlIniGuidStr": payload})
		_, _ = esx.SoftwareInstall(client.VibInstallCommand{ZipFile: payload})
		_, _ = esx.SoftwareRmv(payload)
		f.assertNoInjection(t, payload)
		c := f.calls()
		for _, want := range []string{"[-p] [IoctlIniGuidStr=" + payload + "]", "[-d] [" + payload + "]", "[-n] [" + payload + "]"} {
			if !strings.Contains(c, want) {
				t.Errorf("%q: expected %q in:\n%s", payload, want, c)
			}
		}
	}
}

func TestEsxiGUIDRejectedBeforeCommands(t *testing.T) {
	r := &SdcHostResource{}
	for _, guid := range []string{"abc IoctlMdmIPStr=1.2.3.4", `abc"; id; echo "`, "$(id)"} {
		d := r.updateMdms(context.Background(), models.SdcHostModel{}, models.SdcHostEsxiModel{GUID: types.StringValue(guid)}, nil, nil)
		if !d.HasError() {
			t.Errorf("guid %q: expected validation error", guid)
		}
	}
}

func TestValidateWinInputs(t *testing.T) {
	if err := validateWinInputs(`C:\Program Files\EMC\scaleio\sdc\bin`, []string{"10.0.0.1,10.0.0.2"}); err != nil {
		t.Errorf("valid input rejected: %v", err)
	}
	if validateWinInputs("", []string{"10.1.1.1(New-Item C:\\x)"}) == nil || validateWinInputs("", []string{"10.1.1.1,(calc)"}) == nil {
		t.Error("mdm containing a PowerShell subexpression should be rejected")
	}
	for _, payload := range []string{`C:\x'; calc; '`, "C:\\x & calc", "C:\\x | calc", "$(calc)", "`calc`", "C:\\x\"; calc"} {
		if validateWinInputs(payload, nil) == nil {
			t.Errorf("windows_drv_cfg %q should be rejected", payload)
		}
		if validateWinInputs("", []string{"10.0.0.1," + payload}) == nil {
			t.Errorf("mdm %q should be rejected", payload)
		}
	}
}
