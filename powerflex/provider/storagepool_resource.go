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
	"fmt"
	"strconv"
	"strings"
	"terraform-provider-powerflex/clientgen"
	"terraform-provider-powerflex/powerflex/helper"

	"terraform-provider-powerflex/powerflex/models"

	"github.com/dell/goscaleio"
	scaleiotypes "github.com/dell/goscaleio/types/v1"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"github.com/hashicorp/terraform-plugin-log/tflog"
)

var (
	_ resource.Resource                = &storagepoolResource{}
	_ resource.ResourceWithConfigure   = &storagepoolResource{}
	_ resource.ResourceWithImportState = &storagepoolResource{}
)

// StoragepoolResource - function to return resource interface
func StoragepoolResource() resource.Resource {
	return &storagepoolResource{}
}

type storagepoolResource struct {
	client    *goscaleio.Client
	system    *goscaleio.System
	genClient *clientgen.APIClient
}

func (r *storagepoolResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_storage_pool"
}

func (r *storagepoolResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = StoragepoolReourceSchema
}

func (r *storagepoolResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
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
			"Unable to Read Powerflex System",
			err.Error(),
		)
		return
	}
	r.system = system
}

func (r *storagepoolResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data models.StoragepoolResourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	// validate that if the policy is unlimited then the user can't provide values to num of concurrent IOs per device and bandwidth limit per device in Kbps
	if data.ProtectedMaintenanceModeIoPriorityPolicy.ValueString() == "unlimited" {
		if !data.ProtectedMaintenanceModeNumOfConcurrentIosPerDevice.IsNull() || !data.ProtectedMaintenanceModeBwLimitPerDeviceInKbps.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("protected_maintenance_mode_io_priority_policy"),
				"Attribute Error",
				"With policy as unlimited, it can't add values to num of concurrent IOs per device and bandwidth limit per device in Kbps",
			)
		}
	}

	// validate that if the policy is limitNumOfConcurrentIos then the user can't provide values to bandwidth limit per device in Kbps
	if data.ProtectedMaintenanceModeIoPriorityPolicy.ValueString() == "limitNumOfConcurrentIos" {
		if !data.ProtectedMaintenanceModeBwLimitPerDeviceInKbps.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("protected_maintenance_mode_io_priority_policy"),
				"Attribute Error",
				"With policy as limitNumOfConcurrentIos, it can't add values to bandwidth limit per device in Kbps",
			)
		}
	}

	// Validate that the policy must be provided in the config in order to configure num of concurrent IOS or bandwidth limit.
	if !data.ProtectedMaintenanceModeBwLimitPerDeviceInKbps.IsNull() && data.ProtectedMaintenanceModeIoPriorityPolicy.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("protected_maintenance_mode_bw_limit_per_device_in_kbps"),
			"Attribute Error",
			"protected_maintenance_mode_io_priority_policy must be provided with a valid value to configure bandwidth limit",
		)
	}

	if !data.ProtectedMaintenanceModeNumOfConcurrentIosPerDevice.IsNull() && data.ProtectedMaintenanceModeIoPriorityPolicy.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("protected_maintenance_mode_num_of_concurrent_ios_per_device"),
			"Attribute Error",
			"protected_maintenance_mode_io_priority_policy must be provided with a valid value to configure num of concurrent IOS per device",
		)
	}

	// validate that if the policy is unlimited then the user can't provide values to num of concurrent IOs per device and bandwidth limit per device in Kbps
	if data.RebalanceIoPriorityPolicy.ValueString() == "unlimited" {
		if !data.RebalanceNumOfConcurrentIosPerDevice.IsNull() || !data.RebalanceBwLimitPerDeviceInKbps.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("rebalance_io_priority_policy"),
				"Attribute Error",
				"With policy as unlimited, it can't add values to num of concurrent IOs per device and bandwidth limit per device in Kbps",
			)
		}
	}

	// validate that if the policy is limitNumOfConcurrentIos then the user can't provide values to bandwidth limit per device in Kbps
	if data.RebalanceIoPriorityPolicy.ValueString() == "limitNumOfConcurrentIos" {
		if !data.RebalanceBwLimitPerDeviceInKbps.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("rebalance_io_priority_policy"),
				"Attribute Error",
				"With policy as limitNumOfConcurrentIos, it can't add values to bandwidth limit per device in Kbps",
			)
		}
	}

	// Validate that the policy must be provided in the config in order to configure num of concurrent IOS or bandwidth limit.
	if !data.RebalanceNumOfConcurrentIosPerDevice.IsNull() && data.RebalanceIoPriorityPolicy.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("rebalance_num_of_concurrent_ios_per_device"),
			"Attribute Error",
			"rebalance_io_priority_policy must be provided with a valid value to configure num of concurrent IOS per device ",
		)
	}

	if !data.RebalanceBwLimitPerDeviceInKbps.IsNull() && data.RebalanceIoPriorityPolicy.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("rebalance_bw_limit_per_device_in_kbps"),
			"Attribute Error",
			"rebalance_io_priority_policy must be provided with a valid value to configure bandwidth limit",
		)
	}

	// validate that if the policy is limitNumOfConcurrentIos then the user can't provide values to bandwidth limit per device in Kbps
	if data.VtreeMigrationIoPriorityPolicy.ValueString() == "limitNumOfConcurrentIos" {
		if !data.VtreeMigrationBwLimitPerDeviceInKbps.IsNull() {
			resp.Diagnostics.AddAttributeError(
				path.Root("vtree_migration_io_priority_policy"),
				"Attribute Error",
				"With policy as limitNumOfConcurrentIos, it can't add values to bandwidth limit per device in Kbps",
			)
		}
	}

	// Validate that the policy must be provided in the config in order to configure num of concurrent IOS or bandwidth limit.
	if !data.VtreeMigrationBwLimitPerDeviceInKbps.IsNull() && data.VtreeMigrationIoPriorityPolicy.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("vtree_migration_bw_limit_per_device_in_kbps"),
			"Attribute Error",
			"vtree_migration_io_priority_policy must be provided with a valid value to configure bandwidth limit",
		)
	}

	if !data.VtreeMigrationNumOfConcurrentIosPerDevice.IsNull() && data.VtreeMigrationIoPriorityPolicy.IsNull() {
		resp.Diagnostics.AddAttributeError(
			path.Root("vtree_migration_num_of_concurrent_ios_per_device"),
			"Attribute Error",
			"vtree_migration_io_priority_policy must be provided with a valid value to configure num of concurrent IOS per device",
		)
	}

	// The write handling mode selection comes into play if rm_cache is enabled
	if !(data.RmCacheWriteHandlingMode.IsNull() || data.RmCacheWriteHandlingMode.IsUnknown()) && !data.UseRmcache.ValueBool() {
		resp.Diagnostics.AddAttributeError(
			path.Root("rm_cache_write_handling_mode"),
			"rm_cache_write_handling_mode cannot be specified while use_rmcache is not set to true",
			"Read Ram cache must be enabled in order to configure its write handling mode",
		)
	}
	// Do I need to add the validation that policy must be present
}

