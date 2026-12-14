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

	"terraform-provider-powerflex/client"

	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
)

// commandInputValidator rejects, at plan time, string values that are later used to build remote commands.
// Empty values are allowed here (some configurations leave unused fields empty) and are checked again at apply time.
type commandInputValidator struct {
	description string
	check       func(name, value string) error
}

var (
	hostValidator           = commandInputValidator{"must be an IP address or hostname", client.ValidateHost}
	hostListValidator       = commandInputValidator{"must be a comma-separated list of IP addresses or hostnames", client.ValidateHostList}
	usernameValidator       = commandInputValidator{"must be a conservative user name", client.ValidateUsername}
	unixPathValidator       = commandInputValidator{"must be a safe absolute path", client.ValidateUnixPath}
	windowsPathValidator    = commandInputValidator{"must be a safe Windows path", client.ValidateWinArg}
	guidValidator           = commandInputValidator{"must be a GUID", client.ValidateGUID}
	noControlCharsValidator = commandInputValidator{"must not contain control characters", client.ValidateNoControlChars}
)

func (v commandInputValidator) Description(_ context.Context) string { return v.description }

func (v commandInputValidator) MarkdownDescription(ctx context.Context) string {
	return v.Description(ctx)
}

func (v commandInputValidator) ValidateString(_ context.Context, req validator.StringRequest, resp *validator.StringResponse) {
	if req.ConfigValue.IsNull() || req.ConfigValue.IsUnknown() || req.ConfigValue.ValueString() == "" {
		return
	}
	if err := v.check(req.Path.String(), req.ConfigValue.ValueString()); err != nil {
		resp.Diagnostics.AddAttributeError(req.Path, "Invalid input", err.Error())
	}
}
