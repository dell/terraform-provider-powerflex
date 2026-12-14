<!--
Copyright (c) 2022-2026 Dell Inc., or its subsidiaries. All Rights Reserved.

Licensed under the Mozilla Public License Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://mozilla.org/MPL/2.0/

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
-->
# v1.9.1 (December 2026)

## Release Summary

This patch release addresses critical defects discovered in the v1.9.0 Gen2 (5.x) release, including import failures, payload errors, and crash conditions, along with fixes for OS command injection in remote command execution and security dependency updates.

## Bug Fixes

* Fixed Gen2 storage pool datasource returning 404 when queried via SpSds relationship (issue #68).
* Fixed Gen2 API path inconsistency where some endpoints used `Type::{id}` instead of `Type/{id}` (issue #69).
* Fixed PMEM media type not accepted as a valid enum value for device and device group resources (issue #70).
* Fixed Gen2 storage pool creation payload — removed unsupported fields and added required `gen`, `numDataSlices`, `numProtectionSlices`, `physicalSizeGB`/`useAllAvailableCapacity`, and `deviceGroupId` fields.
* Fixed `physical_size_gb` and `use_all_available_capacity` attributes remaining Unknown after apply, breaking all storage pool creation (Gen1 and Gen2).
* Fixed FaultSet resource rename operation missing a return statement, causing the update to proceed without applying the change.
* Fixed mock server state-machine bugs in SDC volume mapping and template clone operations.
* Fixed storage pool import with empty ID surfacing a confusing framework error instead of a clear validation message.
* Fixed Gen2 device Update() crashing on rename when created via `storage_node_id` due to unconditional SDS lookup.
* Fixed empty-ID import guard missing across 18 resources (device, fault_set, device_group_v2, storage_node_v2, system, snapshot_policy, sds, sdc_volumes_mapping, sdc_host, resource_group, resource_credential, replication_pair, replication_consistency_group, protection_domain, peer_system, nvme_target, nvme_host, cluster), and fixed `package_resource.go` no-op import.

## Security

* Fixed OS command injection in the remote command execution used by the `powerflex_sdc_host` and `powerflex_peer_system` resources (issue #132). All values interpolated into SSH and ESXi commands are now shell-quoted, values used in WinRM/PowerShell commands are validated, and log redaction of quoted secrets was hardened.
* Credentials are no longer passed on command lines: `scli --login` reads the management password from its terminal prompt, and `curl` reads the user name and password from a configuration on stdin.
* Added plan-time validation for `powerflex_peer_system` hosts, user names and passwords (including control characters in `management_password` and `ssh_password`), and for `powerflex_sdc_host` `linux_drv_cfg`, `windows_drv_cfg`, `remote.dir`, `esxi.guid` and `clusters_mdm_ips`. Windows MDM IPs are validated as IP addresses or host names.
* Upgraded `golang.org/x/crypto` from v0.57.0 to v0.58.0 to address Black Duck reported vulnerabilities.
* Upgraded dependencies flagged by Black Duck: `github.com/go-jose/go-jose/v4` (v4.1.5→v4.1.9), `go.opentelemetry.io/otel` (v1.46.0→v1.47.0), `github.com/go-git/go-git/v5` (v5.19.2→v5.19.3), `github.com/go-chi/chi/v5` (v5.5.0), `github.com/yuin/goldmark` (v1.8.7) and `github.com/evanw/esbuild` (v0.28.2).
* Upgraded transitive dependencies: `golang.org/x/net` (v0.59.0→v0.61.0), `golang.org/x/sync` (v0.23.0→v0.25.0), `golang.org/x/sys` (v0.48.0→v0.49.0), `golang.org/x/text` (v0.42.0→v0.44.0), `golang.org/x/tools` (v0.49.0→v0.52.0), `golang.org/x/mod` (v0.41.0→v0.42.0).

# v1.9.0 (September 2026)

## Release Summary

The release supports resources and data sources mentioned in the Features section for Dell PowerFlex.

## Features

* Added Support for PowerFlex Gen2 (5.x) architecture.

### Resources

* `powerflex_storage_node` for managing Gen2 Storage Nodes in PowerFlex.
* `powerflex_device_group` for managing Gen2 Device Groups in PowerFlex.
* `powerflex_device_action` for performing Gen2 device actions (activate, clear_error, set_capacity_limit) in PowerFlex.
* `powerflex_storage_pool_erasure_coding` for managing Erasure Coding policy on Gen2 Storage Pools in PowerFlex.
* `powerflex_volume_action` for performing Gen2 volume actions (refresh, restore, map/unmap host) in PowerFlex.

### Data Sources

* `powerflex_storage_node` for reading Gen2 Storage Node details in PowerFlex.
* `powerflex_device_group` for reading Gen2 Device Group details in PowerFlex.

### Enhancements

* Added support for configuring the PowerFlex provider using environment variables.
* Added Gen2 5.x attributes (`storage_node_id`, `device_group_id`, `erasure_coding_policy`, `protection_scheme`, `compression_method`) to existing `powerflex_device` and `powerflex_storage_pool` resources, with backward compatible deprecation of `sds_id`/`sds_name`.
* Added IP address validation for MDM IP list values.
* Added a migration guide for moving from PowerFlex 4.x to 5.x.

### Bug Fixes

* Fixed an issue where volumes not managed by Terraform were incorrectly unmapped from the SDC during a `terraform destroy` of `powerflex_sdc_volumes_mapping`.
* Fixed `powerflex_template` and `powerflex_node` data sources to fall back to Bearer authentication on PFMP 5.1.
* Fixed Gen2 resource attributes remaining unknown after apply.

### Security

* Marked credential fields as sensitive across PowerFlex resource and data source schemas (CWE-532).
* Replaced insecure SSH host key handling with `known_hosts` based validation (CWE-295).
* Gated `InsecureSkipVerify` on the provider `insecure` flag for Bearer authentication fallbacks (CWE-295).
* Upgraded dependencies to address Black Duck reported vulnerabilities.

# v1.8.0 (March 2025)

## Release Summary

The release supports resources and data sources mentioned in the Features section for Dell PowerFlex.

## Features

* Added Support for Powerflex Appliance 4.6.1

### Resources

* `powerflex_resource_credential` for managing resource credential details in PowerFlex.
* `powerflex_template_clone` for cloning pre-existing sample resource group templates

### Data Sources

* `powerflex_resource_credential` for reading resource credential details in PowerFlex.
  
### Enhancements

* Added support for SDT deployment using Cluster resource.

# v1.7.0 (December 2024)

## Release Summary

The release supports resources and data sources mentioned in the Features section for Dell PowerFlex.

## Features

### Resources

* `powerflex_peer_system` for managing Peer Systems in PowerFlex.
* `powerflex_replication_consistency_group` for managing Replication Consistency Groups in PowerFlex.
* `powerflex_replication_pair` for managing Replication Pairs in PowerFlex.
* `powerflex_replication_consistency_group_action` for performing action on Replication Consistency Group in PowerFlex.
* `powerflex_nvme_host` for managing NVMe Hosts in PowerFlex.
* `powerflex_nvme_target` for managing NVMe Targets in PowerFlex.

### Data Sources

* `powerflex_peer_system` for reading Peer System details in PowerFlex.
* `powerflex_replication_consistency_group` for reading Replication Consistency Group details in PowerFlex.
* `powerflex_replication_pair` for reading Replication Pair details in PowerFlex.
* `powerflex_nvme_host` for reading NVMe Host details in PowerFlex.
* `powerflex_nvme_target` for reading NVMe Target details in PowerFlex.
  
### Enhancements

* Added support for SDT deployment using Cluster resource.

### Limitations

* NVMe over TCP is supported in PowerFlex 4.0 and later versions, therefore `powerflex_nvme_host`, `powerflex_nvme_target` and SDT deployment using Cluster resource are not supported in PowerFlex 3.x.
* Due to certain limitations, updating the NVMe host in PowerFlex versions earlier than 4.6 is not supported

# v1.6.0 (Aug 2024)

### Removed Deprecated Resources
* `powerflex_service`
* `powerflex_sdc`

### New Resources and Datasources
* `powerflex_compatibility_management`
* `powerflex_compliance_report`
* `powerflex_os_repositiory`

# v1.5.0 (June 28, 2024)

## Release Summary

The release supports resources and data sources mentioned in the Features section for Dell PowerFlex.

## Features

### Resources

* `powerflex_firmware_repository` for managing firmware repository in PowerFlex.
* `powerflex_sdc_host` for managing SDCs in PowerFlex.
* `powerflex_system` for managing system level configuration in PowerFlex

### Data Sources

* `powerflex_firmware_repository` for reading firmware repository details in PowerFlex.
  
### Enhancements

* All existing resources and datasources are qualified against PowerFlex v4.5 on AWS.
* All existing resources and datasources are qualified against PowerFlex v4.6.
* Added support for multiple mdm ips in Cluster/SDC resource.
* Added support for passwordless authentication in Cluster resource.

### Deprecations

* Service Resource/Datasource is deprecated.
* SDC resource is deprecated.

# v1.4.0 (March 27, 2024)

## Release Summary

The release supports resources and data sources mentioned in the Features section for Dell PowerFlex.

## Features

### Resources

* `powerflex_service` for managing Service in PowerFlex.
* `powerflex_snapshot_policy` for managing Snapshot Policy in PowerFlex.

### Data Sources

* `powerflex_node` for reading Node(Resource) details in PowerFlex.
* `powerflex_template` for reading Template details in PowerFlex.
* `powerflex_service` for reading Service details in PowerFlex.
  
### Enhancements

* All existing resources and datasources are qualified against PowerFlex v4.5 on Azure.
* Added support for including SDS in fault set.
* Added support virtual ip/interfcaes in SDC resource.
  
### Bug Fixes

* For SDC Resource, Fixed the change in value of is_sdc from No to Yes, which was previously giving an error "Provider produced inconsistent results after apply".

# v1.3.0 (December 22, 2023)

## Release Summary

The release supports resources and data sources mentioned in the Features section for Dell PowerFlex.

## Features

### Resources

* `powerflex_fault_set` for managing Fault Set in PowerFlex.

### Data Sources

* `powerflex_fault_set` for reading Fault Set details in PowerFlex.

### Enhancements

* All existing resources and datasources are qualified against PowerFlex v4.5.
* Support installation for SDC on nodes running RockyLinux OS.

# v1.2.0 (September 27, 2023)

## Release Summary

The release supports resources and data sources mentioned in the Features section for Dell PowerFlex.

## Features

### Resources

* `powerflex_cluster` for deploying PowerFlex cluster.
* `powerflex_mdm_cluster` for managing MDM cluster in PowerFlex.
* `powerflex_user` for managing users in PowerFlex.

### Data Sources

* `powerflex_vtree` for reading VTree details in PowerFlex.

### Notes

* `name` attribute is removed from sdc resource.

# v1.1.0 (June 28, 2023)

## Release Summary

The release supports resources and data sources mentioned in the Features section for Dell PowerFlex.

## Features

### Resources

* `powerflex_device` for managing devices in PowerFlex.
* `powerflex_protection_domain` for managing protection domains in PowerFlex.
* `powerflex_package` for managing packages on the PowerFlex Gateway.

### Data Sources

* `powerflex_device` for reading devices in PowerFlex.

### Enhancements

* `powerflex_storage_pool` is enhanced to support additional attributes in PowerFlex.
* `powerflex_sdc` is enhanced to create/delete/import multiple SDCs in PowerFlex.

### Deprecations

* `name` attribute from SDC resource.

### Notes

* `sdc_list` attribute is removed from volume and snapshot resource.

# v1.0.1 (May 23, 2023)

## Release Summary

The release supports resources mentioned in the Features section for Dell PowerFlex.

## Features

### Resources

* `powerflex_sdc_volumes_mapping` for managing map/unmap operations between SDC and volumes in PowerFlex.

### Deprecations

* sdc_list attribute in powerflex_volume and powerflex_snapshot resource.

***
<br>

# v1.0.0 (Feb 27, 2023)

## Release Summary

The release supports resources and data sources mentioned in the Features section for Dell PowerFlex.

## Features

### Data Sources

* `powerflex_protection_domain` for reading protection domain in PowerFlex.
* `powerflex_sdc` for reading SDC in PowerFlex.
* `powerflex_sds` for reading SDS in PowerFlex.
* `powerflex_snapshot_policy` for reading snapshot policy in PowerFlex.
* `powerflex_storage_pool` for reading storage pool in PowerFlex.
* `powerflex_volume` for reading volume in PowerFlex.

### Resources

* `powerflex_sdc` for managing SDC in PowerFlex.
* `powerflex_sds` for managing SDS in PowerFlex.
* `powerflex_snapshot` for managing Snapshot in PowerFlex.
* `powerflex_storage_pool` for managing Storage Pool in PowerFlex.
* `powerflex_volume` for managing Volume in PowerFlex.

### Others

N/A

### Enhancements

N/A

### Bug Fixes

N/A
