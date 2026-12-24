package client

import (
	"context"
	"fmt"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/view"
)

// RefreshFiberChannelStorageList returns every result of one request.
func (cli *ZSClient) RefreshFiberChannelStorageList(ctx context.Context, params param.RefreshFiberChannelStorageParam) ([]view.FiberChannelStorageInventoryView, error) {

	var resp []view.FiberChannelStorageInventoryView
	if err := cli.PostWithRespKey(ctx, "v1/storage-devices/fiber-channel/controllers", "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetLogConfigurationList reads /log/configurations.
func (cli *ZSClient) GetLogConfigurationList(ctx context.Context) ([]view.JsonLabelInventoryView, error) {
	return readList[view.JsonLabelInventoryView](ctx, cli, "v1/log/configurations", "", "inventories", nil)
}

// RefreshNvmeTargetList returns every result of one request.
func (cli *ZSClient) RefreshNvmeTargetList(ctx context.Context, params param.RefreshNvmeTargetParam) ([]view.NvmeTargetInventoryView, error) {

	var resp []view.NvmeTargetInventoryView
	if err := cli.PostWithRespKey(ctx, "v1/storage-devices/nvme/controllers", "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetCandidateL3NetworksForChangeVmNicNetworkList reads /vm-instances/nics/{id}/l3-networks-candidates.
func (cli *ZSClient) GetCandidateL3NetworksForChangeVmNicNetworkList(ctx context.Context, uuid string) ([]view.L3NetworkInventoryView, error) {
	return readList[view.L3NetworkInventoryView](ctx, cli, "v1/vm-instances/nics/{id}/l3-networks-candidates", uuid, "inventories", nil)
}

// SetServiceTypeOnHostNetworkBondingList returns every result of one request.
func (cli *ZSClient) SetServiceTypeOnHostNetworkBondingList(ctx context.Context, params param.SetServiceTypeOnHostNetworkBondingParam) ([]view.HostNetworkBondingServiceRefInventoryView, error) {

	var resp []view.HostNetworkBondingServiceRefInventoryView
	if err := cli.PostWithRespKey(ctx, "v1/hosts/bondings/service-types", "inventory", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetCandidatePrimaryStoragesForCreatingVmWithParams reads /vm-instances/candidate-storages.
func (cli *ZSClient) GetCandidatePrimaryStoragesForCreatingVmWithParams(ctx context.Context, query param.GetCandidatePrimaryStoragesForCreatingVmParamDetail) (*view.GetCandidatePrimaryStoragesForCreatingVmView, error) {
	return readAction[view.GetCandidatePrimaryStoragesForCreatingVmView](ctx, cli, "v1/vm-instances/candidate-storages", "", "", query)
}

// GetInterdependentL3NetworksBackupStoragesWithParams reads /backupStorage-l3networks/dependencies.
func (cli *ZSClient) GetInterdependentL3NetworksBackupStoragesWithParams(ctx context.Context, query param.GetInterdependentL3NetworksBackupStoragesParamDetail) (*view.GetInterdependentL3NetworksBackupStoragesView, error) {
	return readAction[view.GetInterdependentL3NetworksBackupStoragesView](ctx, cli, "v1/backupStorage-l3networks/dependencies", "", "", query)
}

// GetCandidateIsoForAttachingVmList reads /vm-instances/{id}/iso-candidates.
func (cli *ZSClient) GetCandidateIsoForAttachingVmList(ctx context.Context, uuid string) ([]view.ImageInventoryView, error) {
	return readList[view.ImageInventoryView](ctx, cli, "v1/vm-instances/{id}/iso-candidates", uuid, "inventories", nil)
}

// AddVRouterNetworksToOspfAreaList returns every result of one request.
func (cli *ZSClient) AddVRouterNetworksToOspfAreaList(ctx context.Context, routerAreaUuid, vRouterUuid string, params param.AddVRouterNetworksToOspfAreaParam) ([]view.NetworkRouterAreaRefInventoryView, error) {
	if err := checkIDs(routerAreaUuid, vRouterUuid); err != nil {
		return nil, err
	}

	var resp []view.NetworkRouterAreaRefInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/routerArea/%s/router/%s/addnetworks", routerAreaUuid, vRouterUuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetPrometheusMetricLabelValueWithParams reads /zwatch/metrics/prometheus/label-values.
func (cli *ZSClient) GetPrometheusMetricLabelValueWithParams(ctx context.Context, query param.GetPrometheusMetricLabelValueParamDetail) (*view.GetPrometheusMetricLabelValueView, error) {
	return readAction[view.GetPrometheusMetricLabelValueView](ctx, cli, "v1/zwatch/metrics/prometheus/label-values", "", "", query)
}

// GetMdevDeviceCandidatesList reads /mdev-devices/candidates.
func (cli *ZSClient) GetMdevDeviceCandidatesList(ctx context.Context) ([]view.MdevDeviceInventoryView, error) {
	return readList[view.MdevDeviceInventoryView](ctx, cli, "v1/mdev-devices/candidates", "", "inventories", nil)
}

// GetPrimaryStorageCandidatesForVmMigrationList reads /vm-instances/{id}/storage-migration-candidates.
func (cli *ZSClient) GetPrimaryStorageCandidatesForVmMigrationList(ctx context.Context, uuid string) ([]view.PrimaryStorageInventoryView, error) {
	return cli.GetPrimaryStorageCandidatesForVmMigrationListWithParams(ctx, uuid, param.GetPrimaryStorageCandidatesForVmMigrationParamDetail{})
}

// GetPrimaryStorageCandidatesForVmMigrationListWithParams preserves explicit false filters.
// Leave WithDataVolumes nil for the server default, or set it to false for root-only migration.
func (cli *ZSClient) GetPrimaryStorageCandidatesForVmMigrationListWithParams(ctx context.Context, uuid string, query param.GetPrimaryStorageCandidatesForVmMigrationParamDetail) ([]view.PrimaryStorageInventoryView, error) {
	return readList[view.PrimaryStorageInventoryView](ctx, cli, "v1/vm-instances/{id}/storage-migration-candidates", uuid, "inventories", query)
}

// GetDatabaseBackupFromImageStoreWithParams reads /database-backups/image-store.
func (cli *ZSClient) GetDatabaseBackupFromImageStoreWithParams(ctx context.Context, query param.GetDatabaseBackupFromImageStoreParamDetail) (*view.GetDatabaseBackupFromImageStoreView, error) {
	return readAction[view.GetDatabaseBackupFromImageStoreView](ctx, cli, "v1/database-backups/image-store", "", "", query)
}

// GetEipAttachableVmNicsList reads /eips/{id}/vm-instances/candidate-nics.
func (cli *ZSClient) GetEipAttachableVmNicsList(ctx context.Context, uuid string) ([]view.VmNicInventoryView, error) {
	return readList[view.VmNicInventoryView](ctx, cli, "v1/eips/{id}/vm-instances/candidate-nics", uuid, "inventories", nil)
}

// GetResourceSharingWithParams reads /iam1/resource-ensemble/view-sharing.
func (cli *ZSClient) GetResourceSharingWithParams(ctx context.Context, query param.GetResourceSharingParamDetail) (*view.GetResourceSharingView, error) {
	return readAction[view.GetResourceSharingView](ctx, cli, "v1/iam1/resource-ensemble/view-sharing", "", "", query)
}

// RefreshCaptchaWithParams reads /captcha/refresh.
func (cli *ZSClient) RefreshCaptchaWithParams(ctx context.Context, query param.RefreshCaptchaParamDetail) (*view.RefreshCaptchaView, error) {
	return readAction[view.RefreshCaptchaView](ctx, cli, "v1/captcha/refresh", "", "", query)
}

// GetVmAttachableDataVolumeList reads /vm-instances/{id}/data-volume-candidates.
func (cli *ZSClient) GetVmAttachableDataVolumeList(ctx context.Context, uuid string) ([]view.VolumeInventoryView, error) {
	return readList[view.VolumeInventoryView](ctx, cli, "v1/vm-instances/{id}/data-volume-candidates", uuid, "inventories", nil)
}

// GetCandidateLdapEntryForBindingList reads /ldap/entries/candidates.
func (cli *ZSClient) GetCandidateLdapEntryForBindingList(ctx context.Context, query param.GetCandidateLdapEntryForBindingParamDetail) ([]view.LdapEntryInventoryView, error) {
	return readList[view.LdapEntryInventoryView](ctx, cli, "v1/ldap/entries/candidates", "", "inventories", query)
}

// GetVirtualizerInfoList reads /vm-instances/virtualizer-info.
func (cli *ZSClient) GetVirtualizerInfoList(ctx context.Context, query param.GetVirtualizerInfoParamDetail) ([]view.VirtualizerInfoInventoryView, error) {
	return readList[view.VirtualizerInfoInventoryView](ctx, cli, "v1/vm-instances/virtualizer-info", "", "inventories", query)
}

// GetSchedulerExecutionReportWithParams reads /scheduler/report.
func (cli *ZSClient) GetSchedulerExecutionReportWithParams(ctx context.Context, query param.GetSchedulerExecutionReportParamDetail) (*view.GetSchedulerExecutionReportView, error) {
	return readAction[view.GetSchedulerExecutionReportView](ctx, cli, "v1/scheduler/report", "", "", query)
}

// GetImageCandidatesForVmToChangeList reads /vm-instances/{id}/image-candidates.
func (cli *ZSClient) GetImageCandidatesForVmToChangeList(ctx context.Context, uuid string) ([]view.ImageInventoryView, error) {
	return readList[view.ImageInventoryView](ctx, cli, "v1/vm-instances/{id}/image-candidates", uuid, "inventories", nil)
}

// GetResourceStackVmStatusWithParams reads /cloudformation/stack/monitor/vmstatus.
func (cli *ZSClient) GetResourceStackVmStatusWithParams(ctx context.Context, query param.GetResourceStackVmStatusParamDetail) (*view.GetResourceStackVmStatusView, error) {
	return readAction[view.GetResourceStackVmStatusView](ctx, cli, "v1/cloudformation/stack/monitor/vmstatus", "", "", query)
}

// GetExternalServicesList reads /external/services.
func (cli *ZSClient) GetExternalServicesList(ctx context.Context) ([]view.ExternalServiceInventoryView, error) {
	return readList[view.ExternalServiceInventoryView](ctx, cli, "v1/external/services", "", "inventories", nil)
}

// GetCandidateNetworkInterfacesWithParams reads /cluster/hosts-network-interfaces.
func (cli *ZSClient) GetCandidateNetworkInterfacesWithParams(ctx context.Context, query param.GetCandidateNetworkInterfacesParamDetail) (*view.GetCandidateNetworkInterfacesView, error) {
	return readAction[view.GetCandidateNetworkInterfacesView](ctx, cli, "v1/cluster/hosts-network-interfaces", "", "", query)
}

// GetAvailableTriggersList reads /scheduler/triggers/available.
func (cli *ZSClient) GetAvailableTriggersList(ctx context.Context) ([]view.SchedulerTriggerInventoryView, error) {
	return readList[view.SchedulerTriggerInventoryView](ctx, cli, "v1/scheduler/triggers/available", "", "inventories", nil)
}

// GetAttachablePublicL3ForVRouterList reads /vm-instances/appliances/virtual-routers/{id}/attachable-public-l3s.
func (cli *ZSClient) GetAttachablePublicL3ForVRouterList(ctx context.Context, uuid string) ([]view.L3NetworkInventoryView, error) {
	return readList[view.L3NetworkInventoryView](ctx, cli, "v1/vm-instances/appliances/virtual-routers/{id}/attachable-public-l3s", uuid, "inventories", nil)
}

// GetRouteTableVpcVRouterCandidateList reads /vpc/virtual-routers/get-vpc-candidate.
func (cli *ZSClient) GetRouteTableVpcVRouterCandidateList(ctx context.Context) ([]view.VpcRouterVmInventoryView, error) {
	return readList[view.VpcRouterVmInventoryView](ctx, cli, "v1/vpc/virtual-routers/get-vpc-candidate", "", "inventories", nil)
}

// GetCandidateHostKernelInterfacesWithParams reads /hosts/kernel-interfaces.
func (cli *ZSClient) GetCandidateHostKernelInterfacesWithParams(ctx context.Context, query param.GetCandidateHostKernelInterfacesParamDetail) (*view.GetCandidateHostKernelInterfacesView, error) {
	return readAction[view.GetCandidateHostKernelInterfacesView](ctx, cli, "v1/hosts/kernel-interfaces", "", "", query)
}

// CreateVolumesSnapshotList returns every result of one request.
func (cli *ZSClient) CreateVolumesSnapshotList(ctx context.Context, params param.CreateVolumesSnapshotParam) ([]view.VolumeSnapshotInventoryView, error) {

	var resp []view.VolumeSnapshotInventoryView
	if err := cli.PostWithRespKey(ctx, "v1/volumes/volume-snapshots", "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// PrometheusQueryLabelValuesWithParams reads /prometheus/labels.
func (cli *ZSClient) PrometheusQueryLabelValuesWithParams(ctx context.Context, query param.PrometheusQueryLabelValuesParamDetail) (*view.PrometheusQueryLabelValuesView, error) {
	return readAction[view.PrometheusQueryLabelValuesView](ctx, cli, "v1/prometheus/labels", "", "", query)
}

// AddBackupStoragesToReplicationGroupList returns every result of one request.
func (cli *ZSClient) AddBackupStoragesToReplicationGroupList(ctx context.Context, replicationGroupUuid string, params param.AddBackupStoragesToReplicationGroupParam) ([]view.ImageReplicationGroupBackupStorageRefInventoryView, error) {
	if err := checkIDs(replicationGroupUuid); err != nil {
		return nil, err
	}

	var resp []view.ImageReplicationGroupBackupStorageRefInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/image-replication-groups/%s", replicationGroupUuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// AddSchedulerJobsToSchedulerJobGroupList returns every result of one request.
func (cli *ZSClient) AddSchedulerJobsToSchedulerJobGroupList(ctx context.Context, schedulerJobGroupUuid string, params param.AddSchedulerJobsToSchedulerJobGroupParam) ([]view.SchedulerJobGroupJobRefInventoryView, error) {
	if err := checkIDs(schedulerJobGroupUuid); err != nil {
		return nil, err
	}

	var resp []view.SchedulerJobGroupJobRefInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/scheduler/jobgroups/%s/job", schedulerJobGroupUuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetVpcAttachedEipList returns every result of one request.
func (cli *ZSClient) GetVpcAttachedEipList(ctx context.Context, uuid string, params param.GetVpcAttachedEipParam) ([]view.EipInventoryView, error) {
	if err := checkIDs(uuid); err != nil {
		return nil, err
	}

	var resp []view.EipInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/vpc/virtual-routers/%s/attached-eip", uuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetSSOClientList reads /get/sso/client.
func (cli *ZSClient) GetSSOClientList(ctx context.Context) ([]view.ThirdPartyAccountSourceInventoryView, error) {
	return readList[view.ThirdPartyAccountSourceInventoryView](ctx, cli, "v1/get/sso/client", "", "inventories", nil)
}

// GetDirectoryUsageWithParams reads /software-package/directory/usage.
func (cli *ZSClient) GetDirectoryUsageWithParams(ctx context.Context, query param.GetDirectoryUsageParamDetail) (*view.GetDirectoryUsageView, error) {
	return readAction[view.GetDirectoryUsageView](ctx, cli, "v1/software-package/directory/usage", "", "", query)
}

// GetPortForwardingAttachableVmNicsList reads /port-forwarding/{id}/vm-instances/candidate-nics.
func (cli *ZSClient) GetPortForwardingAttachableVmNicsList(ctx context.Context, uuid string) ([]view.VmNicInventoryView, error) {
	return readList[view.VmNicInventoryView](ctx, cli, "v1/port-forwarding/{id}/vm-instances/candidate-nics", uuid, "inventories", nil)
}

// GetPrimaryStorageCandidatesForVolumeMigrationList reads /primary-storage/volumes/{id}/migration-candidates.
func (cli *ZSClient) GetPrimaryStorageCandidatesForVolumeMigrationList(ctx context.Context, uuid string) ([]view.PrimaryStorageInventoryView, error) {
	return readList[view.PrimaryStorageInventoryView](ctx, cli, "v1/primary-storage/volumes/{id}/migration-candidates", uuid, "inventories", nil)
}

// GetResourceAccountWithParams reads /resources/accounts.
func (cli *ZSClient) GetResourceAccountWithParams(ctx context.Context, query param.GetResourceAccountParamDetail) (*view.GetResourceAccountView, error) {
	return readAction[view.GetResourceAccountView](ctx, cli, "v1/resources/accounts", "", "", query)
}

// GetResourceEnsembleMembersWithParams reads /iam1/resource-ensemble.
func (cli *ZSClient) GetResourceEnsembleMembersWithParams(ctx context.Context, query param.GetResourceEnsembleMembersParamDetail) (*view.ResourceEnsembleInventoryView, error) {
	return readAction[view.ResourceEnsembleInventoryView](ctx, cli, "v1/iam1/resource-ensemble", "", "inventory", query)
}

// GetCandidateAffinityGroupForCreatingVmList reads /vm-instances/candidate-affinityGroup.
func (cli *ZSClient) GetCandidateAffinityGroupForCreatingVmList(ctx context.Context, query param.GetCandidateAffinityGroupForCreatingVmParamDetail) ([]view.AffinityGroupInventoryView, error) {
	return readList[view.AffinityGroupInventoryView](ctx, cli, "v1/vm-instances/candidate-affinityGroup", "", "inventories", query)
}

// CheckNetworkReachableWithParams reads /zops/check/network.
func (cli *ZSClient) CheckNetworkReachableWithParams(ctx context.Context, query param.CheckNetworkReachableParamDetail) (*view.CheckNetworkReachableView, error) {
	return readAction[view.CheckNetworkReachableView](ctx, cli, "v1/zops/check/network", "", "", query)
}

// GetLoadBalancerListenerACLEntriesList reads /load-balancers/listeners/access-control-lists/entries.
func (cli *ZSClient) GetLoadBalancerListenerACLEntriesList(ctx context.Context) ([]view.StringView, error) {
	return readList[view.StringView](ctx, cli, "v1/load-balancers/listeners/access-control-lists/entries", "", "inventories", nil)
}

// GetMonitorItemList reads /monitoring/items.
func (cli *ZSClient) GetMonitorItemList(ctx context.Context, query param.GetMonitorItemParamDetail) ([]view.ItemInventoryView, error) {
	return readList[view.ItemInventoryView](ctx, cli, "v1/monitoring/items", "", "inventories", query)
}

// GetLocalStorageHostDiskCapacityList reads /primary-storage/local-storage/{id}/capacities.
func (cli *ZSClient) GetLocalStorageHostDiskCapacityList(ctx context.Context, uuid string) ([]view.HostDiskCapacityView, error) {
	return readList[view.HostDiskCapacityView](ctx, cli, "v1/primary-storage/local-storage/{id}/capacities", uuid, "inventories", nil)
}

// CreateVmBackupList returns every result of one request.
func (cli *ZSClient) CreateVmBackupList(ctx context.Context, rootVolumeUuid string, params param.CreateVmBackupParam) ([]view.VolumeBackupInventoryView, error) {
	if err := checkIDs(rootVolumeUuid); err != nil {
		return nil, err
	}

	var resp []view.VolumeBackupInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/volumes/%s/vm-backups", rootVolumeUuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetClusterDRSStatusWithParams reads /clusters/drs/status.
func (cli *ZSClient) GetClusterDRSStatusWithParams(ctx context.Context, query param.GetClusterDRSStatusParamDetail) (*view.GetClusterDRSStatusView, error) {
	return readAction[view.GetClusterDRSStatusView](ctx, cli, "v1/clusters/drs/status", "", "", query)
}

// RecoverVmBackupFromImageStoreBackupStorageList returns every result of one request.
func (cli *ZSClient) RecoverVmBackupFromImageStoreBackupStorageList(ctx context.Context, groupUuid string, params param.RecoverVmBackupFromImageStoreBackupStorageParam) ([]view.VolumeBackupInventoryView, error) {
	if err := checkIDs(groupUuid); err != nil {
		return nil, err
	}

	var resp []view.VolumeBackupInventoryView
	if err := cli.PutWithSpec(ctx, "v1/vm-backups", groupUuid, "actions", "inventories", map[string]interface{}{
		"recoverVmBackupFromImageStoreBackupStorage": params.Params,
	}, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetVpcAttachedOspfList returns every result of one request.
func (cli *ZSClient) GetVpcAttachedOspfList(ctx context.Context, uuid string, params param.GetVpcAttachedOspfParam) ([]view.NetworkRouterAreaRefInventoryView, error) {
	if err := checkIDs(uuid); err != nil {
		return nil, err
	}

	var resp []view.NetworkRouterAreaRefInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/vpc/virtual-routers/%s/attached-ospf", uuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetCandidateBackupStorageForCreatingImageList reads /images/candidate-backup-storage.
func (cli *ZSClient) GetCandidateBackupStorageForCreatingImageList(ctx context.Context) ([]view.BackupStorageInventoryView, error) {
	return readList[view.BackupStorageInventoryView](ctx, cli, "v1/images/candidate-backup-storage", "", "inventories", nil)
}

// CheckVipPortAvailabilityWithParams reads /vips/{id}/check-port-availability.
func (cli *ZSClient) CheckVipPortAvailabilityWithParams(ctx context.Context, uuid string, query param.CheckVipPortAvailabilityParamDetail) (*view.CheckVipPortAvailabilityView, error) {
	return readAction[view.CheckVipPortAvailabilityView](ctx, cli, "v1/vips/{id}/check-port-availability", uuid, "", query)
}

// GetCandidateClustersForAttachingL2NetworkList reads /l2-networks/{id}/cluster-candidates.
func (cli *ZSClient) GetCandidateClustersForAttachingL2NetworkList(ctx context.Context, uuid string) ([]view.ClusterInventoryView, error) {
	return readList[view.ClusterInventoryView](ctx, cli, "v1/l2-networks/{id}/cluster-candidates", uuid, "inventories", nil)
}

// CheckVolumeSnapshotGroupAvailabilityWithParams reads /volume-snapshots/groups/availabilities.
func (cli *ZSClient) CheckVolumeSnapshotGroupAvailabilityWithParams(ctx context.Context, query param.CheckVolumeSnapshotGroupAvailabilityParamDetail) (*view.CheckVolumeSnapshotGroupAvailabilityView, error) {
	return readAction[view.CheckVolumeSnapshotGroupAvailabilityView](ctx, cli, "v1/volume-snapshots/groups/availabilities", "", "", query)
}

// GetNodeRolesList reads /zsv/nodes/roles.
func (cli *ZSClient) GetNodeRolesList(ctx context.Context) ([]view.NodeRolesViewView, error) {
	return readList[view.NodeRolesViewView](ctx, cli, "v1/zsv/nodes/roles", "", "inventories", nil)
}

// GetCandidateImagesForCreatingVmList reads /images/primaryStorage/{id}/candidate-image.
func (cli *ZSClient) GetCandidateImagesForCreatingVmList(ctx context.Context, uuid string) ([]view.ImageInventoryView, error) {
	return readList[view.ImageInventoryView](ctx, cli, "v1/images/primaryStorage/{id}/candidate-image", uuid, "inventories", nil)
}

// GetMetricLabelValueWithParams reads /zwatch/metrics/label-values.
func (cli *ZSClient) GetMetricLabelValueWithParams(ctx context.Context, query param.GetMetricLabelValueParamDetail) (*view.GetMetricLabelValueView, error) {
	return readAction[view.GetMetricLabelValueView](ctx, cli, "v1/zwatch/metrics/label-values", "", "", query)
}

// GetCandidateZonesClustersHostsForCreatingVmWithParams reads /vm-instances/candidate-destinations.
func (cli *ZSClient) GetCandidateZonesClustersHostsForCreatingVmWithParams(ctx context.Context, query param.GetCandidateZonesClustersHostsForCreatingVmParamDetail) (*view.GetCandidateZonesClustersHostsForCreatingVmView, error) {
	return readAction[view.GetCandidateZonesClustersHostsForCreatingVmView](ctx, cli, "v1/vm-instances/candidate-destinations", "", "", query)
}

// GetTrashOnBackupStorageList reads /backup-storage/trash.
func (cli *ZSClient) GetTrashOnBackupStorageList(ctx context.Context, query param.GetTrashOnBackupStorageParamDetail) ([]view.InstallPathRecycleInventoryView, error) {
	return readList[view.InstallPathRecycleInventoryView](ctx, cli, "v1/backup-storage/trash", "", "inventories", query)
}

// PrometheusQueryVmMonitoringDataWithParams reads /prometheus/vm-instances.
func (cli *ZSClient) PrometheusQueryVmMonitoringDataWithParams(ctx context.Context, query param.PrometheusQueryVmMonitoringDataParamDetail) (*view.PrometheusQueryVmMonitoringDataView, error) {
	return readAction[view.PrometheusQueryVmMonitoringDataView](ctx, cli, "v1/prometheus/vm-instances", "", "", query)
}

// UpdateResourceConfigsList returns every result of one request.
func (cli *ZSClient) UpdateResourceConfigsList(ctx context.Context, resourceUuid string, params param.UpdateResourceConfigsParam) ([]view.ResourceConfigStructView, error) {
	if err := checkIDs(resourceUuid); err != nil {
		return nil, err
	}

	var resp []view.ResourceConfigStructView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/resource-configurations/%s/resource-configs/actions", resourceUuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetBlockPrimaryStorageMetadataList returns every result of one request.
func (cli *ZSClient) GetBlockPrimaryStorageMetadataList(ctx context.Context, params param.GetBlockPrimaryStorageMetadataParam) ([]view.BlockPrimaryStorageInventoryView, error) {

	var resp []view.BlockPrimaryStorageInventoryView
	if err := cli.PostWithRespKey(ctx, "v1/primary-storage/block/metadata", "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// RefreshLocalRaidList returns every result of one request.
func (cli *ZSClient) RefreshLocalRaidList(ctx context.Context, params param.RefreshLocalRaidParam) ([]view.RaidControllerInventoryView, error) {

	var resp []view.RaidControllerInventoryView
	if err := cli.PutWithRespKey(ctx, "v1/storage-devices/local-raid/actions", "", "inventories", map[string]interface{}{
		"refreshLocalRaid": params.Params,
	}, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// PrometheusQueryMetadataWithParams reads /prometheus/meta-data.
func (cli *ZSClient) PrometheusQueryMetadataWithParams(ctx context.Context, query param.PrometheusQueryMetadataParamDetail) (*view.PrometheusQueryMetadataView, error) {
	return readAction[view.PrometheusQueryMetadataView](ctx, cli, "v1/prometheus/meta-data", "", "", query)
}

// GetInterdependentL3NetworksImagesWithParams reads /images-l3networks/dependencies.
func (cli *ZSClient) GetInterdependentL3NetworksImagesWithParams(ctx context.Context, query param.GetInterdependentL3NetworksImagesParamDetail) (*view.GetInterdependentL3NetworkImageView, error) {
	return readAction[view.GetInterdependentL3NetworkImageView](ctx, cli, "v1/images-l3networks/dependencies", "", "", query)
}

// ChangeHostNetworkInterfaceLldpModeList returns every result of one request.
func (cli *ZSClient) ChangeHostNetworkInterfaceLldpModeList(ctx context.Context, params param.ChangeHostNetworkInterfaceLldpModeParam) ([]view.HostNetworkInterfaceLldpInventoryView, error) {

	var resp []view.HostNetworkInterfaceLldpInventoryView
	if err := cli.PutWithRespKey(ctx, "v1/hostNetworkInterface/lldp/actions", "", "inventories", map[string]interface{}{
		"changeHostNetworkInterfaceLldpMode": params.Params,
	}, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetCandidateVmNicsForLoadBalancerServerGroupList reads /load-balancers/servergroups/candidate-nics.
func (cli *ZSClient) GetCandidateVmNicsForLoadBalancerServerGroupList(ctx context.Context) ([]view.VmNicInventoryView, error) {
	return readList[view.VmNicInventoryView](ctx, cli, "v1/load-balancers/servergroups/candidate-nics", "", "inventories", nil)
}

// GetCandidateAffinityGroupForAttachingVmList reads /affinityGroup/attachingVm.
func (cli *ZSClient) GetCandidateAffinityGroupForAttachingVmList(ctx context.Context, query param.GetCandidateAffinityGroupForAttachingVmParamDetail) ([]view.AffinityGroupInventoryView, error) {
	return readList[view.AffinityGroupInventoryView](ctx, cli, "v1/affinityGroup/attachingVm", "", "inventories", query)
}

// GetPciDeviceSpecCandidatesList reads /pci-device-specs/candidates.
func (cli *ZSClient) GetPciDeviceSpecCandidatesList(ctx context.Context) ([]view.PciDeviceSpecInventoryView, error) {
	return readList[view.PciDeviceSpecInventoryView](ctx, cli, "v1/pci-device-specs/candidates", "", "inventories", nil)
}

// PrometheusQueryPassThroughWithParams reads /prometheus/all.
func (cli *ZSClient) PrometheusQueryPassThroughWithParams(ctx context.Context, query param.PrometheusQueryPassThroughParamDetail) (*view.PrometheusQueryPassThroughView, error) {
	return readAction[view.PrometheusQueryPassThroughView](ctx, cli, "v1/prometheus/all", "", "", query)
}

// GetVmDeviceAddressWithParams reads /vm-instances/devices.
func (cli *ZSClient) GetVmDeviceAddressWithParams(ctx context.Context, query param.GetVmDeviceAddressParamDetail) (*view.GetVmDeviceAddressView, error) {
	return readAction[view.GetVmDeviceAddressView](ctx, cli, "v1/vm-instances/devices", "", "", query)
}

// GetHostPhysicalMemoryFactsList reads /hosts/physical-memory-facts/{id}.
func (cli *ZSClient) GetHostPhysicalMemoryFactsList(ctx context.Context, uuid string) ([]view.HostPhysicalMemoryInventoryView, error) {
	return readList[view.HostPhysicalMemoryInventoryView](ctx, cli, "v1/hosts/physical-memory-facts/{id}", uuid, "inventories", nil)
}

// UpdateVirtualSwitchUplinkBondingsList returns every result of one request.
func (cli *ZSClient) UpdateVirtualSwitchUplinkBondingsList(ctx context.Context, uuid string, params param.UpdateVirtualSwitchUplinkBondingsParam) ([]view.HostNetworkBondingInventoryView, error) {
	if err := checkIDs(uuid); err != nil {
		return nil, err
	}

	var resp []view.HostNetworkBondingInventoryView
	if err := cli.PutWithSpec(ctx, "v1/l2-networks/virtual-switch", uuid, "uplink-bondings", "inventories", map[string]interface{}{
		"updateVirtualSwitchUplinkBondings": params.Params,
	}, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetVpcAttachedVipList returns every result of one request.
func (cli *ZSClient) GetVpcAttachedVipList(ctx context.Context, uuid string, params param.GetVpcAttachedVipParam) ([]view.VipInventoryView, error) {
	if err := checkIDs(uuid); err != nil {
		return nil, err
	}

	var resp []view.VipInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/vpc/virtual-routers/%s/attached-vip", uuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetFreeIpList reads /l3-networks/ip/free.
func (cli *ZSClient) GetFreeIpList(ctx context.Context) ([]view.FreeIpInventoryView, error) {
	return readList[view.FreeIpInventoryView](ctx, cli, "v1/l3-networks/ip/free", "", "inventories", nil)
}

// GetVipUsedPortsList reads /vips/{id}/usedports.
func (cli *ZSClient) GetVipUsedPortsList(ctx context.Context, uuid string, query param.GetVipUsedPortsParamDetail) ([]view.VipPortRangeInventoryView, error) {
	return readList[view.VipPortRangeInventoryView](ctx, cli, "v1/vips/{id}/usedports", uuid, "inventories", query)
}

// GetMdevDeviceSpecCandidatesList reads /mdev-device-specs/candidates.
func (cli *ZSClient) GetMdevDeviceSpecCandidatesList(ctx context.Context) ([]view.MdevDeviceSpecInventoryView, error) {
	return readList[view.MdevDeviceSpecInventoryView](ctx, cli, "v1/mdev-device-specs/candidates", "", "inventories", nil)
}

// GetPciDeviceCandidatesForNewCreateVmList reads /pci-device/candidate-pci-devices-for-new-create-vm.
func (cli *ZSClient) GetPciDeviceCandidatesForNewCreateVmList(ctx context.Context) ([]view.PciDeviceInventoryView, error) {
	return readList[view.PciDeviceInventoryView](ctx, cli, "v1/pci-device/candidate-pci-devices-for-new-create-vm", "", "inventories", nil)
}

// GetHostTaskWithParams reads /hosts/task-details.
func (cli *ZSClient) GetHostTaskWithParams(ctx context.Context, query param.GetHostTaskParamDetail) (*view.GetChainTaskView, error) {
	return readAction[view.GetChainTaskView](ctx, cli, "v1/hosts/task-details", "", "", query)
}

// GetCandidateVmNicForSecurityGroupList reads /security-groups/{id}/vm-instances/candidate-nics.
func (cli *ZSClient) GetCandidateVmNicForSecurityGroupList(ctx context.Context, uuid string) ([]view.VmNicInventoryView, error) {
	return readList[view.VmNicInventoryView](ctx, cli, "v1/security-groups/{id}/vm-instances/candidate-nics", uuid, "inventories", nil)
}

// GetCandidateL2NetworksForAttachingClusterList reads /cluster/{id}/l2-candidates.
func (cli *ZSClient) GetCandidateL2NetworksForAttachingClusterList(ctx context.Context, uuid string) ([]view.L2NetworkDataView, error) {
	return readList[view.L2NetworkDataView](ctx, cli, "v1/cluster/{id}/l2-candidates", uuid, "inventories", nil)
}

// GetResourceFromResourceStackWithParams reads /cloudformation/stack/resources.
func (cli *ZSClient) GetResourceFromResourceStackWithParams(ctx context.Context, query param.GetResourceFromResourceStackParamDetail) (*view.GetResourceFromResourceStackView, error) {
	return readAction[view.GetResourceFromResourceStackView](ctx, cli, "v1/cloudformation/stack/resources", "", "", query)
}

// GetAttachableVpcL3NetworkList returns every result of one request.
func (cli *ZSClient) GetAttachableVpcL3NetworkList(ctx context.Context, uuid string, params param.GetAttachableVpcL3NetworkParam) ([]view.L3NetworkInventoryView, error) {
	if err := checkIDs(uuid); err != nil {
		return nil, err
	}

	var resp []view.L3NetworkInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/vpc/virtual-routers/%s/attachable-vpc-l3s", uuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetVmMigrationCandidateHostsList reads /vm-instances/{id}/migration-target-hosts.
func (cli *ZSClient) GetVmMigrationCandidateHostsList(ctx context.Context, uuid string) ([]view.HostInventoryView, error) {
	return readList[view.HostInventoryView](ctx, cli, "v1/vm-instances/{id}/migration-target-hosts", uuid, "inventories", nil)
}

// GetCandidateL3NetworksForIpSecConnectionList reads /ipsec/candidatesL3Networks.
func (cli *ZSClient) GetCandidateL3NetworksForIpSecConnectionList(ctx context.Context) ([]view.L3NetworkInventoryView, error) {
	return readList[view.L3NetworkInventoryView](ctx, cli, "v1/ipsec/candidatesL3Networks", "", "inventories", nil)
}

// SyncVmBackupFromImageStoreBackupStorageList returns every result of one request.
func (cli *ZSClient) SyncVmBackupFromImageStoreBackupStorageList(ctx context.Context, groupUuid string, params param.SyncVmBackupFromImageStoreBackupStorageParam) ([]view.VolumeBackupInventoryView, error) {
	if err := checkIDs(groupUuid); err != nil {
		return nil, err
	}

	var resp []view.VolumeBackupInventoryView
	if err := cli.PutWithSpec(ctx, "v1/vm-backups", groupUuid, "actions", "inventories", map[string]interface{}{
		"syncVmBackupFromImageStoreBackupStorage": params.Params,
	}, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetCandidateInterfaceVlanIdsWithParams reads /host/network-interface-vlan-ids.
func (cli *ZSClient) GetCandidateInterfaceVlanIdsWithParams(ctx context.Context, query param.GetCandidateInterfaceVlanIdsParamDetail) (*view.GetCandidateInterfaceVlanIdsView, error) {
	return readAction[view.GetCandidateInterfaceVlanIdsView](ctx, cli, "v1/host/network-interface-vlan-ids", "", "", query)
}

// GetVpcAttachedIpsecList returns every result of one request.
func (cli *ZSClient) GetVpcAttachedIpsecList(ctx context.Context, uuid string, params param.GetVpcAttachedIpsecParam) ([]view.IPsecConnectionInventoryView, error) {
	if err := checkIDs(uuid); err != nil {
		return nil, err
	}

	var resp []view.IPsecConnectionInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/vpc/virtual-routers/%s/attached-ipsec", uuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetVmAttachableL3NetworkList reads /vm-instances/{id}/l3-networks-candidates.
func (cli *ZSClient) GetVmAttachableL3NetworkList(ctx context.Context, uuid string) ([]view.L3NetworkInventoryView, error) {
	return readList[view.L3NetworkInventoryView](ctx, cli, "v1/vm-instances/{id}/l3-networks-candidates", uuid, "inventories", nil)
}

// GetScsiLunCandidatesForAttachingVmList reads /vm-instances/{id}/candidate-storage-devices.
func (cli *ZSClient) GetScsiLunCandidatesForAttachingVmList(ctx context.Context, uuid string) ([]view.ScsiLunInventoryView, error) {
	return readList[view.ScsiLunInventoryView](ctx, cli, "v1/vm-instances/{id}/candidate-storage-devices", uuid, "inventories", nil)
}

// GetHostMultipathTopologyWithParams reads /storage-devices/multipath/topology.
func (cli *ZSClient) GetHostMultipathTopologyWithParams(ctx context.Context, query param.GetHostMultipathTopologyParamDetail) (*view.GetHostMultipathTopologyView, error) {
	return readAction[view.GetHostMultipathTopologyView](ctx, cli, "v1/storage-devices/multipath/topology", "", "", query)
}

// UnlockIdentityWithParams reads /login/control/unlock.
func (cli *ZSClient) UnlockIdentityWithParams(ctx context.Context, query param.UnlockIdentityParamDetail) (*view.UnlockIdentityView, error) {
	return readAction[view.UnlockIdentityView](ctx, cli, "v1/login/control/unlock", "", "", query)
}

// GetDataVolumeAttachableVmList reads /volumes/{id}/candidate-vm-instances.
func (cli *ZSClient) GetDataVolumeAttachableVmList(ctx context.Context, uuid string) ([]view.VmInstanceInventoryView, error) {
	return readList[view.VmInstanceInventoryView](ctx, cli, "v1/volumes/{id}/candidate-vm-instances", uuid, "inventories", nil)
}

// GetLdapEntryList reads /ldap/entry.
func (cli *ZSClient) GetLdapEntryList(ctx context.Context, query param.GetLdapEntryParamDetail) ([]view.LdapEntryInventoryView, error) {
	return readList[view.LdapEntryInventoryView](ctx, cli, "v1/ldap/entry", "", "inventories", query)
}

// GetResourceNamesList reads /resources/names.
func (cli *ZSClient) GetResourceNamesList(ctx context.Context, query param.GetResourceNamesParamDetail) ([]view.ResourceInventoryView, error) {
	return readList[view.ResourceInventoryView](ctx, cli, "v1/resources/names", "", "inventories", query)
}

// GetUsbDeviceCandidatesForAttachingVmList reads /vm-instances/{id}/candidate-usb-devices.
func (cli *ZSClient) GetUsbDeviceCandidatesForAttachingVmList(ctx context.Context, uuid string) ([]view.UsbDeviceInventoryView, error) {
	return readList[view.UsbDeviceInventoryView](ctx, cli, "v1/vm-instances/{id}/candidate-usb-devices", uuid, "inventories", nil)
}

// GetCandidateL3NetworksForLoadBalancerList reads /load-balancers/listeners/{id}/networks/candidates.
func (cli *ZSClient) GetCandidateL3NetworksForLoadBalancerList(ctx context.Context, uuid string) ([]view.L3NetworkInventoryView, error) {
	return readList[view.L3NetworkInventoryView](ctx, cli, "v1/load-balancers/listeners/{id}/networks/candidates", uuid, "inventories", nil)
}

// GetActiveAlarmStatusWithParams reads /zwatch/activealarms/status.
func (cli *ZSClient) GetActiveAlarmStatusWithParams(ctx context.Context, query param.GetActiveAlarmStatusParamDetail) (*view.GetActiveAlarmStatusView, error) {
	return readAction[view.GetActiveAlarmStatusView](ctx, cli, "v1/zwatch/activealarms/status", "", "", query)
}

// GetVpcIPsecLogWithParams reads /vpc/virtual-routers/ipseclog.
func (cli *ZSClient) GetVpcIPsecLogWithParams(ctx context.Context, query param.GetVpcIPsecLogParamDetail) (*view.GetVpcIPsecLogView, error) {
	return readAction[view.GetVpcIPsecLogView](ctx, cli, "v1/vpc/virtual-routers/ipseclog", "", "", query)
}

// GetVmTaskWithParams reads /vm-instances/task-details.
func (cli *ZSClient) GetVmTaskWithParams(ctx context.Context, query param.GetVmTaskParamDetail) (*view.GetChainTaskView, error) {
	return readAction[view.GetChainTaskView](ctx, cli, "v1/vm-instances/task-details", "", "", query)
}

// CreateBondingList returns every result of one request.
func (cli *ZSClient) CreateBondingList(ctx context.Context, params param.CreateBondingParam) ([]view.HostNetworkBondingInventoryView, error) {

	var resp []view.HostNetworkBondingInventoryView
	if err := cli.PostWithRespKey(ctx, "v1/hosts/bondings", "inventory", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetMetricDataWithParams reads /zwatch/metrics.
func (cli *ZSClient) GetMetricDataWithParams(ctx context.Context, query param.GetMetricDataParamDetail) (*view.GetMetricDataView, error) {
	return readAction[view.GetMetricDataView](ctx, cli, "v1/zwatch/metrics", "", "", query)
}

// GetVpcVRouterDistributedRoutingConnectionsWithParams reads /vpc/virtual-routers/{id}/tracked-connections.
func (cli *ZSClient) GetVpcVRouterDistributedRoutingConnectionsWithParams(ctx context.Context, uuid string) (*view.GetVpcVRouterDistributedRoutingConnectionsView, error) {
	return readAction[view.GetVpcVRouterDistributedRoutingConnectionsView](ctx, cli, "v1/vpc/virtual-routers/{id}/tracked-connections", uuid, "", nil)
}

// GetHostCandidatesForVmMigrationList reads /primary-storage/hosts/{id}/migration-candidates.
func (cli *ZSClient) GetHostCandidatesForVmMigrationList(ctx context.Context, uuid string, query param.GetHostCandidatesForVmMigrationParamDetail) ([]view.HostInventoryView, error) {
	return readList[view.HostInventoryView](ctx, cli, "v1/primary-storage/hosts/{id}/migration-candidates", uuid, "inventories", query)
}

// GetVmNicAttachableEipsList reads /vm-instances/nics/{id}/candidate-eips.
func (cli *ZSClient) GetVmNicAttachableEipsList(ctx context.Context, uuid string) ([]view.EipInventoryView, error) {
	return readList[view.EipInventoryView](ctx, cli, "v1/vm-instances/nics/{id}/candidate-eips", uuid, "inventories", nil)
}

// GetPhysicalMachineBlockDevicesWithParams reads /host/get-block-devices.
func (cli *ZSClient) GetPhysicalMachineBlockDevicesWithParams(ctx context.Context, query param.GetPhysicalMachineBlockDevicesParamDetail) (*view.GetPhysicalMachineBlockDevicesView, error) {
	return readAction[view.GetPhysicalMachineBlockDevicesView](ctx, cli, "v1/host/get-block-devices", "", "", query)
}

// GetCandidateNetworkBondingsList reads /cluster/hosts-network-bondings.
func (cli *ZSClient) GetCandidateNetworkBondingsList(ctx context.Context, query param.GetCandidateNetworkBondingsParamDetail) ([]view.HostNetworkBondingInventoryView, error) {
	return readList[view.HostNetworkBondingInventoryView](ctx, cli, "v1/cluster/hosts-network-bondings", "", "inventories", query)
}

// GetZWatchAlertHistogramWithParams reads /zwatch/alert-histories/histogram.
func (cli *ZSClient) GetZWatchAlertHistogramWithParams(ctx context.Context, query param.GetZWatchAlertHistogramParamDetail) (*view.GetZWatchAlertHistogramView, error) {
	return readAction[view.GetZWatchAlertHistogramView](ctx, cli, "v1/zwatch/alert-histories/histogram", "", "", query)
}

// GetCandidateL3NetworksForServerGroupList reads /load-balancers/servergroups/candidate-l3network.
func (cli *ZSClient) GetCandidateL3NetworksForServerGroupList(ctx context.Context) ([]view.L3NetworkInventoryView, error) {
	return readList[view.L3NetworkInventoryView](ctx, cli, "v1/load-balancers/servergroups/candidate-l3network", "", "inventories", nil)
}

// GetMemorySnapshotGroupReferenceList reads /memory-snapshots/group/reference.
func (cli *ZSClient) GetMemorySnapshotGroupReferenceList(ctx context.Context, query param.GetMemorySnapshotGroupReferenceParamDetail) ([]view.VolumeSnapshotGroupInventoryView, error) {
	return readList[view.VolumeSnapshotGroupInventoryView](ctx, cli, "v1/memory-snapshots/group/reference", "", "inventories", query)
}

// GetVpcVRouterNetworkServiceStateWithParams reads /vpc/virtual-routers/{id}/networkservicestate.
func (cli *ZSClient) GetVpcVRouterNetworkServiceStateWithParams(ctx context.Context, uuid string, query param.GetVpcVRouterNetworkServiceStateParamDetail) (*view.GetVpcVRouterNetworkServiceStateView, error) {
	return readAction[view.GetVpcVRouterNetworkServiceStateView](ctx, cli, "v1/vpc/virtual-routers/{id}/networkservicestate", uuid, "", query)
}

// GetCandidateVMForAttachingAffinityGroupList reads /VM/attachingGroup.
func (cli *ZSClient) GetCandidateVMForAttachingAffinityGroupList(ctx context.Context, query param.GetCandidateVMForAttachingAffinityGroupParamDetail) ([]view.VmInstanceInventoryView, error) {
	return readList[view.VmInstanceInventoryView](ctx, cli, "v1/VM/attachingGroup", "", "inventories", query)
}

// GetTrashOnPrimaryStorageList reads /primary-storage/trash.
func (cli *ZSClient) GetTrashOnPrimaryStorageList(ctx context.Context, query param.GetTrashOnPrimaryStorageParamDetail) ([]view.InstallPathRecycleInventoryView, error) {
	return readList[view.InstallPathRecycleInventoryView](ctx, cli, "v1/primary-storage/trash", "", "inventories", query)
}

// GetAccessPathWithParams reads /block-volumes/access/path.
func (cli *ZSClient) GetAccessPathWithParams(ctx context.Context, query param.GetAccessPathParamDetail) (*view.GetAccessPathView, error) {
	return readAction[view.GetAccessPathView](ctx, cli, "v1/block-volumes/access/path", "", "", query)
}

// GetCandidateVmNicsForLoadBalancerList reads /load-balancers/listeners/{id}/vm-instances/candidate-nics.
func (cli *ZSClient) GetCandidateVmNicsForLoadBalancerList(ctx context.Context, uuid string) ([]view.VmNicInventoryView, error) {
	return readList[view.VmNicInventoryView](ctx, cli, "v1/load-balancers/listeners/{id}/vm-instances/candidate-nics", uuid, "inventories", nil)
}

// LocalStorageGetVolumeMigratableHostsList reads /volumes/{id}/migration-target-hosts.
func (cli *ZSClient) LocalStorageGetVolumeMigratableHostsList(ctx context.Context, uuid string) ([]view.HostInventoryView, error) {
	return readList[view.HostInventoryView](ctx, cli, "v1/volumes/{id}/migration-target-hosts", uuid, "inventories", nil)
}

// GetVpcAttachedLoadBalancerList returns every result of one request.
func (cli *ZSClient) GetVpcAttachedLoadBalancerList(ctx context.Context, uuid string, params param.GetVpcAttachedLoadBalancerParam) ([]view.LoadBalancerInventoryView, error) {
	if err := checkIDs(uuid); err != nil {
		return nil, err
	}

	var resp []view.LoadBalancerInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/vpc/virtual-routers/%s/attached-lb", uuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetVpcAttachedPortForwardingRulesList returns every result of one request.
func (cli *ZSClient) GetVpcAttachedPortForwardingRulesList(ctx context.Context, uuid string, params param.GetVpcAttachedPortForwardingRulesParam) ([]view.PortForwardingRuleInventoryView, error) {
	if err := checkIDs(uuid); err != nil {
		return nil, err
	}

	var resp []view.PortForwardingRuleInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/vpc/virtual-routers/%s/attached-pf", uuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// SetServiceTypeOnHostNetworkInterfaceList returns every result of one request.
func (cli *ZSClient) SetServiceTypeOnHostNetworkInterfaceList(ctx context.Context, params param.SetServiceTypeOnHostNetworkInterfaceParam) ([]view.HostNetworkInterfaceServiceRefInventoryView, error) {

	var resp []view.HostNetworkInterfaceServiceRefInventoryView
	if err := cli.PostWithRespKey(ctx, "v1/hosts/nics/service-types", "inventory", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetBackupStorageCandidatesForImageMigrationList reads /backup-storage/{id}/migration-candidates.
func (cli *ZSClient) GetBackupStorageCandidatesForImageMigrationList(ctx context.Context, uuid string) ([]view.BackupStorageInventoryView, error) {
	return readList[view.BackupStorageInventoryView](ctx, cli, "v1/backup-storage/{id}/migration-candidates", uuid, "inventories", nil)
}

// GetPciDeviceCandidatesForAttachingVmList reads /vm-instances/{id}/candidate-pci-devices.
func (cli *ZSClient) GetPciDeviceCandidatesForAttachingVmList(ctx context.Context, uuid string) ([]view.PciDeviceInventoryView, error) {
	return readList[view.PciDeviceInventoryView](ctx, cli, "v1/vm-instances/{id}/candidate-pci-devices", uuid, "inventories", nil)
}

// GetVipAvailablePortWithParams reads /vips/{id}/get-port-availability.
func (cli *ZSClient) GetVipAvailablePortWithParams(ctx context.Context, uuid string, query param.GetVipAvailablePortParamDetail) (*view.GetVipAvailablePortView, error) {
	return readAction[view.GetVipAvailablePortView](ctx, cli, "v1/vips/{id}/get-port-availability", uuid, "", query)
}

// GetNoTriggerSchedulerJobsList reads /scheduler/jobs/candidates.
func (cli *ZSClient) GetNoTriggerSchedulerJobsList(ctx context.Context) ([]view.SchedulerJobInventoryView, error) {
	return readList[view.SchedulerJobInventoryView](ctx, cli, "v1/scheduler/jobs/candidates", "", "inventories", nil)
}

// GetResourceStackFromResourceWithParams reads /cloudformation/resources/stack.
func (cli *ZSClient) GetResourceStackFromResourceWithParams(ctx context.Context, query param.GetResourceStackFromResourceParamDetail) (*view.GetResourceStackFromResourceView, error) {
	return readAction[view.GetResourceStackFromResourceView](ctx, cli, "v1/cloudformation/resources/stack", "", "", query)
}

// GetSharedBlockCandidateWithParams reads /primary-storage/sharedblockgroup/sharedblock-candidates.
func (cli *ZSClient) GetSharedBlockCandidateWithParams(ctx context.Context, query param.GetSharedBlockCandidateParamDetail) (*view.GetSharedBlockCandidateView, error) {
	return readAction[view.GetSharedBlockCandidateView](ctx, cli, "v1/primary-storage/sharedblockgroup/sharedblock-candidates", "", "", query)
}

// GetCandidateVmForAttachingIsoList reads /images/iso/{id}/vm-candidates.
func (cli *ZSClient) GetCandidateVmForAttachingIsoList(ctx context.Context, uuid string) ([]view.VmInstanceInventoryView, error) {
	return readList[view.VmInstanceInventoryView](ctx, cli, "v1/images/iso/{id}/vm-candidates", uuid, "inventories", nil)
}

// CreateResourceAttributeValueList returns every result of one request.
func (cli *ZSClient) CreateResourceAttributeValueList(ctx context.Context, keyUuid string, params param.CreateResourceAttributeValueParam) ([]view.CreateResourceAttributeResultView, error) {
	if err := checkIDs(keyUuid); err != nil {
		return nil, err
	}

	var resp []view.CreateResourceAttributeResultView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/resource-attributes/%s/resources", keyUuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// ValidateSecurityGroupRuleWithParams reads /security-groups/{id}/rules/validation.
func (cli *ZSClient) ValidateSecurityGroupRuleWithParams(ctx context.Context, uuid string, query param.ValidateSecurityGroupRuleParamDetail) (*view.ValidateSecurityGroupRuleView, error) {
	return readAction[view.ValidateSecurityGroupRuleView](ctx, cli, "v1/security-groups/{id}/rules/validation", uuid, "", query)
}

// GetTwoFactorAuthenticationSecretWithParams reads /twofactorauthentication/secret.
func (cli *ZSClient) GetTwoFactorAuthenticationSecretWithParams(ctx context.Context, query param.GetTwoFactorAuthenticationSecretParamDetail) (*view.TwoFactorAuthenticationSecretInventoryView, error) {
	return readAction[view.TwoFactorAuthenticationSecretInventoryView](ctx, cli, "v1/twofactorauthentication/secret", "", "inventory", query)
}

// GetVipQosList reads /vip/{id}/vip-qos.
func (cli *ZSClient) GetVipQosList(ctx context.Context, uuid string) ([]view.VipQosInventoryView, error) {
	return readList[view.VipQosInventoryView](ctx, cli, "v1/vip/{id}/vip-qos", uuid, "inventories", nil)
}

// GetVirtualRouterSoftwareVersionList reads /vpc/virtual-routers/softwareversion.
func (cli *ZSClient) GetVirtualRouterSoftwareVersionList(ctx context.Context, query param.GetVirtualRouterSoftwareVersionParamDetail) ([]view.VirtualRouterSoftwareVersionInventoryView, error) {
	return readList[view.VirtualRouterSoftwareVersionInventoryView](ctx, cli, "v1/vpc/virtual-routers/softwareversion", "", "inventories", query)
}

// GetVmDnsList reads /vm-instances/{id}/dns.
func (cli *ZSClient) GetVmDnsList(ctx context.Context, uuid string) ([]view.VmDnsInventoryView, error) {
	return readList[view.VmDnsInventoryView](ctx, cli, "v1/vm-instances/{id}/dns", uuid, "vmDnsList", nil)
}

// SetVmDnsList returns every result of one request.
func (cli *ZSClient) SetVmDnsList(ctx context.Context, vmInstanceUuid string, params param.SetVmDnsParam) ([]view.VmDnsInventoryView, error) {
	if err := checkIDs(vmInstanceUuid); err != nil {
		return nil, err
	}

	var resp []view.VmDnsInventoryView
	if err := cli.PutWithSpec(ctx, "v1/vm-instances", vmInstanceUuid, "actions", "inventories", map[string]interface{}{
		"setVmDns": params.Params,
	}, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// CreateFirewallRuleFromConfigFileList returns every result of one request.
func (cli *ZSClient) CreateFirewallRuleFromConfigFileList(ctx context.Context, params param.CreateFirewallRuleFromConfigFileParam) ([]view.VpcFirewallRuleSetInventoryView, error) {

	var resp []view.VpcFirewallRuleSetInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/vpcfirewalls/rules/from-file"), "inventory", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetZceXCapabilityWithParams reads /zce-x-plugin/capability.
func (cli *ZSClient) GetZceXCapabilityWithParams(ctx context.Context, query param.GetZceXCapabilityParamDetail) (*view.GetZceXCapabilityView, error) {
	return readAction[view.GetZceXCapabilityView](ctx, cli, "v1/zce-x-plugin/capability", "", "", query)
}

// SetSecurityMachineKeyList returns every result of one request.
func (cli *ZSClient) SetSecurityMachineKeyList(ctx context.Context, uuid string, params param.SetSecurityMachineKeyParam) ([]view.SecurityMachineInventoryView, error) {
	if err := checkIDs(uuid); err != nil {
		return nil, err
	}

	var resp []view.SecurityMachineInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/secret-resource-pool-token/set/%s/actions", uuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetLicenseRecordsList returns the license history.
func (cli *ZSClient) GetLicenseRecordsList(ctx context.Context) ([]view.LicenseHistoryInventoryView, error) {
	return readList[view.LicenseHistoryInventoryView](ctx, cli, "v1/licenses/records", "", "inventories", nil)
}

// CheckBatchDataIntegrityWithParams reads /check/batch/data/integrity/.
func (cli *ZSClient) CheckBatchDataIntegrityWithParams(ctx context.Context, query param.CheckBatchDataIntegrityParamDetail) (*view.CheckBatchDataIntegrityView, error) {
	return readAction[view.CheckBatchDataIntegrityView](ctx, cli, "v1/check/batch/data/integrity/", "", "", query)
}

// GetFaultToleranceVmsWithParams reads /vm-instances/fault-tolerance/sub-vms.
func (cli *ZSClient) GetFaultToleranceVmsWithParams(ctx context.Context, query param.GetFaultToleranceVmsParamDetail) (*view.GetFaultToleranceVmsView, error) {
	return readAction[view.GetFaultToleranceVmsView](ctx, cli, "v1/vm-instances/fault-tolerance/sub-vms", "", "", query)
}

// GetVpcAttachedNetflowList returns every result of one request.
func (cli *ZSClient) GetVpcAttachedNetflowList(ctx context.Context, uuid string, params param.GetVpcAttachedNetflowParam) ([]view.FlowMeterInventoryView, error) {
	if err := checkIDs(uuid); err != nil {
		return nil, err
	}

	var resp []view.FlowMeterInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/vpc/virtual-routers/%s/attached-netflow", uuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// GetZStoneCapabilityWithParams reads /zstone-plugin/capability.
func (cli *ZSClient) GetZStoneCapabilityWithParams(ctx context.Context, query param.GetZStoneCapabilityParamDetail) (*view.GetZStoneCapabilityView, error) {
	return readAction[view.GetZStoneCapabilityView](ctx, cli, "v1/zstone-plugin/capability", "", "", query)
}

// AddVRouterNetworksToFlowMeterList returns every result of one request.
func (cli *ZSClient) AddVRouterNetworksToFlowMeterList(ctx context.Context, flowMeterUuid, vRouterUuid string, params param.AddVRouterNetworksToFlowMeterParam) ([]view.NetworkRouterFlowMeterRefInventoryView, error) {
	if err := checkIDs(flowMeterUuid, vRouterUuid); err != nil {
		return nil, err
	}

	var resp []view.NetworkRouterFlowMeterRefInventoryView
	if err := cli.PostWithRespKey(ctx, fmt.Sprintf("v1/flowmeters/%s/router/%s/addnetworks", flowMeterUuid, vRouterUuid), "inventories", params, &resp); err != nil {
		return nil, err
	}
	return resp, nil
}

// SubmitEnableCdpTask requires the task identifier omitted by EnableCdpTaskAsync.
func (cli *ZSClient) SubmitEnableCdpTask(ctx context.Context, id string, params param.EnableCdpTaskParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(id); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServicePost(ctx, "v1/cdp-task/enable/"+id, params)
}
