/*
Copyright (c) 2024-2026 Dell Inc. or its subsidiaries. All Rights Reserved.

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
	"fmt"
	"io"
	"log"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

// SSHProvisionerConfig ssh provisioner config
type SSHProvisionerConfig struct {
	IP         string
	Port       string
	Username   string
	Password   *string
	PrivateKey *string
	CaCert     *string
	HostKey    *string
}

// getSSHConfig returns ssh config
func (config *SSHProvisionerConfig) getSSHConfig() (*ssh.ClientConfig, error) {
	// Use system known_hosts for secure host key validation by default
	homeDir, _ := os.UserHomeDir()
	knownHostsPath := filepath.Join(homeDir, ".ssh", "known_hosts")
	hostKeyCallback, err := knownhosts.New(knownHostsPath)

	// If known_hosts file is not found, we'll handle it below
	// Don't fail yet - user might provide explicit host_key
	knownHostsAvailable := (err == nil)

	sshConfig := &ssh.ClientConfig{
		User:            config.Username,
		HostKeyCallback: hostKeyCallback,
	}

	// password or private key
	if config.PrivateKey != nil {
		// if private key is specified, use it
		privateKey, err := decodeString(*config.PrivateKey)
		if err != nil {
			return nil, fmt.Errorf("error decoding private key: %w", err)
		}
		signer, err := ssh.ParsePrivateKey(privateKey)
		if err != nil {
			return nil, fmt.Errorf("error parsing private key: %w", err)
		}
		if config.CaCert != nil {
			// if CA cert is specified, use it
			certBytes, err := decodeString(*config.CaCert)
			if err != nil {
				return nil, fmt.Errorf("error decoding CA cert: %w", err)
			}
			certPk, _, _, _, err := ssh.ParseAuthorizedKey(certBytes)
			if err != nil { /* handle it */
				return nil, fmt.Errorf("error parsing CA cert: %w", err)
			}
			cert := certPk.(*ssh.Certificate)
			signer, err = ssh.NewCertSigner(cert, signer)
			if err != nil {
				return nil, fmt.Errorf("error creating cert signer with CA cert: %w", err)
			}
		}
		sshConfig.Auth = []ssh.AuthMethod{ssh.PublicKeys(signer)}
	} else if config.Password != nil {
		// if password is specified, use it
		pwd := *config.Password
		sshConfig.Auth = []ssh.AuthMethod{
			ssh.Password(pwd),
			ssh.KeyboardInteractive(PasswordOnlyKIC(pwd)),
		}
	} else {
		return nil, fmt.Errorf("password or private key must be specified")
	}

	// use fixed host key if provided (overrides known_hosts validation)
	if config.HostKey != nil {
		hostKey, err := decodeString(*config.HostKey)
		if err != nil {
			return nil, err
		}
		hostKeyPub, _, _, _, err := ssh.ParseAuthorizedKey(hostKey)
		if err != nil {
			return nil, err
		}
		sshConfig.HostKeyCallback = ssh.FixedHostKey(hostKeyPub)
	} else if !knownHostsAvailable {
		// No known_hosts file and no explicit host_key - this is a security issue
		return nil, fmt.Errorf("no known_hosts file found and no explicit host_key provided. Either provide a host_key parameter or ensure a known_hosts file exists")
	}
	sshConfig.SetDefaults()
	return sshConfig, nil
}

// Logger is an interface for logging
type Logger interface {
	Printf(string, ...any)
	Println(...any)
}

// SSHProvisioner ssh provisioner struct
type SSHProvisioner struct {
	sshClient *ssh.Client
	logger    Logger

	// in case we need to reconnect
	config *ssh.ClientConfig
	ip     string
}

// Close closes ssh connection
func (p *SSHProvisioner) Close() error {
	return p.sshClient.Close()
}

var (
	redactPassword = regexp.MustCompile(`--password\s+` + shellWord)
	redactUser     = regexp.MustCompile(`--user\s+` + shellWord)
	redactColon    = regexp.MustCompile(`:(\S+)`)
)

