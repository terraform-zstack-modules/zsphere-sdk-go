// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"fmt"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitCreateDataVolume creates a data volume and preserves its API job receipt.
func (cli *ZSClient) SubmitCreateDataVolume(ctx context.Context, params param.CreateDataVolumeParam) (string, jsonutils.JSONObject, error) {
	return cli.submitVolumePost(ctx, "v1/volumes/data", params)
}

// SubmitAttachDataVolumeToVm attaches a data volume and preserves its API job receipt.
func (cli *ZSClient) SubmitAttachDataVolumeToVm(ctx context.Context, volumeUUID, vmUUID string, params param.AttachDataVolumeToVmParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(volumeUUID, vmUUID); err != nil {
		return "", nil, err
	}
	return cli.submitVolumePost(ctx, fmt.Sprintf("v1/volumes/%s/vm-instances/%s", volumeUUID, vmUUID), params)
}

// SubmitDetachDataVolumeFromVm detaches, preserving the volume and returning the API job receipt.
func (cli *ZSClient) SubmitDetachDataVolumeFromVm(ctx context.Context, volumeUUID, vmUUID string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(volumeUUID, vmUUID); err != nil {
		return "", nil, err
	}
	query := url.Values{"vmUuid": {vmUUID}}
	address := cli.getDeleteURL("v1/volumes", volumeUUID, "vm-instances", query.Encode())
	receipt, headers, response, err := cli.httpDelete(ctx, address, true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitResizeDataVolume grows a data volume and preserves its API job receipt.
func (cli *ZSClient) SubmitResizeDataVolume(ctx context.Context, uuid string, params param.ResizeDataVolumeParam) (string, jsonutils.JSONObject, error) {
	if err := validateResize(uuid, params.Params.Size, nil); err != nil {
		return "", nil, err
	}
	return cli.submitVolumeResize(ctx, "v1/volumes/data/resize", uuid, params)
}

// SubmitResizeRootVolume grows a root volume and preserves its API job receipt.
func (cli *ZSClient) SubmitResizeRootVolume(ctx context.Context, uuid string, params param.ResizeRootVolumeParam) (string, jsonutils.JSONObject, error) {
	if err := validateResize(uuid, params.Params.Size, params.Params.VmInstanceUuid); err != nil {
		return "", nil, err
	}
	return cli.submitVolumeResize(ctx, "v1/volumes/resize", uuid, params)
}

func (cli *ZSClient) submitVolumeResize(ctx context.Context, resource, uuid string, params any) (string, jsonutils.JSONObject, error) {
	address := cli.getPutURL(resource, uuid, "actions")
	receipt, headers, response, err := cli.httpPut(ctx, address, jsonMarshal(params), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitDeleteDataVolume follows the server's deletion policy and preserves its receipt.
func (cli *ZSClient) SubmitDeleteDataVolume(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	query := url.Values{"deleteMode": {string(param.DeleteModePermissive)}}
	address := cli.getDeleteURL("v1/volumes", uuid, "", query.Encode())
	receipt, headers, response, err := cli.httpDelete(ctx, address, true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitRecoverDataVolume restores a deleted volume and preserves its receipt.
func (cli *ZSClient) SubmitRecoverDataVolume(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitDataVolumeAction(ctx, uuid, "recoverDataVolume", param.RecoverDataVolumeParamDetail{})
}

// SubmitExpungeDataVolume permanently removes a deleted volume and preserves its receipt.
func (cli *ZSClient) SubmitExpungeDataVolume(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitDataVolumeAction(ctx, uuid, "expungeDataVolume", param.ExpungeDataVolumeParamDetail{})
}

func (cli *ZSClient) submitDataVolumeAction(ctx context.Context, uuid, operation string, params any) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	address := cli.getPutURL("v1/volumes", uuid, "actions")
	receipt, headers, response, err := cli.httpPut(ctx, address, jsonMarshal(map[string]any{operation: params}), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

func (cli *ZSClient) submitVolumePost(ctx context.Context, resource string, params any) (string, jsonutils.JSONObject, error) {
	receipt, headers, response, err := cli.httpPost(ctx, cli.getPostURL(resource), jsonMarshal(params), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitCreateDataVolumeFromVolumeTemplate returns the receipt or immediate event without polling.
func (c *ZSClient) SubmitCreateDataVolumeFromVolumeTemplate(ctx context.Context, id string, p param.CreateDataVolumeFromVolumeTemplateParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(id, p.Params.PrimaryStorageUuid); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServicePost(ctx, "v1/volumes/data/from/data-volume-templates/"+id, p)
}

// SubmitCreateDataVolumeFromVolumeSnapshot returns the receipt or immediate event without polling.
func (c *ZSClient) SubmitCreateDataVolumeFromVolumeSnapshot(ctx context.Context, id string, p param.CreateDataVolumeFromVolumeSnapshotParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(id); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServicePost(ctx, "v1/volumes/data/from/volume-snapshots/"+id, p)
}
