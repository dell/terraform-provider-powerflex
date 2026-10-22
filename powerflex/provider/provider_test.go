/*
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
*/

package provider

import (
	"bufio"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	. "github.com/bytedance/mockey"
	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"golang.org/x/crypto/ssh"
	"golang.org/x/crypto/ssh/knownhosts"
)

var ProviderConfigForTesting = ``
var FunctionMocker *Mocker

type sdsDataPoints struct {
	SdsIP1             string
	SdsIP2             string
	SdsIP3             string
	SdsIP4             string
	SdsIP5             string
	SdsIP6             string
	SdsIP7             string
	SdsIP8             string
	SdsIP9             string
	SdsIP10            string
	SdsIP11            string
	SdcIP              string
	SdcIP1             string
	volName            string
	volName2           string
	volName3           string
	sdcName            string
	sdcName2           string
	sdcName3           string
	sdcHostExistingIP  string
	sdcHostWinIP       string
	sdcHostWinUserName string
	sdcHostWinPassword string
	sdcHostRPMIP       string
	sdcHostRPMUserName string
	sdcHostRPMPassword string
}

type sdcHostDataPoints struct {
	UbuntuIP       string
	UbuntuUser     string
	UbuntuPassword string
	UbuntuPort     string
	UbuntuPkgPath  string
	EsxiIP         string
	EsxiUser       string
	EsxiPassword   string
	EsxiPort       string
	EsxiPkgPath    string
	MdmIPs         []string
	CLS1           string
	CLS2           string
}

type gatewayDataPoints struct {
	primaryMDMIP       string
	secondaryMDMIP     string
	tbIP               string
	serverPassword     string
	mdmPassword        string
	liaPassword        string
	sdcServerIP        string
	clusterPrimaryIP   string
	clusterSecondaryIP string
	clusterTBIP        string
	virtualIP          string
	virtualInterface   string
	dataNetworkIP1     string
	dataNetworkIP2     string
	dataNetworkIP3     string
}

type mdmDataPoints struct {
	primaryMDMIP   string
	secondaryMDMIP string
	tbIP           string
	primaryMDMID   string
	secondaryMDMID string
	tbID           string
	standByIP1     string
	standByIP2     string
}

type complianceReportDataPoints struct {
	ResourceGroupID string
	IPAddress       string
	Compliant       string
	HostName        string
	ResourceID      string
	ServiceTag      string
}

