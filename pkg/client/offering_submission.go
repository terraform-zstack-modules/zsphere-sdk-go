// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func (cli *ZSClient) SubmitCreateDiskOffering(ctx context.Context, request param.CreateDiskOfferingParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/disk-offerings", request)
}

func (cli *ZSClient) SubmitCreateInstanceOffering(ctx context.Context, request param.CreateInstanceOfferingParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/instance-offerings", request)
}

func (cli *ZSClient) SubmitUpdateDiskOffering(ctx context.Context, uuid string, request param.UpdateDiskOfferingParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/disk-offerings", uuid, request)
}

func (cli *ZSClient) SubmitUpdateInstanceOffering(ctx context.Context, uuid string, request param.UpdateInstanceOfferingParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/instance-offerings", uuid, request)
}

func (cli *ZSClient) SubmitUpdateVolume(ctx context.Context, uuid string, request param.UpdateVolumeParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/volumes", uuid, request)
}
