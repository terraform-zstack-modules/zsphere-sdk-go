// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func (cli *ZSClient) SubmitAddKVMHost(ctx context.Context, request param.AddKVMHostParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/hosts/kvm", request)
}

func (cli *ZSClient) SubmitUpdateHost(ctx context.Context, host string, request param.UpdateHostParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/hosts", host, request)
}

func (cli *ZSClient) SubmitDeleteHost(ctx context.Context, host string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/hosts", host, "", url.Values{"deleteMode": {"Permissive"}})
}

func (cli *ZSClient) SubmitCreateAlarm(ctx context.Context, request param.CreateAlarmParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/zwatch/alarms", request)
}

func (cli *ZSClient) SubmitDeleteAlarm(ctx context.Context, alarm string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/zwatch/alarms", alarm, "", url.Values{"deleteMode": {"Permissive"}})
}
