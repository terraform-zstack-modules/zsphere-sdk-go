// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"fmt"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitAttachL3NetworkToVm attaches an L3 network and preserves the API job receipt.
func (cli *ZSClient) SubmitAttachL3NetworkToVm(ctx context.Context, vmUUID, l3UUID string, params param.AttachL3NetworkToVmParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(vmUUID, l3UUID); err != nil {
		return "", nil, err
	}
	address := cli.getPostURL(fmt.Sprintf("v1/vm-instances/%s/l3-networks/%s", vmUUID, l3UUID))
	receipt, headers, response, err := cli.httpPost(ctx, address, jsonMarshal(params), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitDetachL3NetworkFromVm follows the server default, which may delete
// the NIC and return its IP. Use SubmitDetachVmNic to request retention.
func (cli *ZSClient) SubmitDetachL3NetworkFromVm(ctx context.Context, nicUUID string, mode param.DeleteMode) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(nicUUID); err != nil {
		return "", nil, err
	}
	address := cli.getDeleteURL("v1/vm-instances/nics", nicUUID, "", deleteModeQuery(mode))
	receipt, headers, response, err := cli.httpDelete(ctx, address, true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}
