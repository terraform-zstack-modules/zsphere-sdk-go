// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func (cli *ZSClient) SubmitCreateL3Network(ctx context.Context, params param.CreateL3NetworkParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/l3-networks", params)
}

func (cli *ZSClient) SubmitUpdateL3Network(ctx context.Context, uuid string, params param.UpdateL3NetworkParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/l3-networks", uuid, params)
}

func (cli *ZSClient) SubmitDeleteL3Network(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/l3-networks", uuid, "", url.Values{"deleteMode": {"Permissive"}})
}
