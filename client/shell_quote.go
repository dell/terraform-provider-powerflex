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
	"fmt"
	"regexp"
	"strings"
)

// shellWord matches one (possibly ShellQuote-quoted) shell word, used for log redaction.
const shellWord = `(?:'[^']*'|\\.|[^\s'\\])+`

var winSafeArgRegex = regexp.MustCompile(`^[A-Za-z0-9 _.,:+()\\/-]+$`)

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
