// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitCreatePortGroup preserves the receipt for a native port group.
func (cli *ZSClient) SubmitCreatePortGroup(ctx context.Context, params param.CreatePortGroupParam) (string, jsonutils.JSONObject, error) {
	address := cli.getPostURL("v1/l3-networks/port-group")
	receipt, headers, response, err := cli.httpPost(ctx, address, jsonMarshal(params), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitUpdatePortGroup preserves the receipt for updating a native port group.
func (cli *ZSClient) SubmitUpdatePortGroup(ctx context.Context, uuid string, params param.UpdatePortGroupParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	address := cli.getPutURL("v1/l3-networks/port-group", uuid, "actions")
	receipt, headers, response, err := cli.httpPut(ctx, address, jsonMarshal(params), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitDeletePortGroup uses permissive deletion and preserves the API receipt.
func (cli *ZSClient) SubmitDeletePortGroup(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	address := cli.getDeleteURL("v1/l3-networks/port-group", uuid, "", "deleteMode=Permissive")
	receipt, headers, response, err := cli.httpDelete(ctx, address, true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}
