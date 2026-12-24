package client

import (
	"context"
	"fmt"
	"net"
	"net/url"
	"strconv"
	"strings"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func missingTarget(method string) error {
	return fmt.Errorf("explicit deletion scope required for %s", method)
}

func validPathParts(parts ...string) error {
	for _, part := range parts {
		if part == "" || part == "." || part == ".." || strings.ContainsAny(part, "/\\?#%{} \r\n\t") {
			return fmt.Errorf("invalid path segment")
		}
	}
	return nil
}

// deleteTargets requires at least one explicit selector for collection DELETEs.
func (cli *ZSClient) deleteTargets(ctx context.Context, resource, id, spec string, q url.Values, mode param.DeleteMode) error {
	if id == "" && (spec != "" || len(q) == 0) {
		return missingTarget(resource)
	}
	if id != "" {
		if err := checkIDs(id); err != nil {
			return err
		}
	}
	for k, vs := range q {
		if len(vs) == 0 {
			return missingTarget(k)
		}
		for _, v := range vs {
			if strings.TrimSpace(v) == "" {
				return missingTarget(k)
			}
			if strings.HasSuffix(strings.ToLower(k), "uuid") || strings.HasSuffix(strings.ToLower(k), "uuids") {
				if err := checkIDs(v); err != nil {
					return err
				}
			}
		}
	}
	q.Set("deleteMode", string(mode))
	_, _, _, err := cli.httpDelete(ctx, cli.getDeleteURL(resource, id, spec, q.Encode()), false)
	return err
}

// DeleteAlertWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DeleteAlertWithTargets(ctx context.Context, uuids []string, mode param.DeleteMode) error {
	return cli.deleteTargets(ctx, "v1/monitoring/alerts", "", "", url.Values{"uuids": uuids}, mode)
}

// DeleteBillingWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DeleteBillingWithTargets(ctx context.Context, accountUuid string, startTime int64, endTime int64, mode param.DeleteMode) error {
	if startTime <= 0 || endTime <= 0 || endTime <= startTime {
		return missingTarget("DeleteBillingWithTargets")
	}
	return cli.deleteTargets(ctx, "v1/billings/billings", "", "", url.Values{"accountUuid": {accountUuid}, "startTime": {strconv.FormatInt(int64(startTime), 10)}, "endTime": {strconv.FormatInt(int64(endTime), 10)}}, mode)
}

// DeleteDirectoryWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DeleteDirectoryWithTargets(ctx context.Context, uuid string, mode param.DeleteMode) error {
	return cli.deleteTargets(ctx, "v1/delete/directory", "", "", url.Values{"uuid": {uuid}}, mode)
}

// DeleteLogConfigurationWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DeleteLogConfigurationWithTargets(ctx context.Context, configId int64, mode param.DeleteMode) error {
	if configId <= 0 {
		return missingTarget("DeleteLogConfigurationWithTargets")
	}
	return cli.deleteTargets(ctx, "v1/log/configurations/log4j2", "", "", url.Values{"configId": {strconv.FormatInt(int64(configId), 10)}}, mode)
}

// RemoveAccountFromGroupWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveAccountFromGroupWithTargets(ctx context.Context, groupUuid string, accountUuids []string, mode param.DeleteMode) error {
	if err := checkIDs(groupUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/account-groups", groupUuid, "accounts", url.Values{"accountUuids": accountUuids}, mode)
}

// RemoveResourcesFromDirectoryWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveResourcesFromDirectoryWithTargets(ctx context.Context, resourceUuids []string, directoryUuid string, mode param.DeleteMode) error {
	return cli.deleteTargets(ctx, "v1/remove/resources/directory", "", "", url.Values{"resourceUuids": resourceUuids, "directoryUuid": {directoryUuid}}, mode)
}

// DetachVmFromVmSchedulingRuleGroupWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DetachVmFromVmSchedulingRuleGroupWithTargets(ctx context.Context, vmGroupUuid string, vmUuid string, mode param.DeleteMode) error {
	if err := checkIDs(vmGroupUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/vmSchedulingRuleGroup", vmGroupUuid, "vmInstance/", url.Values{"vmUuid": {vmUuid}}, mode)
}

// RemoveServerGroupFromLoadBalancerListenerWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveServerGroupFromLoadBalancerListenerWithTargets(ctx context.Context, listenerUuid string, serverGroupUuid string, mode param.DeleteMode) error {
	if err := checkIDs(listenerUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/load-balancers/listeners", listenerUuid, "servergroups", url.Values{"serverGroupUuid": {serverGroupUuid}}, mode)
}

// DetachTagFromResourcesWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DetachTagFromResourcesWithTargets(ctx context.Context, tagUuid string, resourceUuids []string, mode param.DeleteMode) error {
	if err := checkIDs(tagUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/tags", tagUuid, "resources", url.Values{"resourceUuids": resourceUuids}, mode)
}

// DeleteMetricDataWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DeleteMetricDataWithTargets(ctx context.Context, namespace string, metricName string, mode param.DeleteMode) error {
	return cli.deleteTargets(ctx, "v1/zwatch/metrics", "", "", url.Values{"namespace": {namespace}, "metricName": {metricName}}, mode)
}

// DeleteNicQosWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DeleteNicQosWithTargets(ctx context.Context, uuid string, direction string, mode param.DeleteMode) error {
	if direction != "in" && direction != "out" {
		return missingTarget("DeleteNicQosWithTargets")
	}
	if err := checkIDs(uuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/vm-instances", uuid, "nic-qos", url.Values{"direction": {direction}}, mode)
}

// RemoveDnsFromVpcRouterWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveDnsFromVpcRouterWithTargets(ctx context.Context, uuid string, dns string, mode param.DeleteMode) error {
	if net.ParseIP(dns) == nil {
		return missingTarget("RemoveDnsFromVpcRouterWithTargets")
	}
	if err := checkIDs(uuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/vpc/virtual-routers", uuid, "dns", url.Values{"dns": {dns}}, mode)
}

// DetachRoleFromAccountGroupWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DetachRoleFromAccountGroupWithTargets(ctx context.Context, groupUuid string, roleUuids []string, mode param.DeleteMode) error {
	if err := checkIDs(groupUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/account-groups", groupUuid, "roles", url.Values{"roleUuids": roleUuids}, mode)
}

// RemoveCertificateFromLoadBalancerListenerWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveCertificateFromLoadBalancerListenerWithTargets(ctx context.Context, listenerUuid string, certificateUuid string, mode param.DeleteMode) error {
	if err := checkIDs(listenerUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/load-balancers/listeners", listenerUuid, "certificate", url.Values{"certificateUuid": {certificateUuid}}, mode)
}

// RemoveVmFromAffinityGroupWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveVmFromAffinityGroupWithTargets(ctx context.Context, affinityGroupUuid string, uuid string, mode param.DeleteMode) error {
	if err := checkIDs(affinityGroupUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/affinity-groups", affinityGroupUuid, "vm-instances", url.Values{"uuid": {uuid}}, mode)
}

// RemoveMonFromCephPrimaryStorageWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveMonFromCephPrimaryStorageWithTargets(ctx context.Context, uuid string, monHostnames []string, mode param.DeleteMode) error {
	if err := checkIDs(uuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/primary-storage/ceph", uuid, "mons", url.Values{"monHostnames": monHostnames}, mode)
}

// RemoveVRouterNetworksFromOspfAreaWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveVRouterNetworksFromOspfAreaWithTargets(ctx context.Context, uuids []string, mode param.DeleteMode) error {
	return cli.deleteTargets(ctx, "v1/routerArea/networks", "", "", url.Values{"uuids": uuids}, mode)
}

// DetachL3NetworksFromIPsecConnectionWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DetachL3NetworksFromIPsecConnectionWithTargets(ctx context.Context, uuid string, l3NetworkUuids []string, mode param.DeleteMode) error {
	if err := checkIDs(uuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/ipsec", uuid, "l3networks", url.Values{"l3NetworkUuids": l3NetworkUuids}, mode)
}

// DeleteVmStaticIpWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DeleteVmStaticIpWithTargets(ctx context.Context, vmInstanceUuid string, l3NetworkUuid string, staticIp string, mode param.DeleteMode) error {
	if net.ParseIP(staticIp) == nil {
		return missingTarget("DeleteVmStaticIpWithTargets")
	}
	if err := checkIDs(vmInstanceUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/vm-instances", vmInstanceUuid, "static-ips", url.Values{"l3NetworkUuid": {l3NetworkUuid}, "staticIp": {staticIp}}, mode)
}

// DeleteLicenseWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DeleteLicenseWithTargets(ctx context.Context, managementNodeUuid string, uuid string, mode param.DeleteMode) error {
	if err := checkIDs(managementNodeUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/licenses/mn", managementNodeUuid, "actions", url.Values{"uuid": {uuid}}, mode)
}

// DetachHostFromHostSchedulingRuleGroupWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DetachHostFromHostSchedulingRuleGroupWithTargets(ctx context.Context, hostGroupUuid string, hostUuid string, mode param.DeleteMode) error {
	if err := checkIDs(hostGroupUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/hostSchedulingRuleGroup", hostGroupUuid, "host", url.Values{"hostUuid": {hostUuid}}, mode)
}

// RemoveMonFromCephBackupStorageWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveMonFromCephBackupStorageWithTargets(ctx context.Context, uuid string, monHostnames []string, mode param.DeleteMode) error {
	if err := checkIDs(uuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/backup-storage/ceph", uuid, "mons", url.Values{"monHostnames": monHostnames}, mode)
}

// RemoveAccessControlListFromLoadBalancerWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveAccessControlListFromLoadBalancerWithTargets(ctx context.Context, listenerUuid string, aclUuids []string, mode param.DeleteMode) error {
	if err := checkIDs(listenerUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/load-balancers/listeners", listenerUuid, "access-control-lists", url.Values{"aclUuids": aclUuids}, mode)
}

// RemoveSchedulerJobsFromSchedulerJobGroupWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveSchedulerJobsFromSchedulerJobGroupWithTargets(ctx context.Context, schedulerJobGroupUuid string, schedulerJobUuids []string, mode param.DeleteMode) error {
	if err := checkIDs(schedulerJobGroupUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/scheduler/jobgroups", schedulerJobGroupUuid, "job", url.Values{"schedulerJobUuids": schedulerJobUuids}, mode)
}

// RemoveRemoteCidrsFromIPsecConnectionWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) RemoveRemoteCidrsFromIPsecConnectionWithTargets(ctx context.Context, uuid string, peerCidrs []string, mode param.DeleteMode) error {
	if err := checkIDs(uuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/ipsec", uuid, "remote-cidrs", url.Values{"peerCidrs": peerCidrs}, mode)
}

// DeleteResourceStackVmPortMonitorWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DeleteResourceStackVmPortMonitorWithTargets(ctx context.Context, vmInstanceUuid string, port int, mode param.DeleteMode) error {
	if port <= 0 || port > 65535 {
		return missingTarget("DeleteResourceStackVmPortMonitorWithTargets")
	}
	return cli.deleteTargets(ctx, "v1/cloudformation/stack/monitor/delvm", "", "", url.Values{"vmInstanceUuid": {vmInstanceUuid}, "port": {strconv.FormatInt(int64(port), 10)}}, mode)
}

// DetachDataVolumeFromHostWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DetachDataVolumeFromHostWithTargets(ctx context.Context, volumeUuid string, hostUuid string, mode param.DeleteMode) error {
	if err := checkIDs(volumeUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/volumes", volumeUuid, "hosts", url.Values{"hostUuid": {hostUuid}}, mode)
}

// DetachNetworkServiceFromL3NetworkWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DetachNetworkServiceFromL3NetworkWithTargets(ctx context.Context, l3NetworkUuid string, service string, mode param.DeleteMode) error {
	if err := checkIDs(l3NetworkUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/l3-networks", l3NetworkUuid, "network-services", url.Values{"service": {service}}, mode)
}

// DeleteIpAddressWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DeleteIpAddressWithTargets(ctx context.Context, l3NetworkUuid string, usedIpUuids []string, mode param.DeleteMode) error {
	if err := checkIDs(l3NetworkUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/l3-networks", l3NetworkUuid, "ip-address", url.Values{"usedIpUuids": usedIpUuids}, mode)
}

// DeleteResourceAttributeValueWithTargets scopes deletion to explicit targets.
func (cli *ZSClient) DeleteResourceAttributeValueWithTargets(ctx context.Context, keyUuid string, resourceUuids []string, mode param.DeleteMode) error {
	if err := checkIDs(keyUuid); err != nil {
		return err
	}
	return cli.deleteTargets(ctx, "v1/resource-attributes", keyUuid, "resources", url.Values{"resourceUuids": resourceUuids}, mode)
}
func deleteModeQuery(mode param.DeleteMode) string {
	return "deleteMode=" + url.QueryEscape(string(mode))
}
