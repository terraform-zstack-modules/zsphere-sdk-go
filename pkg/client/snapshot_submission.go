// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitCreateVolumeSnapshot creates a snapshot and preserves its API job receipt.
func (cli *ZSClient) SubmitCreateVolumeSnapshot(ctx context.Context, volumeUUID string, params param.CreateVolumeSnapshotParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(volumeUUID); err != nil {
		return "", nil, err
	}
	return cli.submitVolumePost(ctx, "v1/volumes/"+volumeUUID+"/volume-snapshots", params)
}

// SubmitCreateVolumeSnapshotGroup creates a group and preserves its API job receipt.
func (cli *ZSClient) SubmitCreateVolumeSnapshotGroup(ctx context.Context, params param.CreateVolumeSnapshotGroupParam) (string, jsonutils.JSONObject, error) {
	return cli.submitVolumePost(ctx, "v1/volume-snapshots/group", params)
}

// SubmitRevertVolumeFromSnapshot reverts a volume and preserves its API job receipt.
func (cli *ZSClient) SubmitRevertVolumeFromSnapshot(ctx context.Context, uuid string, params param.RevertVolumeFromSnapshotParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	return cli.submitSnapshotRevert(ctx, "v1/volume-snapshots", uuid, map[string]any{"revertVolumeFromSnapshot": params.Params})
}

// SubmitRevertVmFromSnapshotGroup preserves the receipt and full per-volume result.
func (cli *ZSClient) SubmitRevertVmFromSnapshotGroup(ctx context.Context, uuid string, params param.RevertVmFromSnapshotGroupParam) (string, jsonutils.JSONObject, error) {
	return cli.submitSnapshotRevert(ctx, "v1/volume-snapshots/group", uuid, map[string]any{"revertVmFromSnapshotGroup": params.Params})
}

// SubmitDeleteSingleVolumeSnapshot deletes just the specified snapshot.
func (cli *ZSClient) SubmitDeleteSingleVolumeSnapshot(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitSnapshotDeletion(ctx, "v1/volume-snapshots", uuid)
}

// SubmitDeleteVolumeSnapshotGroup deletes the group's snapshots with single-snapshot scope.
func (cli *ZSClient) SubmitDeleteVolumeSnapshotGroup(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitSnapshotDeletion(ctx, "v1/volume-snapshots/group", uuid)
}

func (cli *ZSClient) submitSnapshotDeletion(ctx context.Context, resource, uuid string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	address := cli.getDeleteURL(resource, uuid, "", "scope=single&deleteMode=Permissive")
	receipt, headers, response, err := cli.httpDelete(ctx, address, true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

func (cli *ZSClient) submitSnapshotRevert(ctx context.Context, resource, uuid string, params any) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	address := cli.getPutURL(resource, uuid, "actions")
	receipt, headers, response, err := cli.httpPut(ctx, address, jsonMarshal(params), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}