// Function used to Create Storagepool Resource
func (r *storagepoolResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	tflog.Debug(ctx, "Create storagepool")
	// Retrieve values from plan
	var plan models.StoragepoolResourceModel
	errMsg := make(map[string]string, 0)
	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	pd, err := helper.GetNewProtectionDomainEx(r.client, plan.ProtectionDomainID.ValueString(), plan.ProtectionDomainName.ValueString(), "")
	if err != nil {
		resp.Diagnostics.AddError(
			"Error getting Protection Domain",
			"Could not get Protection Domain, unexpected err: "+err.Error(),
		)
		return
	}
	if plan.ProtectionDomainName.ValueString() != "" {
		plan.ProtectionDomainName = types.StringValue(pd.ProtectionDomain.Name)
	}

	payload := &scaleiotypes.StoragePoolParam{
		Name:      plan.Name.ValueString(),
		MediaType: plan.MediaType.ValueString(),
	}

	// enable/disable RmCache
	if plan.UseRmcache.ValueBool() {
		payload.UseRmcache = "true"
	} else {
		payload.UseRmcache = "false"
	}

	// enable/disable RfCache
	if plan.UseRfcache.ValueBool() {
		payload.UseRfcache = "true"
	} else {
		payload.UseRfcache = "false"
	}

	// enable/disable zero padding
	if !plan.ZeroPaddingEnabled.ValueBool() {
		payload.ZeroPaddingEnabled = "false"
	} else {
		payload.ZeroPaddingEnabled = "true"
	}

	// set the spare percentage
	if !plan.SparePercentage.IsNull() && !plan.SparePercentage.IsUnknown() {
		payload.SparePercentage = strconv.FormatInt(plan.SparePercentage.ValueInt64(), 10)
	}

	// set the Rmcache write handling mode when rm_cache is enabled
	if !plan.RmCacheWriteHandlingMode.IsUnknown() && !plan.RmCacheWriteHandlingMode.IsNull() {
		payload.RmcacheWriteHandlingMode = plan.RmCacheWriteHandlingMode.ValueString()
	}

	// Gen2 (5.x) mode: if any Gen2-only parameter is set, create the storage pool
	// via the Gen2 API so device_group_id/protection_scheme/compression_method
	// are actually applied instead of being silently dropped.
	isGen2 := (!plan.DeviceGroupID.IsNull() && plan.DeviceGroupID.ValueString() != "") ||
		(!plan.ProtectionScheme.IsNull() && plan.ProtectionScheme.ValueString() != "") ||
		(!plan.CompressionMethod.IsNull() && plan.CompressionMethod.ValueString() != "")

	var sp string

	if isGen2 {
		if r.genClient == nil {
			resp.Diagnostics.AddError(
				"Gen2 API Client Not Available",
				"The Gen2 API client is required to create a storage pool using device_group_id, "+
					"protection_scheme, or compression_method. Ensure the PowerFlex system supports Gen2 APIs (5.0+).",
			)
			return
		}

		if plan.DeviceGroupID.IsNull() || plan.DeviceGroupID.ValueString() == "" {
			resp.Diagnostics.AddError(
				"Missing Required Attribute",
				"device_group_id is required to create a Gen2 Erasure Coding Storage Pool.",
			)
			return
		}
		if plan.ProtectionScheme.IsNull() || plan.ProtectionScheme.ValueString() == "" {
			resp.Diagnostics.AddError(
				"Missing Required Attribute",
				"protection_scheme is required to create a Gen2 Erasure Coding Storage Pool.",
			)
			return
		}
		useAllAvailable := !plan.UseAllAvailableCapacity.IsNull() && plan.UseAllAvailableCapacity.ValueBool()
		hasPhysicalSize := !plan.PhysicalSizeGB.IsNull() && !plan.PhysicalSizeGB.IsUnknown()
		if !useAllAvailable && !hasPhysicalSize {
			resp.Diagnostics.AddError(
				"Missing Required Attribute",
				"Either physical_size_gb or use_all_available_capacity must be set to create a Gen2 Erasure Coding Storage Pool.",
			)
			return
		}

		// The Gen2 EC creation API only accepts a small, fixed set of fields
		// (protectionDomainId, deviceGroupId, gen, name, compressionMethod,
		// numDataSlices, numProtectionSlices, and one of physicalSizeGB /
		// useAllAvailableCapacity). mediaType, use_rmcache, use_rfcache,
		// zero_padding_enabled, spare_percentage, rm_cache_write_handling_mode,
		// and erasure_coding_policy are not accepted here; the real API rejects
		// them as illegal parameters or, for erasure_coding_policy, has no such
		// field at creation time at all (use powerflex_storage_pool_erasure_coding
		// after creation instead).
		gen2Payload := clientgen.StoragePoolParamGen2{
			Name:               plan.Name.ValueString(),
			ProtectionDomainId: pd.ProtectionDomain.ID,
			Gen:                clientgen.PtrString("EC"),
			DeviceGroupId:      clientgen.PtrString(plan.DeviceGroupID.ValueString()),
		}
		// Protection scheme determines the data/protection slice counts;
		// it is never sent to the API as a raw string.
		numDataSlices := "2"
		numProtectionSlices := "2"
		if plan.ProtectionScheme.ValueString() == "EightPlusTwo" {
			numDataSlices = "8"
		}
		gen2Payload.NumDataSlices = clientgen.PtrString(numDataSlices)
		gen2Payload.NumProtectionSlices = clientgen.PtrString(numProtectionSlices)

		if !plan.CompressionMethod.IsNull() && plan.CompressionMethod.ValueString() != "" {
			gen2Payload.CompressionMethod = clientgen.PtrString(plan.CompressionMethod.ValueString())
		}
		if useAllAvailable {
			gen2Payload.UseAllAvailableCapacity = clientgen.PtrBool(true)
		} else {
			gen2Payload.PhysicalSizeGB = clientgen.PtrString(strconv.FormatInt(plan.PhysicalSizeGB.ValueInt64(), 10))
		}

		result, _, err2 := r.genClient.StoragePoolAPI.CreateStoragePoolGen2(ctx).StoragePoolParamGen2(gen2Payload).Execute()
		if err2 != nil {
			resp.Diagnostics.AddError(
				"Error creating Storage Pool",
				"Could not create Storage Pool, unexpected error: "+err2.Error(),
			)
			return
		}
		sp = result.GetId()
	} else {
		// create the storage pool (Gen1)
		var err2 error
		sp, err2 = pd.CreateStoragePool(payload)
		if err2 != nil {
			resp.Diagnostics.AddError(
				"Error creating Storage Pool",
				"Could not create Storage Pool, unexpected error: "+err2.Error(),
			)
			return
		}
	}
	initialSpResponse, err := pd.FindStoragePool(sp, "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			"Error getting Storagepool after creation",
			"Could not get Storagepool, unexpected error: "+err.Error(),
		)
		return
	}

	initialState := helper.UpdateStoragepoolState(initialSpResponse, plan)

	// set the replication journal capacity
	if !plan.ReplicationJournalCapacity.IsUnknown() && !plan.ReplicationJournalCapacity.IsNull() {
		err := pd.SetReplicationJournalCapacity(sp, plan.ReplicationJournalCapacity.String())
		if err != nil {
			errMsg["replication_journal_capacity"] = err.Error()
		}
	}

	// set the capacity alert threshold - high or critical
	if len(errMsg) == 0 {
		if capacityAlertThresholdParam, ok := helper.IsCritcalAlert(plan, initialState); !ok {
			errSetCapacityAlertThreshold := pd.SetCapacityAlertThreshold(initialSpResponse.ID, capacityAlertThresholdParam)
			if errSetCapacityAlertThreshold != nil {
				errMsg["capacity_alert_threshold"] = errSetCapacityAlertThreshold.Error()
			}
		}
	}

	// set the protected maintenance mode IO priority policy
	if (len(errMsg) == 0) && ((!plan.ProtectedMaintenanceModeIoPriorityPolicy.IsUnknown() && !plan.ProtectedMaintenanceModeIoPriorityPolicy.IsNull()) ||
		(!plan.ProtectedMaintenanceModeNumOfConcurrentIosPerDevice.IsUnknown() && !plan.ProtectedMaintenanceModeNumOfConcurrentIosPerDevice.IsNull()) ||
		(!plan.ProtectedMaintenanceModeBwLimitPerDeviceInKbps.IsUnknown() && !plan.ProtectedMaintenanceModeBwLimitPerDeviceInKbps.IsNull())) {
		protectedMaintenance := &scaleiotypes.ProtectedMaintenanceModeParam{
			Policy: plan.ProtectedMaintenanceModeIoPriorityPolicy.ValueString(),
		}
		// when the value is null or unknown the below line will return 0 and if it's 0 then we don't need to add it to the payload
		if strconv.FormatInt(plan.ProtectedMaintenanceModeNumOfConcurrentIosPerDevice.ValueInt64(), 10) != "0" {
			protectedMaintenance.NumOfConcurrentIosPerDevice = strconv.FormatInt(plan.ProtectedMaintenanceModeNumOfConcurrentIosPerDevice.ValueInt64(), 10)
		}
		if strconv.FormatInt(plan.ProtectedMaintenanceModeBwLimitPerDeviceInKbps.ValueInt64(), 10) != "0" {
			protectedMaintenance.BwLimitPerDeviceInKbps = strconv.FormatInt(plan.ProtectedMaintenanceModeBwLimitPerDeviceInKbps.ValueInt64(), 10)
		}
		err := pd.SetProtectedMaintenanceModeIoPriorityPolicy(sp, protectedMaintenance)
		if err != nil {
			errMsg["protected_maintenance_mode"] = err.Error()
		}
	}

	// set rebalance enabled
	if len(errMsg) == 0 && !plan.RebalanceEnabled.IsUnknown() && !plan.RebalanceEnabled.IsNull() {
		err := pd.SetRebalanceEnabled(sp, plan.RebalanceEnabled.String())
		if err != nil {
			errMsg["rebalance_enabled"] = err.Error()
		}
	}

	// set the rebalance IO priority policy
	if (len(errMsg) == 0) && ((!plan.RebalanceIoPriorityPolicy.IsUnknown() && !plan.RebalanceIoPriorityPolicy.IsNull()) ||
		(!plan.RebalanceNumOfConcurrentIosPerDevice.IsUnknown() && !plan.RebalanceNumOfConcurrentIosPerDevice.IsNull()) ||
		(!plan.RebalanceBwLimitPerDeviceInKbps.IsUnknown() && !plan.RebalanceBwLimitPerDeviceInKbps.IsNull())) {
		rebalanceIoPriorityPolicy := &scaleiotypes.ProtectedMaintenanceModeParam{
			Policy: plan.RebalanceIoPriorityPolicy.ValueString(),
		}
		if strconv.FormatInt(plan.RebalanceNumOfConcurrentIosPerDevice.ValueInt64(), 10) != "0" {
			rebalanceIoPriorityPolicy.NumOfConcurrentIosPerDevice = strconv.FormatInt(plan.RebalanceNumOfConcurrentIosPerDevice.ValueInt64(), 10)
		}
		if strconv.FormatInt(plan.RebalanceBwLimitPerDeviceInKbps.ValueInt64(), 10) != "0" {
			rebalanceIoPriorityPolicy.BwLimitPerDeviceInKbps = strconv.FormatInt(plan.RebalanceBwLimitPerDeviceInKbps.ValueInt64(), 10)
		}
		err := pd.SetRebalanceIoPriorityPolicy(sp, rebalanceIoPriorityPolicy)
		if err != nil {
			errMsg["rebalance_io_priority_policy"] = err.Error()
		}
	}

	// set vtree migration IO priority policy
	if len(errMsg) == 0 && ((!plan.VtreeMigrationIoPriorityPolicy.IsUnknown() && !plan.VtreeMigrationIoPriorityPolicy.IsNull()) ||
		(!plan.VtreeMigrationNumOfConcurrentIosPerDevice.IsUnknown() && !plan.VtreeMigrationNumOfConcurrentIosPerDevice.IsNull()) ||
		(!plan.VtreeMigrationBwLimitPerDeviceInKbps.IsUnknown() && !plan.VtreeMigrationBwLimitPerDeviceInKbps.IsNull())) {
		vtreeMigrationPolicy := &scaleiotypes.ProtectedMaintenanceModeParam{
			Policy: plan.VtreeMigrationIoPriorityPolicy.ValueString(),
		}
		if strconv.FormatInt(plan.VtreeMigrationNumOfConcurrentIosPerDevice.ValueInt64(), 10) != "0" {
			vtreeMigrationPolicy.NumOfConcurrentIosPerDevice = strconv.FormatInt(plan.VtreeMigrationNumOfConcurrentIosPerDevice.ValueInt64(), 10)
		}
		if strconv.FormatInt(plan.VtreeMigrationBwLimitPerDeviceInKbps.ValueInt64(), 10) != "0" {
			vtreeMigrationPolicy.BwLimitPerDeviceInKbps = strconv.FormatInt(plan.VtreeMigrationBwLimitPerDeviceInKbps.ValueInt64(), 10)
		}
		err := pd.SetVTreeMigrationIOPriorityPolicy(sp, vtreeMigrationPolicy)
		if err != nil {
			errMsg["vtree_migration_io_priority_policy"] = err.Error()
		}
	}

	// set rebuild enabled
	if (len(errMsg) == 0) && !plan.RebuildEnabled.IsUnknown() && !plan.RebuildEnabled.IsNull() {
		err := pd.SetRebuildEnabled(sp, plan.RebuildEnabled.String())
		if err != nil {
			errMsg["rebuild_enabled"] = err.Error()
		}
	}

	// set rebuild rebalance parallelism
	if (len(errMsg) == 0) && !plan.RebuildRebalanceParallelism.IsUnknown() && !plan.RebuildRebalanceParallelism.IsNull() {
		err := pd.SetRebuildRebalanceParallelismParam(sp, plan.RebuildRebalanceParallelism.String())
		if err != nil {
			errMsg["rebuild_rebalance_parallelism"] = err.Error()
		}
	}

	// set the fragmentation
	if (len(errMsg) == 0) && !plan.Fragmentation.IsUnknown() {
		err := pd.Fragmentation(sp, plan.Fragmentation.ValueBool())
		if err != nil {
			errMsg["fragmentation"] = err.Error()
		}
	}

	if len(errMsg) > 0 {
		failureMessage := ""
		for key, value := range errMsg {
			failureMessage += key + " : " + value + ", "
		}
		failureMessage = strings.TrimSuffix(failureMessage, ", ")
		resp.Diagnostics.AddError(
			fmt.Sprintf("Failure Message: [%v]", failureMessage),
			failureMessage)
		if !plan.ReplicationJournalCapacity.IsNull() && plan.ReplicationJournalCapacity.ValueInt64() != 0 {
			errReplicationSetting := pd.SetReplicationJournalCapacity(sp, "0")
			if err != nil {
				resp.Diagnostics.AddError(
					"Error setting replication journal capacity",
					"Error setting replication journal capacity to 0 as the creation was not successful "+errReplicationSetting.Error(),
				)
			}
		}

		err = pd.DeleteStoragePool(plan.Name.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				"Error Deleting Storagepool",
				"Couldn't Delete Storagepool "+err.Error(),
			)
		} else {
			return
		}

	}

	spResponse, err := pd.FindStoragePool(sp, "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			"Error getting Storagepool after creation",
			"Could not get Storagepool, unexpected error: "+err.Error(),
		)
		return
	}

	state := helper.UpdateStoragepoolState(spResponse, plan)
	tflog.Debug(ctx, "Create Storagepool :-- "+helper.PrettyJSON(sp))
	diags = resp.State.Set(ctx, state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Function used to Read Storagepool Resource
func (r *storagepoolResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	tflog.Debug(ctx, "Read Storagepool")
	// Get current state
	var state models.StoragepoolResourceModel

	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	spr, err := r.system.GetStoragePoolByID(state.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			fmt.Sprintf("Could not get storagepool by ID %s", state.ID.ValueString()),
			err.Error(),
		)
		return
	}
	spResponse := helper.UpdateStoragepoolState(spr, state)

	tflog.Debug(ctx, "Read Storagepool :-- "+helper.PrettyJSON(spr))
	diags = resp.State.Set(ctx, spResponse)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Function used to Update Storagepool Resource
func (r *storagepoolResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	tflog.Debug(ctx, "Update Storagepool")
	// Retrieve values from plan
	var plan models.StoragepoolResourceModel
	var err1 error

	diags := req.Plan.Get(ctx, &plan)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	//Get Current State
	var state models.StoragepoolResourceModel
	diags = req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	pd, err := helper.GetNewProtectionDomainEx(r.client, plan.ProtectionDomainID.ValueString(), plan.ProtectionDomainName.ValueString(), "")
	if err != nil {
		resp.Diagnostics.AddError(
			"Error getting Protection Domain",
			"Could not get Protection Domain, unexpected err: "+err.Error(),
		)
		return
	}

	spResponse, err := pd.FindStoragePool(state.ID.ValueString(), "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			"Error while getting Storagepool", err.Error(),
		)
		return
	}

	if plan.Name.ValueString() != state.Name.ValueString() {
		_, err := helper.ModifyStoragePoolName(pd, state.ID.ValueString(), plan.Name.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				"Error while updating name of Storagepool", err.Error(),
			)
		}
	}

	if plan.MediaType.ValueString() != state.MediaType.ValueString() {
		_, err := pd.ModifyStoragePoolMedia(state.ID.ValueString(), plan.MediaType.ValueString())
		if err != nil {
			resp.Diagnostics.AddError(
				"Error while updating media type of Storagepool", err.Error(),
			)
		}
	}

	rm := goscaleio.NewStoragePoolEx(r.client, spResponse)

	if !plan.UseRmcache.IsUnknown() && !state.UseRmcache.Equal(plan.UseRmcache) {
		err := rm.ModifyRMCache(plan.UseRmcache.String())
		if err != nil {
			resp.Diagnostics.AddError(
				"Error while updating rm_cache of Storagepool", err.Error(),
			)
		}
	}

	if !plan.UseRfcache.IsUnknown() && !state.UseRfcache.Equal(plan.UseRfcache) {
		if plan.UseRfcache.String() == "true" {
			_, err1 = pd.EnableRFCache(spResponse.ID)

		} else {
			_, err1 = pd.DisableRFCache(spResponse.ID)
		}
	}

	if !plan.ZeroPaddingEnabled.IsUnknown() &&
		!state.ZeroPaddingEnabled.Equal(plan.ZeroPaddingEnabled) {
		errZeroPaddingEnabled := pd.EnableOrDisableZeroPadding(spResponse.ID, plan.ZeroPaddingEnabled.String())
		if errZeroPaddingEnabled != nil {
			resp.Diagnostics.AddError(
				"Error while updating ZeroPadding settings of Storagepool", errZeroPaddingEnabled.Error(),
			)
		}
	}

	if !plan.ReplicationJournalCapacity.IsUnknown() &&
		!state.ReplicationJournalCapacity.Equal(plan.ReplicationJournalCapacity) {
		errReplicationJournalCapacity := pd.SetReplicationJournalCapacity(spResponse.ID, strconv.FormatInt(plan.ReplicationJournalCapacity.ValueInt64(), 10))
		if errReplicationJournalCapacity != nil {
			resp.Diagnostics.AddError(
				"Error while updating ReplicationJournalCapacity of Storagepool", errReplicationJournalCapacity.Error(),
			)
		}
	}

	if capacityAlertThresholdParam, ok := helper.IsCritcalAlert(plan, state); !ok {
		errSetCapacityAlertThreshold := pd.SetCapacityAlertThreshold(spResponse.ID, capacityAlertThresholdParam)
		if errSetCapacityAlertThreshold != nil {
			resp.Diagnostics.AddError(
				"Error while updating Capacity Alert Thresholds of Storagepool", errSetCapacityAlertThreshold.Error(),
			)
		}
	}

	if protectedMaintenanceModeParam, ok := helper.IsProtectedMaintenance(plan, state); !ok {
		errProtectedMaintenanceModeIoPriorityPolicy := pd.SetProtectedMaintenanceModeIoPriorityPolicy(spResponse.ID, protectedMaintenanceModeParam)
		if errProtectedMaintenanceModeIoPriorityPolicy != nil {
			resp.Diagnostics.AddError(
				"Error while updating Protect Maintenance Policy/NumOfConcurrentIosPerDevice/BwLimitPerDeviceInKbps of Storagepool", errProtectedMaintenanceModeIoPriorityPolicy.Error(),
			)
		}
	}

	if !plan.RebalanceEnabled.IsUnknown() &&
		!state.RebalanceEnabled.Equal(plan.RebalanceEnabled) {
		err := pd.SetRebalanceEnabled(spResponse.ID, plan.RebalanceEnabled.String())
		if err != nil {
			resp.Diagnostics.AddError(
				fmt.Sprintf("Error while updating rebalance enabled to %s", plan.RebalanceEnabled.String()),
				err.Error(),
			)
		}
	}

	if rebalanceIoPriorityPolicy, ok := helper.IsRebalance(plan, state); !ok {
		errRebalanceIoPrioritypolicy := pd.SetRebalanceIoPriorityPolicy(spResponse.ID, rebalanceIoPriorityPolicy)
		if errRebalanceIoPrioritypolicy != nil {
			resp.Diagnostics.AddError(
				"Error while updating Rebalance Policy/NumOfConcurrentIosPerDevice/BwLimitPerDeviceInKbps of Storagepool", errRebalanceIoPrioritypolicy.Error(),
			)
		}
	}

	if vtreeMigrationPolicy, ok := helper.IsVtreeMigration(plan, state); !ok {
		errVtreeMigrationIoPriorityPolicy := pd.SetVTreeMigrationIOPriorityPolicy(spResponse.ID, vtreeMigrationPolicy)
		if errVtreeMigrationIoPriorityPolicy != nil {
			resp.Diagnostics.AddError(
				"Error while updating Vtree Migration Policy/NumOfConcurrentIosPerDevice/BwLimitPerDeviceInKbps of Storagepool", errVtreeMigrationIoPriorityPolicy.Error(),
			)
		}
	}

	if !plan.SparePercentage.IsUnknown() &&
		!state.SparePercentage.Equal(plan.SparePercentage) {
		errSparePercentage := pd.SetSparePercentage(spResponse.ID, strconv.FormatInt(plan.SparePercentage.ValueInt64(), 10))
		if errSparePercentage != nil {
			resp.Diagnostics.AddError(
				"Error while updating SparePercentage of Storagepool", errSparePercentage.Error(),
			)
		}
	}

	if !plan.RmCacheWriteHandlingMode.IsUnknown() &&
		!state.RmCacheWriteHandlingMode.Equal(plan.RmCacheWriteHandlingMode) {
		errRmCacheWriteHandlingMode := pd.SetRMcacheWriteHandlingMode(spResponse.ID, plan.RmCacheWriteHandlingMode.ValueString())
		if errRmCacheWriteHandlingMode != nil {
			resp.Diagnostics.AddError(
				"Error while updating RmCacheWriteHandlingMode of Storagepool", errRmCacheWriteHandlingMode.Error(),
			)
		}
	}

	if !plan.RebuildEnabled.IsUnknown() &&
		!state.RebuildEnabled.Equal(plan.RebuildEnabled) {
		errRebuildEnabled := pd.SetRebuildEnabled(spResponse.ID, plan.RebuildEnabled.String())
		if errRebuildEnabled != nil {
			resp.Diagnostics.AddError(
				"Error while updating RebuildEnabled of Storagepool", errRebuildEnabled.Error(),
			)
		}
	}

	if !plan.RebuildRebalanceParallelism.IsUnknown() &&
		!state.RebuildRebalanceParallelism.Equal(plan.RebuildRebalanceParallelism) {
		errRebuildRebalanceParallelism := pd.SetRebuildRebalanceParallelismParam(spResponse.ID, strconv.FormatInt(plan.RebuildRebalanceParallelism.ValueInt64(), 10))
		if errRebuildRebalanceParallelism != nil {
			resp.Diagnostics.AddError(
				"Error updating RebuildRebalanceParallelism settings of Storagepool", errRebuildRebalanceParallelism.Error(),
			)
		}
	}

	if !plan.Fragmentation.IsUnknown() &&
		!state.Fragmentation.Equal(plan.Fragmentation) {
		errFragmentation := pd.Fragmentation(spResponse.ID, plan.Fragmentation.ValueBool())
		if errFragmentation != nil {
			resp.Diagnostics.AddError(
				"Error updating Fragmentation settings of Storagepool", errFragmentation.Error(),
			)
		}
	}

	if err1 != nil {
		resp.Diagnostics.AddError(
			"Error while updating rf_cache of Storagepool", err.Error(),
		)
	}

	spResponse, err = pd.FindStoragePool(state.ID.ValueString(), "", "")
	if err != nil {
		resp.Diagnostics.AddError(
			"Error while getting Storagepool", err.Error(),
		)
		return
	}

	state1 := helper.UpdateStoragepoolState(spResponse, state)
	if plan.ProtectionDomainName.ValueString() != state.ProtectionDomainName.ValueString() {
		if !plan.ProtectionDomainName.IsNull() {
			pdnameUpdate, err := r.system.FindProtectionDomain("", plan.ProtectionDomainName.ValueString(), "")
			if err != nil {
				resp.Diagnostics.AddError(
					fmt.Sprintf("Unable to read name of protection domain of ID %s for Storagepool %s", spResponse.ProtectionDomainID, spResponse.Name),
					err.Error(),
				)
			}
			state1.ProtectionDomainName = types.StringValue(pdnameUpdate.Name)
		} else if plan.ProtectionDomainName.IsNull() {
			state1.ProtectionDomainName = types.StringNull()
		}
	}
	tflog.Debug(ctx, "Update Storagepool :-- "+helper.PrettyJSON(spResponse))
	diags = resp.State.Set(ctx, state1)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
}