func getNewSdsDataPointForTest() sdsDataPoints {
	var SdsResourceTestData sdsDataPoints

	envMap, err := loadEnvFile("powerflex.env")
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
		return SdsResourceTestData
	}

	SdsResourceTestData.SdsIP1 = setDefault(envMap["POWERFLEX_SDS_IP_1"], "tfacc_sds_1")
	SdsResourceTestData.SdsIP2 = setDefault(envMap["POWERFLEX_SDS_IP_2"], "tfacc_sds_2")
	SdsResourceTestData.SdsIP3 = setDefault(envMap["POWERFLEX_SDS_IP_3"], "tfacc_sds_3")
	SdsResourceTestData.SdsIP4 = setDefault(envMap["POWERFLEX_SDS_IP_4"], "tfacc_sds_4")
	SdsResourceTestData.SdsIP5 = setDefault(envMap["POWERFLEX_SDS_IP_5"], "tfacc_sds_5")
	SdsResourceTestData.SdsIP6 = setDefault(envMap["POWERFLEX_SDS_IP_6"], "tfacc_sds_6")
	SdsResourceTestData.SdsIP7 = setDefault(envMap["POWERFLEX_SDS_IP_7"], "tfacc_sds_7")
	SdsResourceTestData.SdsIP8 = setDefault(envMap["POWERFLEX_SDS_IP_8"], "tfacc_sds_8")
	SdsResourceTestData.SdsIP9 = setDefault(envMap["POWERFLEX_SDS_IP_9"], "tfacc_sds_9")
	SdsResourceTestData.SdsIP10 = setDefault(envMap["POWERFLEX_SDS_IP_10"], "tfacc_sds_10")
	SdsResourceTestData.SdsIP11 = setDefault(envMap["POWERFLEX_SDS_IP_11"], "tfacc_sds_11")
	SdsResourceTestData.SdcIP = setDefault(envMap["POWERFLEX_SDC_IP"], "tfacc_sdc_ip_1")
	SdsResourceTestData.SdcIP1 = setDefault(envMap["POWERFLEX_SDC_IP1"], "tfacc_sdc_ip_2")
	SdsResourceTestData.volName = setDefault(envMap["POWERFLEX_VOLUME_NAME"], "tfacc_volume_1")
	SdsResourceTestData.volName2 = setDefault(envMap["POWERFLEX_VOLUME_NAME_2"], "tfacc_volume_2")
	SdsResourceTestData.volName3 = setDefault(envMap["POWERFLEX_VOLUME_NAME_3"], "tfacc_volume_3")
	SdsResourceTestData.sdcName = setDefault(envMap["POWERFLEX_SDC_NAME"], "tfacc_sdc_name_1")
	SdsResourceTestData.sdcName2 = setDefault(envMap["POWERFLEX_SDC_NAME_2"], "tfacc_sdc_name_2")
	SdsResourceTestData.sdcName3 = setDefault(envMap["POWERFLEX_SDC_NAME_3"], "tfacc_sdc_name_3")
	SdsResourceTestData.sdcHostExistingIP = setDefault(envMap["POWERFLEX_SDC_HOST_EXISTING_IP"], "tfacc_sdc_host_existing_host_ip")
	SdsResourceTestData.sdcHostWinIP = setDefault(envMap["POWERFLEX_SDC_HOST_WINDOWS_IP"], "127.0.0.1")
	SdsResourceTestData.sdcHostWinUserName = setDefault(envMap["POWERFLEX_SDC_HOST_WINDOWS_USERNAME"], "tfacc_sdc_host_name")
	SdsResourceTestData.sdcHostWinPassword = setDefault(envMap["POWERFLEX_SDC_HOST_WINDOWS_PASSWORD"], "tfacc_sdc_host_password")
	SdsResourceTestData.sdcHostRPMIP = setDefault(envMap["POWERFLEX_SDC_HOST_LINUX_RPM_IP"], "127.0.0.1")
	SdsResourceTestData.sdcHostRPMUserName = setDefault(envMap["POWERFLEX_SDC_HOST_LINUX_RPM_USERNAME"], "tfacc_sdc_host_name")
	SdsResourceTestData.sdcHostRPMPassword = setDefault(envMap["POWERFLEX_SDC_HOST_LINUX_RPM_PASSWORD"], "tfacc_sdc_host_password")

	return SdsResourceTestData
}

func getNewSdcHostDataPointForTest() sdcHostDataPoints {
	var SdcHostDataPoints sdcHostDataPoints
	envMap, err := loadEnvFile("powerflex.env")
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
		return SdcHostDataPoints
	}

	SdcHostDataPoints.UbuntuIP = setDefault(envMap["POWERFLEX_SDC_IP_Ubuntu"], "127.0.0.1")
	SdcHostDataPoints.UbuntuUser = setDefault(envMap["POWERFLEX_SDC_USER_Ubuntu"], "ubuntuRoot")
	SdcHostDataPoints.UbuntuPassword = setDefault(envMap["POWERFLEX_SDC_PASSWORD_Ubuntu"], "secret")
	SdcHostDataPoints.UbuntuPort = setDefault(envMap["POWERFLEX_SDC_PORT_Ubuntu"], "2222")
	SdcHostDataPoints.UbuntuPkgPath = setDefault(envMap["POWERFLEX_SDC_PKG_PATH_Ubuntu"], "/tmp/tfaccsdc.tar")

	SdcHostDataPoints.EsxiIP = setDefault(envMap["POWERFLEX_SDC_IP_Esxi"], "127.0.0.1")
	SdcHostDataPoints.EsxiUser = setDefault(envMap["POWERFLEX_SDC_USER_Esxi"], "esxiRoot")
	SdcHostDataPoints.EsxiPassword = setDefault(envMap["POWERFLEX_SDC_PASSWORD_Esxi"], "secret")
	SdcHostDataPoints.EsxiPort = setDefault(envMap["POWERFLEX_SDC_PORT_Esxi"], "2222")
	SdcHostDataPoints.EsxiPkgPath = setDefault(envMap["POWERFLEX_SDC_PKG_PATH_Esxi"], "/tmp/tfaccsdc.tar")
	SdcHostDataPoints.CLS1 = setDefault(envMap["POWERFLEX_SDC_CLS_1"], "1.1.1.1,2.2.2.2")
	SdcHostDataPoints.CLS2 = setDefault(envMap["POWERFLEX_SDC_CLS_2"], "3.3.3.3,4.4.4.4")

	return SdcHostDataPoints
}

