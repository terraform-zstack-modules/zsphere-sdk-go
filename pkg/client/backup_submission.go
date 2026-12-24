// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitDeleteVmBackup submits one cleanup operation for a VM backup group.
func (cli *ZSClient) SubmitDeleteVmBackup(ctx context.Context, groupUUID string) (string, jsonutils.JSONObject, error) {
	query := url.Values{"deleteMode": {"Permissive"}, "handleDependency": {"true"}}
	return cli.submitNetworkServiceDelete(ctx, "v1/vm-backups", groupUUID, "", query)
}

// SubmitCreateVolumeBackup preserves the API job receipt for one volume backup.
func (cli *ZSClient) SubmitCreateVolumeBackup(ctx context.Context, volumeUUID string, params param.CreateVolumeBackupParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(volumeUUID); err != nil {
		return "", nil, err
	}
	return cli.submitVolumePost(ctx, "v1/volumes/"+volumeUUID+"/volume-backups", params)
}

// SubmitCreateVmBackup preserves the complete set of volume backup inventories.
func (cli *ZSClient) SubmitCreateVmBackup(ctx context.Context, rootVolumeUUID string, params param.CreateVmBackupParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(rootVolumeUUID); err != nil {
		return "", nil, err
	}
	return cli.submitVolumePost(ctx, "v1/volumes/"+rootVolumeUUID+"/vm-backups", params)
}

// SubmitCreateVmFromVmBackup preserves the receipt for provisioning from a backup group.
func (cli *ZSClient) SubmitCreateVmFromVmBackup(ctx context.Context, groupUUID string, params param.CreateVmFromVmBackupParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(groupUUID); err != nil {
		return "", nil, err
	}
	return cli.submitVolumePost(ctx, "v1/vm-instances/from/vm-backups/"+groupUUID, params)
}

// SubmitRevertVmFromVmBackup preserves the receipt for reverting the original VM.
func (cli *ZSClient) SubmitRevertVmFromVmBackup(ctx context.Context, groupUUID string, params param.RevertVmFromVmBackupParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(groupUUID); err != nil {
		return "", nil, err
	}
	address := cli.getPutURL("v1/vm-backups", groupUUID, "actions")
	body := map[string]any{"revertVmFromVmBackup": params.Params}
	receipt, headers, response, err := cli.httpPut(ctx, address, jsonMarshal(body), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitDeleteVolumeBackup preserves live backup dependencies during deletion.
func (cli *ZSClient) SubmitDeleteVolumeBackup(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	address := cli.getDeleteURL("v1/volume-backups", uuid, "", "deleteMode=Permissive&handleDependency=true")
	receipt, headers, response, err := cli.httpDelete(ctx, address, true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}