// Function used to Delete Storagepool Resource
func (r *storagepoolResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	tflog.Debug(ctx, "Delete Storagepool")
	// Retrieve values from state
	var state models.StoragepoolResourceModel

	diags := req.State.Get(ctx, &state)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}

	pd, err := helper.GetNewProtectionDomainEx(r.client, state.ProtectionDomainID.ValueString(), state.ProtectionDomainName.ValueString(), "")
	if err != nil {
		resp.Diagnostics.AddError(
			"Error getting Protection Domain",
			"Could not get Protection Domain, unexpected err: "+err.Error(),
		)
		return
	}

	err = pd.DeleteStoragePool(state.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError(
			"Error Deleting Storagepool",
			"Couldn't Delete Storagepool "+err.Error(),
		)
		return
	}

	if resp.Diagnostics.HasError() {
		return
	}
	resp.State.RemoveResource(ctx)
}

// Function used to ImportState for Storagepool Resource
func (r *storagepoolResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	// ImportStatePassthroughID is a no-op when req.ID is empty (it only sets the
	// id attribute when non-empty, to support identity-based import). Without
	// this guard, importing with an empty ID leaves the entire state null,
	// which Read() cannot handle and surfaces a confusing framework-level
	// "Value Conversion Error" instead of a clear message.
	if req.ID == "" {
		resp.Diagnostics.AddError("Could not get storagepool", "Please provide a valid storage pool ID")
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