func getNewGatewayDataPointForTest() gatewayDataPoints {

	var GatewayDataPoints gatewayDataPoints

	envMap, err := loadEnvFile("powerflex.env")
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
		return GatewayDataPoints
	}

	GatewayDataPoints.primaryMDMIP = setDefault(envMap["POWERFLEX_PRIMARY_MDM_IP"], "tfacc_primary_mdm_ip")
	GatewayDataPoints.secondaryMDMIP = setDefault(envMap["POWERFLEX_SECONDARY_MDM_IP"], "tfacc_secondary_mdm_ip")
	GatewayDataPoints.tbIP = setDefault(envMap["POWERFLEX_TB_IP"], "tfacc_tb_ip")
	GatewayDataPoints.sdcServerIP = setDefault(envMap["POWERFLEX_SDC_SERVER_IP"], "tfacc_sdc_server_ip")
	GatewayDataPoints.serverPassword = setDefault(envMap["POWERFLEX_SERVER_PASSWORD"], "tfacc_server_password")
	GatewayDataPoints.mdmPassword = setDefault(envMap["POWERFLEX_MDM_PASSWORD"], "tfacc_mdm_password")
	GatewayDataPoints.liaPassword = setDefault(envMap["POWERFLEX_LIA_PASSWORD"], "tfacc_lia_password")
	GatewayDataPoints.clusterPrimaryIP = setDefault(envMap["POWERFLEX_CLUSTER_IP_1"], "tfacc_cluster_ip_1")
	GatewayDataPoints.clusterSecondaryIP = setDefault(envMap["POWERFLEX_CLUSTER_IP_2"], "tfacc_cluster_ip_2")
	GatewayDataPoints.clusterTBIP = setDefault(envMap["POWERFLEX_CLUSTER_IP_3"], "tfacc_cluster_ip_3")
	GatewayDataPoints.virtualIP = setDefault(envMap["POWERFLEX_VIRTUAL_IP"], "tfacc_cluster_virtual_ip")
	GatewayDataPoints.virtualInterface = setDefault(envMap["POWERFLEX_VIRTUAL_INTERFACE"], "tfacc_cluster_virtual_interface")
	GatewayDataPoints.dataNetworkIP1 = setDefault(envMap["POWERFLEX_DATA_NETWORK_IP1"], "tfacc_cluster_data_network_ip1")
	GatewayDataPoints.dataNetworkIP2 = setDefault(envMap["POWERFLEX_DATA_NETWORK_IP2"], "tfacc_cluster_data_network_ip2")
	GatewayDataPoints.dataNetworkIP3 = setDefault(envMap["POWERFLEX_DATA_NETWORK_IP3"], "tfacc_cluster_data_network_ip3")
	return GatewayDataPoints
}

func getMdmDataPointsForTest() mdmDataPoints {

	var MDMDataPoints mdmDataPoints

	envMap, err := loadEnvFile("powerflex.env")
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
		return MDMDataPoints
	}

	MDMDataPoints.primaryMDMIP = setDefault(envMap["POWERFLEX_PRIMARY_MDM_IP"], "tfacc_primary_mdm_ip")
	MDMDataPoints.secondaryMDMIP = setDefault(envMap["POWERFLEX_SECONDARY_MDM_IP"], "tfacc_secondary_mdm_ip")
	MDMDataPoints.tbIP = setDefault(envMap["POWERFLEX_TB_IP"], "tfacc_tb_ip")
	MDMDataPoints.primaryMDMID = setDefault(envMap["POWERFLEX_PRIMARY_MDM_ID"], "tfacc_primary_mdm_id")
	MDMDataPoints.secondaryMDMID = setDefault(envMap["POWERFLEX_SECONDARY_MDM_ID"], "tfacc_secondary_mdm_id")
	MDMDataPoints.tbID = setDefault(envMap["POWERFLEX_TB_ID"], "tfacc_tb_id")
	MDMDataPoints.standByIP1 = setDefault(envMap["POWERFLEX_STANDBY_MDM_IP1"], "1.1.1.1")
	MDMDataPoints.standByIP2 = setDefault(envMap["POWERFLEX_STANDBY_MDM_IP2"], "1.1.1.2")

	return MDMDataPoints
}

