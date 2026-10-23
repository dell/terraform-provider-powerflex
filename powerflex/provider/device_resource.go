/*
Copyright (c) 2023-2026 Dell Inc., or its subsidiaries. All Rights Reserved.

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

	"terraform-provider-powerflex/clientgen"
	"terraform-provider-powerflex/powerflex/helper"
	"terraform-provider-powerflex/powerflex/models"

	"github.com/dell/goscaleio"
	goscaleio_types "github.com/dell/goscaleio/types/v1"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// NewDeviceResource is a helper function to simplify the provider implementation.
func NewDeviceResource() resource.Resource {
	return &deviceResource{}
}

// deviceResource is the resource implementation.
type deviceResource struct {
	client    *goscaleio.Client
	system    *goscaleio.System
	genClient *clientgen.APIClient
}

func (r *deviceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_device"
}

func (r *deviceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description:         "This resource is used to manage the Device entity of PowerFlex Array. We can Create, Update and Delete the PowerFlex Devices using this resource. We can also import an existing device from PowerFlex array.",
		MarkdownDescription: "This resource is used to manage the Device entity of PowerFlex Array. We can Create, Update and Delete the PowerFlex Devices using this resource. We can also import an existing device from PowerFlex array.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Description:         "The ID of the device.",
				Computed:            true,
				MarkdownDescription: "The ID of the device.",
			},
			"name": schema.StringAttribute{
				Description:         "The name of the device.",
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "The name of the device.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"device_path": schema.StringAttribute{
				Description:         "The current path of the device. Cannot be updated.",
				Required:            true,
				MarkdownDescription: "The current path of the device. Cannot be updated.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"storage_pool_id": schema.StringAttribute{
				Description:         "ID of the storage pool. Conflicts with 'storage_pool_name'. Cannot be updated.",
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "ID of the storage pool. Conflicts with `storage_pool_name`. Cannot be updated.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.ExactlyOneOf(path.MatchRoot("storage_pool_name")),
					stringvalidator.ConflictsWith(path.MatchRoot("protection_domain_name")),
					stringvalidator.ConflictsWith(path.MatchRoot("protection_domain_id")),
				},
			},
			"storage_pool_name": schema.StringAttribute{
				Description:         "Name of the storage pool. Conflicts with 'storage_pool_id'. Cannot be updated.",
				Optional:            true,
				MarkdownDescription: "Name of the storage pool. Conflicts with `storage_pool_id`. Cannot be updated.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"protection_domain_id": schema.StringAttribute{
				Description:         "ID of the protection domain. Conflicts with 'protection_domain_name'. Cannot be updated.",
				MarkdownDescription: "ID of the protection domain. Conflicts with `protection_domain_name`. Cannot be updated.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.ConflictsWith(path.MatchRoot("protection_domain_name")),
				},
			},
			"protection_domain_name": schema.StringAttribute{
				Description:         "Name of the protection domain. Conflicts with 'protection_domain_id'. Cannot be updated.",
				MarkdownDescription: "Name of the protection domain. Conflicts with `protection_domain_id`. Cannot be updated.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"sds_id": schema.StringAttribute{
				Description:         "ID of the SDS. Conflicts with 'sds_name'. Cannot be updated. Deprecated in Gen2 5.x — use storage_node_id instead. Required (along with sds_name) only when storage_node_id is not set.",
				MarkdownDescription: "ID of the SDS. Conflicts with `sds_name`. Cannot be updated. **Deprecated** in Gen2 5.x — use `storage_node_id` instead. Required (along with `sds_name`) only when `storage_node_id` is not set.",
				Computed:            true,
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.ConflictsWith(path.MatchRoot("sds_name")),
					stringvalidator.ConflictsWith(path.MatchRoot("storage_node_id")),
				},
			},
			"sds_name": schema.StringAttribute{
				Description:         "Name of the SDS. Conflicts with 'sds_id'. Cannot be updated. Deprecated in Gen2 5.x — use storage_node_id instead.",
				MarkdownDescription: "Name of the SDS. Conflicts with `sds_id`. Cannot be updated. **Deprecated** in Gen2 5.x — use `storage_node_id` instead.",
				Optional:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.ConflictsWith(path.MatchRoot("storage_node_id")),
				},
			},
			"media_type": schema.StringAttribute{
				Description:         "Media type of the device. Valid values are 'HDD', 'SSD', 'PMEM'.",
				MarkdownDescription: "Media type of the device. Valid values are `HDD`, `SSD`, `PMEM`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{stringvalidator.OneOf(
					"PMEM",
					"HDD",
					"SSD",
				)},
			},
			"external_acceleration_type": schema.StringAttribute{
				Description:         "External acceleration type of the device. Valid values are 'None', 'Read', 'Write', 'ReadAndWrite'.",
				MarkdownDescription: "External acceleration type of the device. Valid values are `None`, `Read`, `Write`, `ReadAndWrite`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{stringvalidator.OneOf(
					"None",
					"Read",
					"Write",
					"ReadAndWrite",
				)},
			},
			"device_capacity": schema.Int64Attribute{
				Description:         "Capacity of the device in GB.",
				MarkdownDescription: "Capacity of the device in GB.",
				Optional:            true,
			},
			"device_capacity_in_kb": schema.Int64Attribute{
				Description:         "Capacity of the device in KB.",
				MarkdownDescription: "Capacity of the device in KB.",
				Computed:            true,
			},
			"device_state": schema.StringAttribute{
				Description:         "State of the device.",
				MarkdownDescription: "State of the device.",
				Computed:            true,
			},
			"device_original_path": schema.StringAttribute{
				Description:         "Original path of the device.",
				MarkdownDescription: "Original path of the device.",
				Computed:            true,
			},
			// Gen2 (5.x) attributes
			"storage_node_id": schema.StringAttribute{
				Description:         "Storage Node ID (Gen2 5.x only). Replaces sds_id/sds_name for Gen2 systems. storage_pool_id/storage_pool_name is still required alongside this attribute.",
				MarkdownDescription: "Storage Node ID (Gen2 5.x only). Replaces `sds_id`/`sds_name` for Gen2 systems. `storage_pool_id`/`storage_pool_name` is still required alongside this attribute.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
				},
			},
			"device_group_id": schema.StringAttribute{
				Description:         "Device Group ID (Gen2 5.x only). Optional association alongside storage_node_id; does not replace storage_pool_id.",
				MarkdownDescription: "Device Group ID (Gen2 5.x only). Optional association alongside `storage_node_id`; does not replace `storage_pool_id`.",
				Optional:            true,
				Computed:            true,
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(1),
					stringvalidator.AlsoRequires(path.MatchRoot("storage_node_id")),
				},
			},
		},
	}
}

func (r *deviceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	if req.ProviderData == nil {
		return
	}

	if req.ProviderData.(*powerflexProvider).client == nil {
		resp.Diagnostics.AddError("Unable to Authenticate Goscaleio API Client", req.ProviderData.(*powerflexProvider).clientError)
		return
	}

	r.client = req.ProviderData.(*powerflexProvider).client
	r.genClient = req.ProviderData.(*powerflexProvider).genClient

	system, err := helper.GetFirstSystem(r.client)

	if err != nil {
		resp.Diagnostics.AddError(
			"Error in getting system instance on the PowerFlex cluster",
			err.Error(),
		)
		return
	}
	r.system = system
}

func (r *deviceResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var config models.DeviceModel

	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)

	if resp.Diagnostics.HasError() {
		return
	}

	if !config.StoragePoolName.IsNull() {
		if config.ProtectionDomainID.IsNull() && config.ProtectionDomainName.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("storage_pool_name"),
				"Please provide protection_domain_name or protection_domain_id with storage_pool_name.",
				"Please provide protection_domain_name or protection_domain_id with storage_pool_name.",
			)
		}
	}

	// Deprecation warnings for Gen2 5.x parameters
	sdsSet := !config.SdsID.IsNull() || !config.SdsName.IsNull()
	nodeSet := !config.StorageNodeID.IsNull()

	if sdsSet {
		resp.Diagnostics.AddWarning(
			"Deprecated Parameter Usage",
			"sds_id and sds_name are deprecated for PowerFlex 5.x Gen2 systems. Use storage_node_id instead.",
		)
	}

	// Exactly one identity source (Gen1 SDS or Gen2 Storage Node) must be provided.
	if !sdsSet && !nodeSet {
		resp.Diagnostics.AddError(
			"Invalid Attribute Combination",
			"One of sds_id, sds_name (Gen1) or storage_node_id (Gen2) must be specified.",
		)
	}
}

// Create creates the resource and sets the initial Terraform state.
func (r *deviceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	// Retrieve values from plan
	var (
		plan       models.DeviceModel
		spInstance *goscaleio_types.StoragePool
	)

	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	isGen2 := !plan.StorageNodeID.IsNull() && plan.StorageNodeID.ValueString() != ""

	if !isGen2 {
		diags = r.getSdsID(&plan)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	spInstance, diags = r.getStoragePoolID(&plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	sp := goscaleio.NewStoragePoolEx(r.client, spInstance)
	var deviceID string

	if isGen2 {
		// Gen2 (5.x) path: attach the device via storage_node_id/device_group_id
		// instead of the deprecated sds_id/sds_name. storage_pool_id is still
		// required by the Gen2 API, so it is resolved above via getStoragePoolID.
		if r.genClient == nil {
			resp.Diagnostics.AddError(
				"Gen2 API Client Not Available",
				"The Gen2 API client is required to create a device using storage_node_id. "+
					"Ensure the PowerFlex system supports Gen2 APIs (5.0+).",
			)
			return
		}

		deviceParamGen2 := clientgen.DeviceParamGen2{
			DeviceCurrentPathname: plan.DevicePath.ValueString(),
			StoragePoolId:         spInstance.ID,
			NodeId:                clientgen.PtrString(plan.StorageNodeID.ValueString()),
		}
		if !plan.Name.IsNull() && plan.Name.ValueString() != "" {
			deviceParamGen2.Name = clientgen.PtrString(plan.Name.ValueString())
		}
		if !plan.DeviceGroupID.IsNull() && plan.DeviceGroupID.ValueString() != "" {
			deviceParamGen2.DeviceGroupId = clientgen.PtrString(plan.DeviceGroupID.ValueString())
		}
		if !plan.MediaType.IsNull() && plan.MediaType.ValueString() != "" {
			deviceParamGen2.MediaType = clientgen.PtrString(plan.MediaType.ValueString())
		}
		if !plan.ExternalAccelerationType.IsNull() && plan.ExternalAccelerationType.ValueString() != "" {
			deviceParamGen2.ExternalAccelerationType = clientgen.PtrString(plan.ExternalAccelerationType.ValueString())
		}

		result, _, err2 := r.genClient.DeviceAPI.AttachDeviceGen2(ctx).DeviceParamGen2(deviceParamGen2).Execute()
		if err2 != nil {
			resp.Diagnostics.AddError(
				"Error adding device with path: "+plan.DevicePath.ValueString(),
				"unexpected error: "+err2.Error(),
			)
			return
		}
		deviceID = result.GetId()
	} else {
		deviceParam := &goscaleio_types.DeviceParam{
			Name:                     plan.Name.ValueString(),
			DeviceCurrentPathname:    plan.DevicePath.ValueString(),
			SdsID:                    plan.SdsID.ValueString(),
			StoragePoolID:            plan.StoragePoolID.ValueString(),
			MediaType:                plan.MediaType.ValueString(),
			ExternalAccelerationType: plan.ExternalAccelerationType.ValueString(),
		}

		var err2 error
		deviceID, err2 = sp.AttachDevice(deviceParam)
		if err2 != nil {
			resp.Diagnostics.AddError(
				"Error adding device with path: "+plan.DevicePath.ValueString(),
				"unexpected error: "+err2.Error(),
			)
			return
		}
	}

	deviceResponse, err3 := r.system.GetDevice(deviceID)
	if err3 != nil {
		resp.Diagnostics.AddError(
			"Error getting device with ID: "+deviceID,
			"unexpected error: "+err3.Error(),
		)
		return
	}

	if !plan.DeviceCapacity.IsNull() {
		size := helper.ConvertToKB("GB", plan.DeviceCapacity.ValueInt64())

		if size != int64(deviceResponse.CapacityLimitInKb) {
			err := sp.SetDeviceCapacityLimit(deviceResponse.ID, plan.DeviceCapacity.String())
			if err != nil {
				resp.Diagnostics.AddError(
					"Error updating device capacity with ID: "+deviceResponse.ID,
					err.Error(),
				)
			}
		}
	}

	deviceResponse, err3 = r.system.GetDevice(deviceID)
	if err3 != nil {
		resp.Diagnostics.AddError(
			"Error getting device with ID: "+deviceID,
			"unexpected error: "+err3.Error(),
		)
		return
	}

	// Set refreshed state
	state, dgs := helper.UpdateDeviceState(deviceResponse, plan)
	resp.Diagnostics.Append(dgs...)

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

// Read refreshes the Terraform state with the latest data.
func (r *deviceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	// Retrieve values from state
	var state models.DeviceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	deviceResponse, err3 := r.system.GetDevice(state.ID.ValueString())
	if err3 != nil {
		resp.Diagnostics.AddError(
			"Error getting device with ID: "+state.ID.ValueString(),
			"unexpected error: "+err3.Error(),
		)
		return
	}

	// Set refreshed state
	state, dgs := helper.UpdateDeviceState(deviceResponse, state)
	resp.Diagnostics.Append(dgs...)

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
}

// Update updates the resource and sets the updated Terraform state on success.
func (r *deviceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var (
		plan       models.DeviceModel
		spInstance *goscaleio_types.StoragePool
		err        error
	)

	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)

	// Retrieve values from state
	var state models.DeviceModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// Gen2 devices are identified by storage_node_id; sds_id/sds_name are unset,
	// so resolving an SDS here would fail with "Couldn't find SDS".
	isGen2 := isKnownNonEmpty(plan.StorageNodeID) || isKnownNonEmpty(state.StorageNodeID)
	if !isGen2 {
		diags = r.getSdsID(&plan)
		resp.Diagnostics.Append(diags...)
		if resp.Diagnostics.HasError() {
			return
		}
	}

	spInstance, diags = r.getStoragePoolID(&plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	// The device API does not return storage node / device group, so state may be
	// null (e.g. after import); only reject an actual change from a known value.
	if isKnownNonEmpty(state.StorageNodeID) && !plan.StorageNodeID.IsUnknown() && plan.StorageNodeID.ValueString() != state.StorageNodeID.ValueString() {
		resp.Diagnostics.AddError(
			"Storage Node ID cannot be updated",
			"Storage Node ID cannot be updated")
		return
	}

	if isKnownNonEmpty(state.DeviceGroupID) && !plan.DeviceGroupID.IsUnknown() && plan.DeviceGroupID.ValueString() != state.DeviceGroupID.ValueString() {
		resp.Diagnostics.AddError(
			"Device Group ID cannot be updated",
			"Device Group ID cannot be updated")
		return
	}

	if !plan.StoragePoolID.IsUnknown() && plan.StoragePoolID.ValueString() != state.StoragePoolID.ValueString() {
		resp.Diagnostics.AddError(
			"Storage pool ID cannot be updated",
			"Storage pool ID cannot be updated")
		return
	}

	if !plan.SdsID.IsUnknown() && plan.SdsID.ValueString() != state.SdsID.ValueString() {
		resp.Diagnostics.AddError(
			"SDS ID cannot be updated",
			"SDS ID cannot be updated")
		return
	}

	sp := goscaleio.NewStoragePoolEx(r.client, spInstance)

	// Check if device name needs be updated
	if !plan.Name.IsUnknown() && plan.Name.ValueString() != state.Name.ValueString() {
		err := sp.SetDeviceName(state.ID.ValueString(), plan.Name.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				"Error updating device name with ID: "+state.ID.ValueString(),
				err.Error(),
			)
		}
	}

	// Check if device media type needs be updated
	if !plan.MediaType.IsUnknown() && plan.MediaType.ValueString() != state.MediaType.ValueString() {
		err := sp.SetDeviceMediaType(state.ID.ValueString(), plan.MediaType.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				"Error updating device media type with ID: "+state.ID.ValueString(),
				err.Error(),
			)
		}
	}

	// Check if device external acceleration type needs be updated
	if !plan.ExternalAccelerationType.IsUnknown() && plan.ExternalAccelerationType.ValueString() != state.ExternalAccelerationType.ValueString() {
		err := sp.SetDeviceExternalAccelerationType(state.ID.ValueString(), plan.ExternalAccelerationType.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				"Error updating device external acceleration type with ID: "+state.ID.ValueString(),
				err.Error(),
			)
		}
	}

	// Check if device capacity needs to be updated
	if !plan.DeviceCapacity.IsNull() {
		size := helper.ConvertToKB("GB", plan.DeviceCapacity.ValueInt64())

		if size != state.DeviceCapacityInKB.ValueInt64() {
			err := sp.SetDeviceCapacityLimit(state.ID.ValueString(), plan.DeviceCapacity.String())
			if err != nil {
				resp.Diagnostics.AddError(
					"Error updating device capacity with ID: "+state.ID.ValueString(),
					err.Error(),
				)
			}
		}
	}

	if plan.DevicePath.ValueString() != state.DevicePath.ValueString() {
		resp.Diagnostics.AddAttributeError(
			path.Root("device_path"),
			"The device path on the actual infrastructure has drifted.",
			"One reason for that could be the configured device path has been deleted from the SDS and this new path has been automatically assigned. Please update the device path in the config if you want to keep using this new path.",
		)
	}

	// Update original path if there is change in the current path
	if state.DevicePath.ValueString() != state.DeviceOriginalPath.ValueString() {
		err = sp.UpdateDeviceOriginalPathways(state.ID.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				"Error updating device pathway with ID: "+state.ID.ValueString(),
				err.Error(),
			)
		}
	}

	deviceResponse, err3 := r.system.GetDevice(state.ID.ValueString())
	if err3 != nil {
		resp.Diagnostics.AddError(
			"Error getting device with ID: "+state.ID.ValueString(),
			"unexpected error: "+err3.Error(),
		)
		return
	}

	// Set refreshed state
	state, dgs := helper.UpdateDeviceState(deviceResponse, plan)
	resp.Diagnostics.Append(dgs...)

	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)

}

// Delete deletes the resource and removes the Terraform state on success.
func (r *deviceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	// Retrieve values from state
	var state models.DeviceModel
	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	sp, err := helper.GetStoragePoolType(r.client, state.StoragePoolID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error getting storage pool instance with ID: "+state.StoragePoolID.ValueString(),
			"unexpected error: "+err.Error(),
		)
		return
	}

	err = sp.RemoveDevice(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error removing device with ID: "+state.ID.ValueString(),
			"unexpected error: "+err.Error(),
		)
		return
	}

	resp.State.RemoveResource(ctx)
}

// ImportState imports the resource
func (r *deviceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// ImportStatePassthroughID is a no-op when req.ID is empty, which would
	// otherwise leave the whole state null and surface a confusing
	// framework-level "Value Conversion Error" from Read() instead of a
	// clear message.
	if req.ID == "" {
		resp.Diagnostics.AddError("Error getting device", "Please provide a valid device ID")
		return
	}
	// Retrieve import ID and save to id attribute
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func isKnownNonEmpty(v types.String) bool {
	return !v.IsNull() && !v.IsUnknown() && v.ValueString() != ""
}

// getSdsID populates the SDS ID in the plan
func (r *deviceResource) getSdsID(plan *models.DeviceModel) (diags diag.Diagnostics) {
	if !plan.SdsID.IsUnknown() {
		_, err := r.system.GetSdsByID(plan.SdsID.ValueString())
		if err != nil {
			diags.AddError(
				"Error in getting sds details with ID: "+plan.SdsID.ValueString(),
				err.Error(),
			)
			return
		}
	} else if !plan.SdsName.IsUnknown() {
		sds, err := r.system.FindSds("Name", plan.SdsName.ValueString())
		if err != nil {
			diags.AddError(
				"Error in getting sds details with name: "+plan.SdsName.ValueString(),
				err.Error(),
			)
			return
		}
		plan.SdsID = types.StringValue(sds.ID)
	}
	return
}

// getStoragePoolID populates the storage pool ID in the plan
func (r *deviceResource) getStoragePoolID(plan *models.DeviceModel) (sp *goscaleio_types.StoragePool, diags diag.Diagnostics) {
	var (
		pd  *goscaleio.ProtectionDomain
		err error
	)

	if !plan.ProtectionDomainID.IsNull() || !plan.ProtectionDomainName.IsNull() {
		pd, err = helper.GetNewProtectionDomainEx(r.client, plan.ProtectionDomainID.ValueString(), plan.ProtectionDomainName.ValueString(), "")
		if err != nil {
			diags.AddError(
				"Error in getting protection domain details with ID: "+plan.ProtectionDomainID.ValueString()+" name: "+plan.ProtectionDomainName.ValueString(),
				err.Error(),
			)
			return
		}
	}

	if !plan.StoragePoolID.IsUnknown() {
		sp, err = r.system.GetStoragePoolByID(plan.StoragePoolID.ValueString())
		if err != nil {
			diags.AddError(
				"Error in getting storage pool details with ID: "+plan.StoragePoolID.ValueString(),
				err.Error(),
			)
			return
		}
	} else if !plan.StoragePoolName.IsNull() {
		sp, err = pd.FindStoragePool("", plan.StoragePoolName.ValueString(), "")
		if err != nil {
			diags.AddError(
				"Error in getting storage pool details with name: "+plan.StoragePoolName.ValueString(),
				err.Error(),
			)
			return
		}
		plan.StoragePoolID = types.StringValue(sp.ID)
	}
	return sp, diags
}
