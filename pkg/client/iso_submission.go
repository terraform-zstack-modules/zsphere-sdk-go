// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitAttachIsoToVmInstance inserts an ISO into a specific drive and returns its API receipt.
func (cli *ZSClient) SubmitAttachIsoToVmInstance(ctx context.Context, vmUUID, isoUUID, driveUUID string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(vmUUID, isoUUID, driveUUID); err != nil {
		return "", nil, err
	}
	body := param.BaseParam{SystemTags: []string{"cdromUuid::" + driveUUID}}
	path := "v1/vm-instances/" + vmUUID + "/iso/" + isoUUID
	return cli.submitVolumePost(ctx, path, body)
}

// SubmitDetachIsoFromVmInstance ejects the identified ISO using the VM media route.
func (cli *ZSClient) SubmitDetachIsoFromVmInstance(ctx context.Context, vmUUID, isoUUID string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(vmUUID, isoUUID); err != nil {
		return "", nil, err
	}
	query := url.Values{"isoUuid": {isoUUID}}
	address := cli.getDeleteURL("v1/vm-instances", vmUUID, "iso", query.Encode())
	receipt, headers, response, err := cli.httpDelete(ctx, address, true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}