func getComplianceReportDataForTest() complianceReportDataPoints {
	var ComplianceReportDataPoints complianceReportDataPoints
	envMap, err := loadEnvFile("powerflex.env")
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
		return ComplianceReportDataPoints
	}

	ComplianceReportDataPoints.Compliant = setDefault(envMap["POWERFLEX_COMP_REP_COMPLIANT"], "true")
	ComplianceReportDataPoints.ResourceID = setDefault(envMap["POWERFLEX_COMP_REP_ID"], "tfacc_compliance_report_id")
	ComplianceReportDataPoints.ResourceGroupID = setDefault(envMap["POWERFLEX_COMP_REP_GROUP_ID"], "tfacc_compliance_report_group_id")
	ComplianceReportDataPoints.HostName = setDefault(envMap["POWERFLEX_COMP_REP_HOST_NAME"], "tfacc_compliance_report_host_name")
	ComplianceReportDataPoints.ServiceTag = setDefault(envMap["POWERFLEX_COMP_REP_SERVICE_TAG"], "tfacc_compliance_report_service_tag")
	ComplianceReportDataPoints.IPAddress = setDefault(envMap["POWERFLEX_COMP_REP_IP_ADDRESS"], "tfacc_compliance_report_ip_address")
	return ComplianceReportDataPoints
}

