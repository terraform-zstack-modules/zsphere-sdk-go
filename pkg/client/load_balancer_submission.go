// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func (cli *ZSClient) SubmitCreateLoadBalancer(ctx context.Context, params param.CreateLoadBalancerParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/load-balancers", params)
}

func (cli *ZSClient) SubmitCreateLoadBalancerListener(ctx context.Context, parent string, params param.CreateLoadBalancerListenerParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(parent); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServicePost(ctx, "v1/load-balancers/"+parent+"/listeners", params)
}

func (cli *ZSClient) SubmitCreateLoadBalancerServerGroup(ctx context.Context, parent string, params param.CreateLoadBalancerServerGroupParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(parent); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServicePost(ctx, "v1/load-balancers/"+parent+"/servergroups", params)
}

func (cli *ZSClient) SubmitDeleteLoadBalancer(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/load-balancers", uuid, "", url.Values{"deleteMode": {"Permissive"}})
}

func (cli *ZSClient) SubmitDeleteLoadBalancerListener(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/load-balancers/listeners", uuid, "", nil)
}

func (cli *ZSClient) SubmitDeleteLoadBalancerServerGroup(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/load-balancers/servergroups", uuid, "", nil)
}

func (cli *ZSClient) SubmitAddVmNicToLoadBalancer(ctx context.Context, listener, nic string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(listener, nic); err != nil {
		return "", nil, err
	}
	request := param.AddVmNicToLoadBalancerParam{Params: param.AddVmNicToLoadBalancerParamDetail{VmNicUuids: []string{nic}}}
	return cli.submitNetworkServicePost(ctx, "v1/load-balancers/listeners/"+listener+"/vm-instances/nics", request)
}

func (cli *ZSClient) SubmitRemoveVmNicFromLoadBalancer(ctx context.Context, listener, nic string) (string, jsonutils.JSONObject, error) {
	values := url.Values{"vmNicUuids": {nic}}
	return cli.submitNetworkServiceDelete(ctx, "v1/load-balancers/listeners", listener, "vm-instances/nics", values)
}
