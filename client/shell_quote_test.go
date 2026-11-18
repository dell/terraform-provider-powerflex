/*
Copyright (c) 2024-2026 Dell Inc., or its subsidiaries. All Rights Reserved.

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

package client

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

var injectionPayloads = []string{
	"127.0.0.1; touch %s #",
	"127.0.0.1 && touch %s",
	"127.0.0.1 || touch %s",
	"127.0.0.1 | touch %s",
	"$(touch %s)",
	"`touch %s`",
	"x'; touch %s; echo '",
	"x\ntouch %s\n",
}

func TestShellQuoteNeutralisesInjection(t *testing.T) {
	for _, tpl := range injectionPayloads {
		marker := filepath.Join(t.TempDir(), "marker")
		payload := sprintfMarker(tpl, marker)
		out, err := exec.Command("sh", "-c", "printf %s "+ShellQuote(payload)).CombinedOutput()
		if err != nil {
			t.Fatalf("payload %q: %v", payload, err)
		}
		if string(out) != payload {
			t.Errorf("payload %q not preserved verbatim, got %q", payload, out)
		}
		if _, err := os.Stat(marker); err == nil {
			t.Errorf("payload %q executed a command", payload)
		}
	}
}

func TestRunWithDirQuotesDir(t *testing.T) {
	marker := filepath.Join(t.TempDir(), "marker")
	cmd := "cd " + ShellQuote("/tmp; touch "+marker+"; #") + " && true"
	_ = exec.Command("sh", "-c", cmd).Run()
	if _, err := os.Stat(marker); err == nil {
		t.Error("dir payload executed a command")
	}
}

func TestValidateWinArg(t *testing.T) {
	for _, ok := range []string{`C:\Program Files (x86)\EMC\scaleio\sdc\bin`, "10.0.0.1,10.0.0.2", "10.0.0.1+10.0.0.2", "mdm-1.example.com"} {
		if err := ValidateWinArg("x", ok); err != nil {
			t.Errorf("%q should be valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "C:\\x'; calc; '", "a&b", "a|b", "a;b", "$(x)", "`x`", "a\"b", "a\nb"} {
		if err := ValidateWinArg("x", bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func sprintfMarker(tpl, marker string) string {
	for i := 0; i+1 < len(tpl); i++ {
		if tpl[i] == '%' && tpl[i+1] == 's' {
			return tpl[:i] + marker + tpl[i+2:]
		}
	}
	return tpl
}

func TestValidateHost(t *testing.T) {
	for _, ok := range []string{"10.247.38.90", "::1", "mdm-1.example.com", "host"} {
		if err := ValidateHost("x", ok); err != nil {
			t.Errorf("%q should be valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "10.0.0.1; id", "a b", "$(id)", "`id`", "a|b", "a\nb", "-x;", "a_b'"} {
		if err := ValidateHost("x", bad); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
