package client

import (
	"context"
	"net/http"
	"net/url"
	"reflect"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestDeleteContracts(t *testing.T) {
	ctx := context.Background()
	mode := param.DeleteModePermissive
	for _, tt := range []struct {
		name, path string
		q          url.Values
		run        func(*ZSClient) error
	}{
		{"DeleteAlert", "/zstack/v1/monitoring/alerts", url.Values{"uuids": {"target", "second"}}, func(c *ZSClient) error { return c.DeleteAlertWithTargets(ctx, []string{"target", "second"}, mode) }},
		{"DeleteBilling", "/zstack/v1/billings/billings", url.Values{"accountUuid": {"target"}, "startTime": {"1"}, "endTime": {"2"}}, func(c *ZSClient) error { return c.DeleteBillingWithTargets(ctx, "target", 1, 2, mode) }},
		{"DeleteDirectory", "/zstack/v1/delete/directory", url.Values{"uuid": {"target"}}, func(c *ZSClient) error { return c.DeleteDirectoryWithTargets(ctx, "target", mode) }},
		{"DeleteLogConfiguration", "/zstack/v1/log/configurations/log4j2", url.Values{"configId": {"1"}}, func(c *ZSClient) error { return c.DeleteLogConfigurationWithTargets(ctx, 1, mode) }},
		{"RemoveAccountFromGroup", "/zstack/v1/account-groups/id/accounts", url.Values{"accountUuids": {"target", "second"}}, func(c *ZSClient) error {
			return c.RemoveAccountFromGroupWithTargets(ctx, "id", []string{"target", "second"}, mode)
		}},
		{"RemoveResourcesFromDirectory", "/zstack/v1/remove/resources/directory", url.Values{"resourceUuids": {"target", "second"}, "directoryUuid": {"target"}}, func(c *ZSClient) error {
			return c.RemoveResourcesFromDirectoryWithTargets(ctx, []string{"target", "second"}, "target", mode)
		}},
		{"DetachVmFromVmSchedulingRuleGroup", "/zstack/v1/vmSchedulingRuleGroup/id/vmInstance/", url.Values{"vmUuid": {"target"}}, func(c *ZSClient) error {
			return c.DetachVmFromVmSchedulingRuleGroupWithTargets(ctx, "id", "target", mode)
		}},
		{"RemoveServerGroupFromLoadBalancerListener", "/zstack/v1/load-balancers/listeners/id/servergroups", url.Values{"serverGroupUuid": {"target"}}, func(c *ZSClient) error {
			return c.RemoveServerGroupFromLoadBalancerListenerWithTargets(ctx, "id", "target", mode)
		}},
		{"DetachTagFromResources", "/zstack/v1/tags/id/resources", url.Values{"resourceUuids": {"target", "second"}}, func(c *ZSClient) error {
			return c.DetachTagFromResourcesWithTargets(ctx, "id", []string{"target", "second"}, mode)
		}},
		{"DeleteVmInstanceHaLevel", "/zstack/v1/vm-instances/id/ha-levels", url.Values{}, func(c *ZSClient) error { return c.DeleteVmInstanceHaLevel(ctx, "id", mode) }},
		{"DeleteMetricData", "/zstack/v1/zwatch/metrics", url.Values{"namespace": {"target"}, "metricName": {"x & y"}}, func(c *ZSClient) error { return c.DeleteMetricDataWithTargets(ctx, "target", "x & y", mode) }},
		{"DeleteNicQos", "/zstack/v1/vm-instances/id/nic-qos", url.Values{"direction": {"in"}}, func(c *ZSClient) error { return c.DeleteNicQosWithTargets(ctx, "id", "in", mode) }},
		{"RemoveDnsFromVpcRouter", "/zstack/v1/vpc/virtual-routers/id/dns", url.Values{"dns": {"10.1.2.3"}}, func(c *ZSClient) error { return c.RemoveDnsFromVpcRouterWithTargets(ctx, "id", "10.1.2.3", mode) }},
		{"DetachRoleFromAccountGroup", "/zstack/v1/account-groups/id/roles", url.Values{"roleUuids": {"target", "second"}}, func(c *ZSClient) error {
			return c.DetachRoleFromAccountGroupWithTargets(ctx, "id", []string{"target", "second"}, mode)
		}},
		{"RemoveCertificateFromLoadBalancerListener", "/zstack/v1/load-balancers/listeners/id/certificate", url.Values{"certificateUuid": {"target"}}, func(c *ZSClient) error {
			return c.RemoveCertificateFromLoadBalancerListenerWithTargets(ctx, "id", "target", mode)
		}},
		{"RemoveVmFromAffinityGroup", "/zstack/v1/affinity-groups/id/vm-instances", url.Values{"uuid": {"target"}}, func(c *ZSClient) error { return c.RemoveVmFromAffinityGroupWithTargets(ctx, "id", "target", mode) }},
		{"RemoveMonFromCephPrimaryStorage", "/zstack/v1/primary-storage/ceph/id/mons", url.Values{"monHostnames": {"target", "second"}}, func(c *ZSClient) error {
			return c.RemoveMonFromCephPrimaryStorageWithTargets(ctx, "id", []string{"target", "second"}, mode)
		}},
		{"DeleteVmSshKey", "/zstack/v1/vm-instances/id/ssh-keys", url.Values{}, func(c *ZSClient) error { return c.DeleteVmSshKey(ctx, "id", mode) }},
		{"DeleteVmUserDefinedXmlHookScript", "/zstack/v1/vm-instances/id/xml-hook-script", url.Values{}, func(c *ZSClient) error { return c.DeleteVmUserDefinedXmlHookScript(ctx, "id", mode) }},
		{"DeleteVmConsolePassword", "/zstack/v1/vm-instances/id/console-password", url.Values{}, func(c *ZSClient) error { return c.DeleteVmConsolePassword(ctx, "id", mode) }},
		{"RemoveVRouterNetworksFromOspfArea", "/zstack/v1/routerArea/networks", url.Values{"uuids": {"target", "second"}}, func(c *ZSClient) error {
			return c.RemoveVRouterNetworksFromOspfAreaWithTargets(ctx, []string{"target", "second"}, mode)
		}},
		{"DeleteVolumeQos", "/zstack/v1/volumes/id/qos", url.Values{}, func(c *ZSClient) error { return c.DeleteVolumeQos(ctx, "id", mode) }},
		{"DetachL3NetworksFromIPsecConnection", "/zstack/v1/ipsec/id/l3networks", url.Values{"l3NetworkUuids": {"target", "second"}}, func(c *ZSClient) error {
			return c.DetachL3NetworksFromIPsecConnectionWithTargets(ctx, "id", []string{"target", "second"}, mode)
		}},
		{"DeleteVmStaticIp", "/zstack/v1/vm-instances/id/static-ips", url.Values{"l3NetworkUuid": {"target"}, "staticIp": {"10.1.2.3"}}, func(c *ZSClient) error { return c.DeleteVmStaticIpWithTargets(ctx, "id", "target", "10.1.2.3", mode) }},
		{"DeleteLicense", "/zstack/v1/licenses/mn/id/actions", url.Values{"uuid": {"target"}}, func(c *ZSClient) error { return c.DeleteLicenseWithTargets(ctx, "id", "target", mode) }},
		{"DetachHostFromHostSchedulingRuleGroup", "/zstack/v1/hostSchedulingRuleGroup/id/host", url.Values{"hostUuid": {"target"}}, func(c *ZSClient) error {
			return c.DetachHostFromHostSchedulingRuleGroupWithTargets(ctx, "id", "target", mode)
		}},
		{"RemoveMonFromCephBackupStorage", "/zstack/v1/backup-storage/ceph/id/mons", url.Values{"monHostnames": {"target", "second"}}, func(c *ZSClient) error {
			return c.RemoveMonFromCephBackupStorageWithTargets(ctx, "id", []string{"target", "second"}, mode)
		}},
		{"RemoveAccessControlListFromLoadBalancer", "/zstack/v1/load-balancers/listeners/id/access-control-lists", url.Values{"aclUuids": {"target", "second"}}, func(c *ZSClient) error {
			return c.RemoveAccessControlListFromLoadBalancerWithTargets(ctx, "id", []string{"target", "second"}, mode)
		}},
		{"RemoveSchedulerJobsFromSchedulerJobGroup", "/zstack/v1/scheduler/jobgroups/id/job", url.Values{"schedulerJobUuids": {"target", "second"}}, func(c *ZSClient) error {
			return c.RemoveSchedulerJobsFromSchedulerJobGroupWithTargets(ctx, "id", []string{"target", "second"}, mode)
		}},
		{"RemoveRemoteCidrsFromIPsecConnection", "/zstack/v1/ipsec/id/remote-cidrs", url.Values{"peerCidrs": {"10.1.2.0/24", "second"}}, func(c *ZSClient) error {
			return c.RemoveRemoteCidrsFromIPsecConnectionWithTargets(ctx, "id", []string{"10.1.2.0/24", "second"}, mode)
		}},
		{"DeleteResourceStackVmPortMonitor", "/zstack/v1/cloudformation/stack/monitor/delvm", url.Values{"vmInstanceUuid": {"target"}, "port": {"1"}}, func(c *ZSClient) error { return c.DeleteResourceStackVmPortMonitorWithTargets(ctx, "target", 1, mode) }},
		{"DeleteVmUserDefinedXml", "/zstack/v1/vm-instances/id/xml", url.Values{}, func(c *ZSClient) error { return c.DeleteVmUserDefinedXml(ctx, "id", mode) }},
		{"DeleteZceXAlertPlatform", "/zstack/v1/zce-x-plugin/id/alert-platform", url.Values{}, func(c *ZSClient) error { return c.DeleteZceXAlertPlatform(ctx, "id", mode) }},
		{"DetachDataVolumeFromHost", "/zstack/v1/volumes/id/hosts", url.Values{"hostUuid": {"target"}}, func(c *ZSClient) error { return c.DetachDataVolumeFromHostWithTargets(ctx, "id", "target", mode) }},
		{"DetachNetworkServiceFromL3Network", "/zstack/v1/l3-networks/id/network-services", url.Values{"service": {"DNS"}}, func(c *ZSClient) error { return c.DetachNetworkServiceFromL3NetworkWithTargets(ctx, "id", "DNS", mode) }},
		{"DeleteVmBootMode", "/zstack/v1/vm-instances/id/bootmode", url.Values{}, func(c *ZSClient) error { return c.DeleteVmBootMode(ctx, "id", mode) }},
		{"DeleteIpAddress", "/zstack/v1/l3-networks/id/ip-address", url.Values{"usedIpUuids": {"target", "second"}}, func(c *ZSClient) error {
			return c.DeleteIpAddressWithTargets(ctx, "id", []string{"target", "second"}, mode)
		}},
		{"DeleteResourceAttributeValue", "/zstack/v1/resource-attributes/id/resources", url.Values{"resourceUuids": {"target", "second"}}, func(c *ZSClient) error {
			return c.DeleteResourceAttributeValueWithTargets(ctx, "id", []string{"target", "second"}, mode)
		}},
		{"DeleteVipQos", "/zstack/v1/vips/id/vip-qos", url.Values{}, func(c *ZSClient) error { return c.DeleteVipQos(ctx, "id", mode) }},
	} {
		t.Run(tt.name, func(t *testing.T) {
			tt.q.Set("deleteMode", string(mode))
			c, count := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "DELETE" || r.URL.Path != tt.path || !reflect.DeepEqual(r.URL.Query(), tt.q) {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				w.WriteHeader(204)
			})
			if err := tt.run(c); err != nil || count.Load() != 1 {
				t.Fatalf("delete: %v, requests: %d", err, count.Load())
			}
		})
	}
}
func TestUnsafeDeletionNeverSent(t *testing.T) {
	ctx := context.Background()
	c, count := mockReply(t, 204, "")
	for _, f := range []func(context.Context, string, param.DeleteMode) error{
		c.DeleteBilling,
		c.DeleteLogConfiguration,
		c.RemoveAccountFromGroup,
		c.RemoveResourcesFromDirectory,
		c.DetachVmFromVmSchedulingRuleGroup,
		c.RemoveServerGroupFromLoadBalancerListener,
		c.DetachTagFromResources,
		c.DeleteMetricData,
		c.DeleteNicQos,
		c.RemoveDnsFromVpcRouter,
		c.DetachRoleFromAccountGroup,
		c.RemoveCertificateFromLoadBalancerListener,
		c.RemoveRendezvousPointFromMulticastRouter,
		c.RemoveVmFromAffinityGroup,
		c.RemoveMonFromCephPrimaryStorage,
		c.DetachL3NetworksFromIPsecConnection,
		c.DeleteVmStaticIp,
		c.DeleteLicense,
		c.DetachHostFromHostSchedulingRuleGroup,
		c.RemoveMonFromCephBackupStorage,
		c.RemoveAccessControlListFromLoadBalancer,
		c.RemoveSchedulerJobsFromSchedulerJobGroup,
		c.RemoveRemoteCidrsFromIPsecConnection,
		c.CleanupBillingUsage,
		c.DeleteResourceStackVmPortMonitor,
		c.DetachDataVolumeFromHost,
		c.DetachNetworkServiceFromL3Network,
		c.DeleteIpAddress,
		c.RemoveVRouterNetworksFromFlowMeter,
		c.DeleteResourceAttributeValue,
	} {
		if f(ctx, "id", "") == nil {
			t.Error("missing target accepted")
		}
	}
	for _, e := range []error{
		c.DeleteNicQosWithTargets(ctx, "id", "both", ""),
		c.DeleteIpAddressWithTargets(ctx, "id", nil, ""),
		c.DeleteIpAddressWithTargets(ctx, "id", []string{"ok", ""}, ""),
		c.DetachTagFromResourcesWithTargets(ctx, "", []string{"ok"}, ""),
		c.DeleteVmStaticIpWithTargets(ctx, "vm", "", "10.1.1.1", ""),
		c.DeleteVmBootMode(ctx, "../x", ""),
		c.DetachSecurityGroupFromL3Network(ctx, "id", "x/..", ""),
		c.DeleteHost(ctx, "", ""),
	} {
		if e == nil {
			t.Error("invalid arguments accepted")
		}
	}
	if count.Load() != 0 {
		t.Fatalf("sent %d unsafe requests", count.Load())
	}
}
