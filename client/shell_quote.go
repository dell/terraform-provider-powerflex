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
	"net"
	"regexp"
	"strings"
)

// shellWord matches one (possibly ShellQuote-quoted) shell word, used for log redaction.
const shellWord = `(?:'[^']*'|\\.|[^\s'\\])+`

var hostnameRegex = regexp.MustCompile(`^[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?(\.[A-Za-z0-9]([A-Za-z0-9-]{0,61}[A-Za-z0-9])?)*$`)

var winSafeArgRegex = regexp.MustCompile(`^[A-Za-z0-9 _.,:+()\\/-]+$`)

var usernameRegex = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9._@\\-]{0,127}$`)

var unixPathRegex = regexp.MustCompile(`^/[A-Za-z0-9._/ +-]*$`)

var guidRegex = regexp.MustCompile(`^[0-9A-Fa-f-]{1,64}$`)

// ValidateUsername rejects anything but a conservative user name (letters, digits, '.', '_', '@', '-', '\').
func ValidateUsername(name, s string) error {
	if !usernameRegex.MatchString(s) {
		return fmt.Errorf("invalid value for %s: must be a user name made of letters, digits, '.', '_', '@', '-' or '\\'", name)
	}
	return nil
}

// ValidateUnixPath rejects anything but an absolute path made of safe characters without '..' segments.
func ValidateUnixPath(name, s string) error {
	if !unixPathRegex.MatchString(s) || strings.Contains("/"+s+"/", "/../") {
		return fmt.Errorf("invalid value for %s: must be an absolute path made of letters, digits, ' ', '.', '_', '+', '-' and '/' without '..'", name)
	}
	return nil
}

// ValidateGUID rejects anything but hex digits and '-'.
func ValidateGUID(name, s string) error {
	if !guidRegex.MatchString(s) {
		return fmt.Errorf("invalid value for %s: must be a GUID made of hex digits and '-'", name)
	}
	return nil
}

// ValidateNoControlChars rejects values containing newlines or other control characters.
func ValidateNoControlChars(name, s string) error {
	if strings.IndexFunc(s, func(r rune) bool { return r < 0x20 || r == 0x7f }) >= 0 {
		return fmt.Errorf("invalid value for %s: must not contain control characters", name)
	}
	return nil
}

// ValidateHostList validates a list of IP addresses or hostnames separated by ',' or '+'.
func ValidateHostList(name, s string) error {
	for _, h := range strings.Split(strings.ReplaceAll(s, "+", ","), ",") {
		if err := ValidateHost(name, strings.TrimSpace(h)); err != nil {
			return err
		}
	}
	return nil
}

// CurlConfigQuote quotes s as a double-quoted curl config file value.
func CurlConfigQuote(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`, "\v", `\v`).Replace(s) + `"`
}

// ShellQuote quotes s as a single POSIX shell word so no shell metacharacter in it is interpreted.
func ShellQuote(s string) string {
	return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'"
}

// ValidateWinArg rejects values that could break out of a command executed through cmd.exe/PowerShell.
func ValidateWinArg(name, s string) error {
	if !winSafeArgRegex.MatchString(s) {
		return fmt.Errorf("invalid value for %s: contains unsupported characters", name)
	}
	return nil
}

// ValidateHost rejects anything that is not an IP address or an RFC 1123 hostname.
// Needed because remote tools such as scli pass these values on to a shell themselves, which quoting cannot prevent.
func ValidateHost(name, s string) error {
	if net.ParseIP(s) == nil && !(len(s) <= 253 && hostnameRegex.MatchString(s)) {
		return fmt.Errorf("invalid value for %s: must be an IP address or hostname", name)
	}
	return nil
}
