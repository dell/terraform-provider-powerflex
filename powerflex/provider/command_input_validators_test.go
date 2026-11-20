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

package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func validateWith(v validator.String, val types.String) bool {
	resp := &validator.StringResponse{}
	v.ValidateString(context.Background(), validator.StringRequest{Path: path.Root("x"), ConfigValue: val}, resp)
	return !resp.Diagnostics.HasError()
}

func TestCommandInputValidators(t *testing.T) {
	for _, c := range []struct {
		v        validator.String
		ok, bad  string
		badExtra []string
	}{
		{hostValidator, "10.0.0.1", "10.0.0.1; id", []string{"$(id)", "a b"}},
		{usernameValidator, "admin", "admin; id", []string{"-x", "a'b"}},
		{unixPathValidator, "/opt/emc/scaleio/sdc/bin/", "/tmp; id", []string{"/tmp/../etc", "relative"}},
		{windowsPathValidator, `C:\Program Files\EMC\scaleio\sdc\bin\`, `C:\x'; calc; '`, []string{"a&b", "$(x)"}},
		{guidValidator, "6dd3c3b4-1c2f-4e7f-9a51-0f4f2b2a8c11", `abc"; id; echo "`, []string{"abc IoctlMdmIPStr=1.2.3.4"}},
		{noControlCharsValidator, `P@ss'w0rd!$`, "pw\nid", []string{"pw\r"}},
		{hostListValidator, "10.0.0.1,10.0.0.2", "10.0.0.1,$(id)", []string{"10.0.0.1,,10.0.0.2"}},
	} {
		if !validateWith(c.v, types.StringValue(c.ok)) {
			t.Errorf("%s: %q should be valid", c.v.Description(context.Background()), c.ok)
		}
		for _, bad := range append(c.badExtra, c.bad) {
			if validateWith(c.v, types.StringValue(bad)) {
				t.Errorf("%s: %q should be rejected", c.v.Description(context.Background()), bad)
			}
		}
		if !validateWith(c.v, types.StringNull()) || !validateWith(c.v, types.StringUnknown()) || !validateWith(c.v, types.StringValue("")) {
			t.Errorf("%s: null/unknown/empty values must be skipped", c.v.Description(context.Background()))
		}
	}
}

func TestCommandInputValidatorsWiredIntoSchemas(t *testing.T) {
	resp := &resource.SchemaResponse{}
	(&sdcHostResource{}).Schema(context.Background(), resource.SchemaRequest{}, resp)
	sdc := resp.Schema.Attributes
	for _, a := range []schema.Attribute{sdc["linux_drv_cfg"], sdc["windows_drv_cfg"],
		sdc["esxi"].(schema.SingleNestedAttribute).Attributes["guid"], sdc["remote"].(schema.SingleNestedAttribute).Attributes["dir"]} {
		if len(a.(schema.StringAttribute).Validators) == 0 {
			t.Errorf("sdc_host attribute missing validators: %#v", a)
		}
	}
	if len(sdc["clusters_mdm_ips"].(schema.ListAttribute).Validators) == 0 {
		t.Error("clusters_mdm_ips missing validators")
	}
	for _, block := range []string{"source_primary_mdm_information", "destination_primary_mdm_information"} {
		attrs := PeerSystemReourceSchema.Attributes[block].(schema.SingleNestedAttribute).Attributes
		for _, name := range []string{"ip", "management_ip", "ssh_username", "ssh_password", "management_username", "management_password"} {
			if len(attrs[name].(schema.StringAttribute).Validators) == 0 {
				t.Errorf("%s.%s missing validators", block, name)
			}
		}
	}
}
