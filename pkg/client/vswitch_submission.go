// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func (cli *ZSClient) SubmitCreateL2VirtualSwitch(ctx context.Context, params param.CreateL2VirtualSwitchParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/l2-networks/virtual-switch", params)
}

func (cli *ZSClient) SubmitCreateL2VlanNetwork(ctx context.Context, params param.CreateL2VlanNetworkParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/l2-networks/vlan", params)
}

func (cli *ZSClient) SubmitUpdateL2Network(ctx context.Context, uuid string, params param.UpdateL2NetworkParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/l2-networks", uuid, params)
}

func (cli *ZSClient) SubmitDeleteL2Network(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/l2-networks", uuid, "", url.Values{"deleteMode": {"Permissive"}})
}

// l2ClusterAttachRequest follows the literal parameter name declared in the API.
type l2ClusterAttachRequest struct {
	param.BaseParam
	Params param.AttachL2NetworkToClusterParamDetail `json:"null"`
}

func (cli *ZSClient) SubmitAttachL2NetworkToCluster(ctx context.Context, network, cluster string, params param.AttachL2NetworkToClusterParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(network, cluster); err != nil {
		return "", nil, err
	}
	request := l2ClusterAttachRequest{BaseParam: params.BaseParam, Params: params.Params}
	return cli.submitNetworkServicePost(ctx, "v1/l2-networks/"+network+"/clusters/"+cluster, request)
}

func (cli *ZSClient) SubmitDetachL2NetworkFromCluster(ctx context.Context, network, cluster string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/l2-networks", network, "clusters/"+cluster, nil)
}
