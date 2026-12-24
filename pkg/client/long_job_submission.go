// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitResumeLongJob preserves the API job receipt when resuming a long job.
func (cli *ZSClient) SubmitResumeLongJob(ctx context.Context, uuid string, params param.ResumeLongJobParam) (string, jsonutils.JSONObject, error) {
	return cli.submitLongJobAction(ctx, uuid, "resumeLongJob", params.Params)
}

// SubmitCleanLongJob preserves the API job receipt when cleaning a canceling job.
func (cli *ZSClient) SubmitCleanLongJob(ctx context.Context, uuid string, params param.CleanLongJobParam) (string, jsonutils.JSONObject, error) {
	return cli.submitLongJobAction(ctx, uuid, "cleanLongJob", params.Params)
}

func (cli *ZSClient) submitLongJobAction(ctx context.Context, uuid, action string, detail any) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	address := cli.getPutURL("v1/longjobs", uuid, "actions")
	receipt, headers, response, err := cli.httpPut(ctx, address, jsonMarshal(map[string]any{action: detail}), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}
