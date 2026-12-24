// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/view"
)

func (cli *ZSClient) SubmitAddImage(ctx context.Context, request param.AddImageParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/images", request)
}

func (cli *ZSClient) SubmitUpdateImage(ctx context.Context, uuid string, request param.UpdateImageParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/images", uuid, request)
}

func (cli *ZSClient) SubmitDeleteImage(ctx context.Context, uuid string, storage []string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(storage...); err != nil {
		return "", nil, err
	}
	query := url.Values{"backupStorageUuids": storage, "deleteMode": {"Permissive"}}
	return cli.submitNetworkServiceDelete(ctx, "v1/images", uuid, "", query)
}

func (cli *ZSClient) SubmitRecoverImage(ctx context.Context, uuid string, request param.RecoverImageParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/images", uuid, request)
}

func (cli *ZSClient) SubmitExpungeImage(ctx context.Context, uuid string, request param.ExpungeImageParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/images", uuid, request)
}

func (cli *ZSClient) SubmitSyncImage(ctx context.Context, storage string) (string, jsonutils.JSONObject, error) {
	request := map[string]any{"syncImage": map[string]any{}}
	return cli.submitNetworkServiceUpdate(ctx, "v1/backup-storage/image-store", storage, request)
}

func (cli *ZSClient) SubmitCreateDataVolumeTemplateFromVolume(ctx context.Context, volume string, request param.CreateDataVolumeTemplateFromVolumeParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(volume); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServicePost(ctx, "v1/images/data-volume-templates/from/volumes/"+volume, request)
}

func (cli *ZSClient) SubmitCreateDataVolumeTemplateFromVolumeSnapshot(ctx context.Context, snapshot string, request param.CreateDataVolumeTemplateFromVolumeSnapshotParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(snapshot); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServicePost(ctx, "v1/images/data-volume-templates/from/volume-snapshots/"+snapshot, request)
}

func (c *ZSClient) snapshotImage(ctx context.Context, kind, id string, p any) (*view.ImageInventoryView, error) {
	if err := checkIDs(id); err != nil {
		return nil, err
	}
	var event view.CreateRootVolumeTemplateFromVolumeSnapshotEventView
	err := c.PostWithRespKey(ctx, "v1/images/"+kind+"-volume-templates/from/volume-snapshots/"+id, "", p, &event)
	if err != nil {
		return nil, err
	}
	if event.Inventory.UUID == "" {
		return nil, ErrUnconfirmed
	}
	if len(event.Failures) > 0 {
		return &event.Inventory, &PartialImageError{Failures: event.Failures}
	}
	return &event.Inventory, nil
}

// PartialImageError indicates that an image exists but some copies failed.
type PartialImageError struct{ Failures []view.FailureView }

func (e *PartialImageError) Error() string { return "image created with backup storage failures" }

// SubmitCreateRootVolumeTemplateFromRootVolume returns the receipt or immediate event without polling.
func (c *ZSClient) SubmitCreateRootVolumeTemplateFromRootVolume(ctx context.Context, id string, p param.CreateRootVolumeTemplateFromRootVolumeParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(id); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServicePost(ctx, "v1/images/root-volume-templates/from/volumes/"+id, p)
}

// SubmitCreateRootVolumeTemplateFromVolumeSnapshot returns the receipt or immediate event without polling.
func (c *ZSClient) SubmitCreateRootVolumeTemplateFromVolumeSnapshot(ctx context.Context, id string, p param.CreateRootVolumeTemplateFromVolumeSnapshotParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(id); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServicePost(ctx, "v1/images/root-volume-templates/from/volume-snapshots/"+id, p)
}