var globalEnvMap = getEnvMap()
var SdsResourceTestData = getNewSdsDataPointForTest()
var SdcHostResourceTestData = getNewSdcHostDataPointForTest()
var GatewayDataPoints = getNewGatewayDataPointForTest()
var SDCMappingResourceID2 = setDefault(globalEnvMap["POWERFLEX_SDC_VOLUMES_MAPPING_ID2"], "tfacc_sdc_volumes_mapping_id2")
var SDCMappingResourceName2 = setDefault(globalEnvMap["POWERFLEX_SDC_VOLUMES_MAPPING_NAME2"], "tfacc_sdc_volumes_mapping_name2")
var SDCVolName = setDefault(globalEnvMap["POWERFLEX_SDC_VOLUMES_MAPPING_NAME"], "tfacc_sdc_volumes_mapping_name")
var SdsID = setDefault(globalEnvMap["POWERFLEX_DEVICE_SDS_ID"], "tfacc_device_sds_id")
var MDMDataPoints = getMdmDataPointsForTest()
var StoragePoolName = setDefault(globalEnvMap["POWERFLEX_STORAGE_POOL_NAME"], "tfacc_storage_pool_name")
var ProtectionDomainID = setDefault(globalEnvMap["POWERFLEX_PROTECTION_DOMAIN_ID"], "tfacc_protection_domain_id")
var ProtectionDomainIDSds = setDefault(globalEnvMap["POWERFLEX_PROTECTION_DOMAIN_ID_SDS"], "tfacc_protection_domain_id_sds")
var username = setDefault(globalEnvMap["POWERFLEX_USERNAME"], "test")
var password = setDefault(globalEnvMap["POWERFLEX_PASSWORD"], "test")
var endpoint = setDefault(globalEnvMap["POWERFLEX_ENDPOINT"], "http://localhost:3002")
var insecure = setDefault(globalEnvMap["POWERFLEX_INSECURE"], "false")
var SourceLocation = setDefault(globalEnvMap["POWERFLEX_SOURCE_LOCATION"], "tfacc_source_location")
var FirmwareRepoID1 = setDefault(globalEnvMap["POWERFLEX_FIRMWARE_REPO_ID1"], "tfacc_firmware_repo_id1")
var FirmwareRepoID2 = setDefault(globalEnvMap["POWERFLEX_FIRMWARE_REPO_ID2"], "tfacc_firmware_repo_id2")
var FirmwareRepoName1 = setDefault(globalEnvMap["POWERFLEX_FIRMWARE_REPO_NAME1"], "tfacc_firmware_repo_name1")
var FirmwareRepoName2 = setDefault(globalEnvMap["POWERFLEX_FIRMWARE_REPO_NAME2"], "tfacc_firmware_repo_name2")
var ComplianceReportDataPoints = getComplianceReportDataForTest()
var OSRepoSourcePath = setDefault(globalEnvMap["POWERFLEX_OS_REPO_SOURCE_PATH"], "tfacc_os_repo_source_path")
var OSRepoID1 = setDefault(globalEnvMap["POWERFLEX_OS_REPO_ID1"], "tfacc_os_repo_id1")
var OSRepoName1 = setDefault(globalEnvMap["POWERFLEX_OS_REPO_NAME1"], "tfacc_os_repo_name1")
var OSRepoState = setDefault(globalEnvMap["POWERFLEX_OS_REPO_STATE"], "available")
var OSRepoImageType = setDefault(globalEnvMap["POWERFLEX_OS_REPO_IMAGE_TYPE"], "vmware_esxi")
var OSRepoType = setDefault(globalEnvMap["POWERFLEX_OS_REPO_TYPE"], "ISO")
var OSRepoCreatedBy = setDefault(globalEnvMap["POWERFLEX_OS_REPO_CREATED_BY"], "system")
var FaultSetID = setDefault(globalEnvMap["POWERFLEX_FAULT_SET_ID"], "1EE7752911111112")
var RpName = setDefault(globalEnvMap["POWERFLEX_RP_NAME"], "tfacc_rp_name")
var RpSourceVolumeID = setDefault(globalEnvMap["POWERFLEX_RP_SOURCE_VOLUME_ID"], "tfacc_rp_source_volume_id")
var RpDestinationVolumeID = setDefault(globalEnvMap["POWERFLEX_RP_DESTINATION_VOLUME_ID"], "tfacc_rp_destination_volume_id")
var RcgID = setDefault(globalEnvMap["POWERFLEX_RCG_ID"], "tfacc_rcg_id")
var SourceProtectionDomainID = setDefault(globalEnvMap["POWERFLEX_SOURCE_PROTECTION_DOMAIN_ID"], "tfacc_source_protection_domain_id")
var RemoteProtectionDomainID = setDefault(globalEnvMap["POWERFLEX_REMOTE_PROTECTION_DOMAIN_ID"], "tfacc_remote_protection_domain_id")
var DestinationSystemID = setDefault(globalEnvMap["POWERFLEX_DESTINATION_SYSTEM_ID"], "tfacc_destination_system_id")
var PeerMdmName = setDefault(globalEnvMap["POWERFLEX_PEER_MDM_NAME"], "tfacc_peer_mdm_name")
var PeerMdmID = setDefault(globalEnvMap["POWERFLEX_PEER_MDM_ID"], "tfacc_peer_mdm_id")
var PeerMdmPort = setDefault(globalEnvMap["POWERFLEX_PEER_MDM_PORT"], "2222")
var PeerMdmCouplingRC = setDefault(globalEnvMap["POWERFLEX_PEER_MDM_COUPLING_RC"], "tfacc_peer_mdm_coupling_rc")
var NVMeHostName = setDefault(globalEnvMap["POWERFLEX_NVME_HOST_NAME"], "nvme_acc_client1001")
var NVMeHostNameCreate = setDefault(globalEnvMap["POWERFLEX_NVME_HOST_NAME_CREATE"], "nvme_acc_client1002")
var NVMeHostNameUpdate = setDefault(globalEnvMap["POWERFLEX_NVME_HOST_NAME_UPDATE"], "nvme_acc_client1002_update")
var NVMeHostNqn = setDefault(globalEnvMap["POWERFLEX_NVME_HOST_NQN"], "nqn.2014-08.org.nvmexpress:uuid:a10e4d56-a2c0-4cab-9a0a-9a7a4ebb8c0e")
var NVMeTargetName = setDefault(globalEnvMap["POWERFLEX_NVME_TARGET_NAME"], "mock-name-1")
var NVMeTargetNameCreate = setDefault(globalEnvMap["POWERFLEX_NVME_TARGET_NAME_CREATE"], "tfacc_nvme_target_name")
var NVMeTargetNameUpdate = setDefault(globalEnvMap["POWERFLEX_NVME_TARGET_NAME_UPDATE"], "tfacc_nvme_target_name_update")
var NVMeTargetIP1 = setDefault(globalEnvMap["POWERFLEX_NVME_TARGET_IP1"], "172.169.2.23")
var NVMeTargetIP2 = setDefault(globalEnvMap["POWERFLEX_NVME_TARGET_IP2"], "172.169.3.23")
var TemplateName = setDefault(globalEnvMap["POWERFLEX_TEMPLATE_NAME"], "block-only")
var OriginalTemplateID = setDefault(globalEnvMap["POWERFLEX_ORIGINAL_TEMPLATE_ID"], "de0874f9-5f40-4eaf-b0ae-c91b2aecbdb7")
var DeviceGroupID = setDefault(globalEnvMap["POWERFLEX_DEVICE_GROUP_ID"], "tfacc_device_group_id")
var StorageNodeID = setDefault(globalEnvMap["POWERFLEX_STORAGE_NODE_ID"], "tfacc_storage_node_id")

