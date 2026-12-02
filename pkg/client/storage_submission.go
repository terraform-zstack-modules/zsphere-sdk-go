// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func (cli *ZSClient) SubmitAddLocalPrimaryStorage(ctx context.Context, request param.AddLocalPrimaryStorageParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/primary-storage/local-storage", request)
}

func (cli *ZSClient) SubmitAddNfsPrimaryStorage(ctx context.Context, request param.AddNfsPrimaryStorageParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/primary-storage/nfs", request)
}

func (cli *ZSClient) SubmitAddImageStoreBackupStorage(ctx context.Context, request param.AddImageStoreBackupStorageParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/backup-storage/image-store", request)
}

func (cli *ZSClient) SubmitUpdatePrimaryStorage(ctx context.Context, storage string, request param.UpdatePrimaryStorageParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/primary-storage", storage, request)
}

func (cli *ZSClient) SubmitUpdateBackupStorage(ctx context.Context, storage string, request param.UpdateBackupStorageParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/backup-storage", storage, request)
}

func (cli *ZSClient) SubmitDeletePrimaryStorage(ctx context.Context, storage string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/primary-storage", storage, "", url.Values{"deleteMode": {"Permissive"}})
}

func (cli *ZSClient) SubmitDeleteBackupStorage(ctx context.Context, storage string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/backup-storage", storage, "", url.Values{"deleteMode": {"Permissive"}})
}

func (cli *ZSClient) SubmitPrimaryStorageCluster(ctx context.Context, storage, cluster string, attach bool) (string, jsonutils.JSONObject, error) {
	if attach {
		return cli.submitNetworkServicePost(ctx, "v1/clusters/"+cluster+"/primary-storage/"+storage, map[string]any{"params": map[string]any{}})
	}
	return cli.submitNetworkServiceDelete(ctx, "v1/clusters", cluster, "primary-storage/"+storage, nil)
}

func (cli *ZSClient) SubmitBackupStorageZone(ctx context.Context, storage, zone string, attach bool) (string, jsonutils.JSONObject, error) {
	if attach {
		return cli.submitNetworkServicePost(ctx, "v1/zones/"+zone+"/backup-storage/"+storage, map[string]any{"params": map[string]any{}})
	}
	return cli.submitNetworkServiceDelete(ctx, "v1/zones", zone, "backup-storage/"+storage, nil)
}