// sanitizeCommand masks possible passwords in a command before it is logged or returned in an error
func sanitizeCommand(cmd string) string {
	s := redactPassword.ReplaceAllString(cmd, "--password ****")
	s = redactUser.ReplaceAllString(s, "--user ****")
	return redactColon.ReplaceAllString(s, ":***")
}

// Run runs ssh command
func (p *SSHProvisioner) Run(cmd string) (string, error) {
	return p.RunWithStdin(cmd, "")
}

// RunWithStdin runs ssh command and writes stdin to its standard input.
// Use it to pass secrets so they do not appear on the remote command line.
func (p *SSHProvisioner) RunWithStdin(cmd, stdin string) (string, error) {
	sanitizedOutput := sanitizeCommand(cmd)
	p.logger.Printf("Running command: %s", sanitizedOutput)

	session, err := p.sshClient.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()
	if stdin != "" {
		session.Stdin = strings.NewReader(stdin)
	}
	output, err := session.CombinedOutput(cmd)
	if err != nil {
		return string(output), fmt.Errorf("failed to run command %s: %w", sanitizedOutput, err)
	}
	return string(output), nil
}

// RunWithPasswordPrompt runs ssh command in a pseudo-terminal and types secret at its first "password:" prompt.
// Use it for tools such as scli that only read passwords from a terminal, so the secret stays off the command line.
func (p *SSHProvisioner) RunWithPasswordPrompt(cmd, secret string) (string, error) {
	sanitizedOutput := sanitizeCommand(cmd)
	p.logger.Printf("Running command: %s", sanitizedOutput)

	session, err := p.sshClient.NewSession()
	if err != nil {
		return "", fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()
	if err := session.RequestPty("dumb", 40, 200, ssh.TerminalModes{ssh.ECHO: 0}); err != nil {
		return "", fmt.Errorf("failed to request pty: %w", err)
	}
	stdin, err := session.StdinPipe()
	if err != nil {
		return "", fmt.Errorf("failed to open stdin: %w", err)
	}
	pr, pw := io.Pipe()
	session.Stdout, session.Stderr = pw, pw
	if err := session.Start(cmd); err != nil {
		return "", fmt.Errorf("failed to run command %s: %w", sanitizedOutput, err)
	}
	var out strings.Builder
	done := make(chan struct{})
	go func() {
		defer close(done)
		buf, sent := make([]byte, 4096), false
		for {
			n, rErr := pr.Read(buf)
			out.Write(buf[:n])
			if !sent && strings.Contains(strings.ToLower(out.String()), "password:") {
				_, _ = stdin.Write([]byte(secret + "\r"))
				sent = true
			}
			if rErr != nil {
				return
			}
		}
	}()
	timer := time.AfterFunc(5*time.Minute, func() { _ = session.Close() })
	err = session.Wait()
	timer.Stop()
	_ = pw.Close()
	<-done
	output := strings.ReplaceAll(out.String(), "\r", "")
	if err != nil {
		return output, fmt.Errorf("failed to run command %s: %w", sanitizedOutput, err)
	}
	return output, nil
}

// RunWithDir runs ssh command with directory
func (p *SSHProvisioner) RunWithDir(dir, cmd string) (string, error) {
	return p.Run(fmt.Sprintf("cd %s && %s", ShellQuote(dir), cmd))
}

// RebootUnix reboots host
func (p *SSHProvisioner) RebootUnix() error {
	cmd := "reboot"
	p.logger.Printf("Running command: %s", cmd)
	session, err := p.sshClient.NewSession()
	if err != nil {
		return fmt.Errorf("failed to create session: %w", err)
	}
	defer session.Close()
	err = session.Start(cmd)
	if err != nil {
		return fmt.Errorf("failed to run reboot command: %w", err)
	}
	p.logger.Printf("Reboot Started")
	time.Sleep(10 * time.Second)
	_ = session.Close()
	p.logger.Printf("Waiting for host IP to be available")
	err = p.Ping()
	if err != nil {
		return fmt.Errorf("failed to ping host IP after reboot: %w", err)
	}
	time.Sleep(10 * time.Second)

	p.logger.Printf("Connecting to %s via ssh", p.ip)
	client, err := ssh.Dial("tcp", p.ip, p.config)
	if err != nil {
		return fmt.Errorf("failed to dial remote host: %w", err)
	}
	p.logger.Println("Connected")
	p.sshClient = client
	return nil
}

// GetLinesUnix get lines from string output from commands in Unix systems
func GetLinesUnix(op string) []string {
	lines := lineBreakRegex.Split(strings.TrimSpace(op), -1)
	for i := range lines {
		lines[i] = strings.TrimSpace(lines[i])
	}
	return lines
}

// UntarUnix untars Unix file using the tar utility
func (p *SSHProvisioner) UntarUnix(filename, dir string) ([]string, error) {
	op, err := p.Run(fmt.Sprintf("cd %s && tar -xvf %s", ShellQuote(dir), ShellQuote(filename)))
	if err != nil {
		return nil, fmt.Errorf("failed to untar file: %w: %s", err, op)
	}
	p.logger.Printf("Untar output: %s", op)
	lines := GetLinesUnix(op)
	return lines, nil
}

// ListDirUnix lists files in specified directory using the ls utility
func (p *SSHProvisioner) ListDirUnix(dir string, logOp bool) ([]string, error) {
	op, err := p.Run(fmt.Sprintf("ls %s", ShellQuote(dir)))
	if err != nil {
		return nil, fmt.Errorf("failed to run list directory command: %w: %s", err, op)
	}
	if logOp {
		p.logger.Printf("List Directory output: %s", op)
	}
	lines := GetLinesUnix(op)
	return lines, nil
}

// Ping pings host IP and returns error if not available
func (p *SSHProvisioner) Ping() error {
	hostIP := p.ip
	start := time.Now()
	for time.Since(start) < 10*time.Minute {
		p.logger.Printf("Checking for host IP to be available...")
		conn, err := net.DialTimeout("tcp", hostIP, 5*time.Second)
		if err == nil {
			p.logger.Printf("Host IP is available.\n")
			if err := conn.Close(); err != nil {
				p.logger.Println("[WARN] Failed to close TCP connection", err.Error())
			}
			return nil
		}
		time.Sleep(10 * time.Second)
	}
	return fmt.Errorf("failed to reach host IP %s within timeout", hostIP)
}

// NewSSHProvisioner creates new ssh provisioner
func NewSSHProvisioner(config SSHProvisionerConfig, logger Logger) (*SSHProvisioner, error) {
	if logger == nil {
		logger = log.Default()
	}
	logger.Printf("Parsing configuration")
	sshConfig, err := config.getSSHConfig()
	if err != nil {
		return nil, fmt.Errorf("error parsing ssh configuration: %w", err)
	}
	if config.Port == "" {
		config.Port = "22"
	}
	logger.Printf("Connecting to %s", config.IP)
	address := net.JoinHostPort(config.IP, config.Port)
	client, err := ssh.Dial("tcp", address, sshConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to dial remote host: %w", err)
	}
	logger.Println("Connected")
	return &SSHProvisioner{
		sshClient: client,
		logger:    logger,
		config:    sshConfig,
		ip:        address,
	}, nil
}

// PasswordOnlyKIC - An ssh.KeyboardInteractiveChallenge that returns the password for every question
func PasswordOnlyKIC(password string) ssh.KeyboardInteractiveChallenge {
	return func(user, instruction string, questions []string, echos []bool) ([]string, error) {
		// Just send the password back for all questions
		answers := make([]string, len(questions))
		for i := range questions {
			answers[i] = password
		}

		return answers, nil
	}
}