func getEnvMap() map[string]string {
	envMap, err := loadEnvFile("powerflex.env")
	if err != nil {
		log.Fatal("Error loading .env file: ", err)
		return envMap
	}
	return envMap
}

func init() {
	ProviderConfigForTesting = fmt.Sprintf(`
		provider "powerflex" {
			username = "%s"
			password = "%s"
			endpoint = "%s"
			insecure = %s
			timeout = 120
		}
	`, username, password, endpoint, insecure)
	// Set the specific TF_ACC test environment
	os.Setenv("TF_ACC", globalEnvMap["TF_ACC"])

	// Reset mock server state machines before test suite starts
	resetMockServerState()

	// Seed known_hosts for the mock SSH server used by SDC host tests. The mock
	// server generates a new ephemeral host key on every restart, which would
	// otherwise cause "key mismatch" failures against a stale known_hosts entry
	// (see client/sshClient.go, ECS02C-1204 known_hosts based host key validation).
	seedSSHKnownHosts("127.0.0.1:2222")
}

// resetMockServerState calls the mock server's reset endpoint to clear all state machines.
// This ensures each test suite run starts with a clean slate.
func resetMockServerState() {
	resetURL := endpoint + "/api/test/reset-state"
	resp, err := http.Post(resetURL, "application/json", nil)
	if err != nil {
		log.Printf("Warning: Could not reset mock server state: %v", err)
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 200 {
		log.Println("Mock server state reset successfully")
	} else {
		log.Printf("Warning: Mock server state reset returned status %d", resp.StatusCode)
	}
}

// seedSSHKnownHosts captures the current host key presented by the mock SSH
// server at addr and (re)writes a matching entry into the local known_hosts
// file, replacing any stale entry for the same address. This keeps SDC host
// unit tests working across mock server restarts without weakening the
// provider's real host key validation.
func seedSSHKnownHosts(addr string) {
	conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
	if err != nil {
		log.Printf("Warning: Could not reach mock SSH server at %s to seed known_hosts: %v", addr, err)
		return
	}
	defer conn.Close()

	var hostKey ssh.PublicKey
	sshConfig := &ssh.ClientConfig{
		User: "known-hosts-probe",
		Auth: []ssh.AuthMethod{ssh.Password("known-hosts-probe")},
		HostKeyCallback: func(_ string, _ net.Addr, key ssh.PublicKey) error {
			hostKey = key
			return nil
		},
		Timeout: 2 * time.Second,
	}
	// Authentication is expected to fail; we only need the host key, which is
	// captured during the handshake before authentication is attempted.
	if sshConn, chans, reqs, err := ssh.NewClientConn(conn, addr, sshConfig); err == nil {
		_ = ssh.NewClient(sshConn, chans, reqs).Close()
	}
	if hostKey == nil {
		log.Printf("Warning: Could not capture host key from %s to seed known_hosts", addr)
		return
	}

	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Printf("Warning: Could not resolve home directory to seed known_hosts: %v", err)
		return
	}
	sshDir := filepath.Join(homeDir, ".ssh")
	if err := os.MkdirAll(sshDir, 0700); err != nil {
		log.Printf("Warning: Could not create .ssh directory to seed known_hosts: %v", err)
		return
	}
	knownHostsPath := filepath.Join(sshDir, "known_hosts")

	existing, _ := os.ReadFile(knownHostsPath)
	var kept []string
	for _, line := range strings.Split(string(existing), "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		// Drop any stale entry for this address (hashed or plain), it will be
		// replaced with the current host key below.
		if strings.Contains(trimmed, addr) {
			continue
		}
		kept = append(kept, trimmed)
	}
	kept = append(kept, knownhosts.Line([]string{addr}, hostKey))

	if err := os.WriteFile(knownHostsPath, []byte(strings.Join(kept, "\n")+"\n"), 0600); err != nil {
		log.Printf("Warning: Could not write known_hosts: %v", err)
		return
	}
	log.Printf("Seeded known_hosts entry for mock SSH server at %s", addr)
}

