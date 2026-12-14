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

package helper

import (
	"testing"

	"terraform-provider-powerflex/client"
)

func TestValidateMdmIPs(t *testing.T) {
	// Lab IPs masked as 10.*.*.*; placeholder 10.0.0.x values are used so the MDM lists still validate.
	for _, ok := range [][]string{nil, {"10.0.0.11,10.0.0.12"}, {"10.0.0.11,10.0.0.12", "10.0.0.13"}, {"10.0.0.1+10.0.0.2"}} {
		if err := validateMdmIPs(ok); err != nil {
			t.Errorf("%q should be valid: %v", ok, err)
		}
	}
	for _, bad := range []string{"", "10.0.0.1; id", "10.0.0.1,$(id)", "10.0.0.1 10.0.0.2", "10.0.0.1,,10.0.0.2", ",10.0.0.1", "10.0.0.1|id", "10.0.0.1\nid"} {
		if err := validateMdmIPs([]string{bad}); err == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}

func TestEsxiGUIDValidation(t *testing.T) {
	for _, ok := range []string{"6dd3c3b4-1c2f-4e7f-9a51-0f4f2b2a8c11", "ABCDEF0123456789"} {
		if client.ValidateGUID("esxi.guid", ok) != nil {
			t.Errorf("%q should be valid", ok)
		}
	}
	for _, bad := range []string{"abc IoctlMdmIPStr=1.2.3.4", `abc"; id; echo "`, "abc'", "g00d", "abc\n"} {
		if client.ValidateGUID("esxi.guid", bad) == nil {
			t.Errorf("%q should be rejected", bad)
		}
	}
}
