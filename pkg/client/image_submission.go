// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func (cli *ZSClient) SubmitAddImage(ctx context.Context, request param.AddImageParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/images", request)
}

func (cli *ZSClient) SubmitUpdateImage(ctx context.Context, uuid string, request param.UpdateImageParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/images", uuid, request)
}

func (cli *ZSClient) SubmitDeleteImage(ctx context.Context, uuid string, storage []string) (string, jsonutils.JSONObject, error) {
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
	return cli.submitNetworkServicePost(ctx, "v1/images/data-volume-templates/from/volumes/"+volume, request)
}

func (cli *ZSClient) SubmitCreateDataVolumeTemplateFromVolumeSnapshot(ctx context.Context, snapshot string, request param.CreateDataVolumeTemplateFromVolumeSnapshotParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/images/data-volume-templates/from/volume-snapshots/"+snapshot, request)
}