var (
	// testAccProtoV6ProviderFactories are used to instantiate a provider during
	// acceptance testing. The factory function will be invoked for every Terraform
	// CLI command executed to create a provider server to which the CLI can
	// reattach.
	testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
		"powerflex": providerserver.NewProtocol6WithError(New()),
	}
)

func testAccPreCheck(t *testing.T) {
	if v := username; v == "" {
		t.Fatal("POWERFLEX_USERNAME must be set for acceptance tests")
	}

	if v := password; v == "" {
		t.Fatal("POWERFLEX_PASSWORD must be set for acceptance tests")
	}

	if v := endpoint; v == "" {
		t.Fatal("POWERFLEX_ENDPOINT must be set for acceptance tests")
	}
	// Make sure to unpatch before each new test is run
	if FunctionMocker != nil {
		FunctionMocker.UnPatch()
	}
	// Reset mock server state before each test
	resetMockServerState()
}

// if there is no os setting set, then use the default value
func setDefault(osInput string, defaultStr string) string {
	if osInput == "" {
		return defaultStr
	}
	return osInput
}

func loadEnvFile(path string) (map[string]string, error) {
	envMap := make(map[string]string)

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		if len(line) == 0 || line[0] == '#' {
			continue
		}
		parts := strings.SplitN(line, "=", 2)
		if len(parts) != 2 {
			continue
		}
		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])
		envMap[key] = value
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return envMap, nil
}

func TestAccProvider(t *testing.T) {
	var exampleDataForTest = `
	data "powerflex_device" "all" {
	}
	`
	var noEndpoint = fmt.Sprintf(`
	provider "powerflex" {
		username = "%s"
		password = "%s"
		endpoint = ""
		insecure = %s
		timeout = 120
	}
	`, username, password, insecure)

	var noUsername = fmt.Sprintf(`
	provider "powerflex" {
		username = ""
		password = "%s"
		endpoint = "%s"
		insecure = %s
		timeout = 120
	}
	`, password, endpoint, insecure)

	var noPassword = fmt.Sprintf(`
	provider "powerflex" {
		username = "%s"
		password = ""
		endpoint = "%s"
		insecure = %s
		timeout = 120
	}
	`, username, endpoint, insecure)

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			// Should error if no endpoint set
			{
				Config:      noEndpoint + exampleDataForTest,
				ExpectError: regexp.MustCompile(".*endpoint is required.*"),
			},
			// Should error if no username set
			{
				Config:      noUsername + exampleDataForTest,
				ExpectError: regexp.MustCompile(".*Missing powerflex API Username.*"),
			},
			// Should error if no password is set
			{
				Config:      noPassword + exampleDataForTest,
				ExpectError: regexp.MustCompile(".*Missing powerflex API Password.*"),
			},
			// Should set config successfully
			{
				Config: ProviderConfigForTesting + exampleDataForTest,
			},
		},
	})
}
