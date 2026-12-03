// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func (cli *ZSClient) SubmitCreateZone(ctx context.Context, params param.CreateZoneParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/zones", params)
}

func (cli *ZSClient) SubmitUpdateZone(ctx context.Context, uuid string, params param.UpdateZoneParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/zones", uuid, params)
}

func (cli *ZSClient) SubmitDeleteZone(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/zones", uuid, "", url.Values{"deleteMode": {"Permissive"}})
}

func (cli *ZSClient) SubmitCreateCluster(ctx context.Context, params param.CreateClusterParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/clusters", params)
}

func (cli *ZSClient) SubmitUpdateCluster(ctx context.Context, uuid string, params param.UpdateClusterParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/clusters", uuid, params)
}

func (cli *ZSClient) SubmitDeleteCluster(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/clusters", uuid, "", url.Values{"deleteMode": {"Permissive"}})
}
