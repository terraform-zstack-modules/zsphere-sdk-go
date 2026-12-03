// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitCreateVmInstance submits creation and returns the API job receipt or immediate response.
func (cli *ZSClient) SubmitCreateVmInstance(ctx context.Context, params param.CreateVmInstanceParam) (string, jsonutils.JSONObject, error) {
	address := cli.getPostURL("v1/vm-instances")
	receipt, headers, response, err := cli.httpPost(ctx, address, jsonMarshal(params), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitStopVmInstance submits a stop and returns the API job receipt or the immediate response.
func (cli *ZSClient) SubmitStopVmInstance(ctx context.Context, uuid string, params param.StopVmInstanceParam) (string, jsonutils.JSONObject, error) {
	return cli.submitVmLifecycle(ctx, uuid, "stopVmInstance", params.Params)
}

// SubmitRebootVmInstance submits a reboot and returns the API job receipt or the immediate response.
func (cli *ZSClient) SubmitRebootVmInstance(ctx context.Context, uuid string, params param.RebootVmInstanceParam) (string, jsonutils.JSONObject, error) {
	return cli.submitVmLifecycle(ctx, uuid, "rebootVmInstance", params.Params)
}

// SubmitPauseVmInstance submits a pause and returns the API job receipt or the immediate response.
func (cli *ZSClient) SubmitPauseVmInstance(ctx context.Context, uuid string, params param.PauseVmInstanceParam) (string, jsonutils.JSONObject, error) {
	return cli.submitVmLifecycle(ctx, uuid, "pauseVmInstance", params.Params)
}

// SubmitResumeVmInstance submits a resume and returns the API job receipt or the immediate response.
func (cli *ZSClient) SubmitResumeVmInstance(ctx context.Context, uuid string, params param.ResumeVmInstanceParam) (string, jsonutils.JSONObject, error) {
	return cli.submitVmLifecycle(ctx, uuid, "resumeVmInstance", params.Params)
}

// SubmitRecoverVmInstance submits recovery of a destroyed VM and returns the receipt or response.
func (cli *ZSClient) SubmitRecoverVmInstance(ctx context.Context, uuid string, params param.RecoverVmInstanceParam) (string, jsonutils.JSONObject, error) {
	return cli.submitVmLifecycle(ctx, uuid, "recoverVmInstance", params.Params)
}

// SubmitUpdateVmInstance submits an update and returns the receipt or response.
func (cli *ZSClient) SubmitUpdateVmInstance(ctx context.Context, uuid string, params param.UpdateVmInstanceParam) (string, jsonutils.JSONObject, error) {
	// Serialize the detail before wrapping it so omitted fields remain absent
	// while a non-nil pointer to an empty string or zero is retained.
	return cli.submitVmLifecycle(ctx, uuid, "updateVmInstance", jsonMarshal(params.Params))
}

// SubmitDestroyVmInstance submits deletion and returns the receipt or response.
func (cli *ZSClient) SubmitDestroyVmInstance(ctx context.Context, uuid string, mode param.DeleteMode) (string, jsonutils.JSONObject, error) {
	address := cli.getDeleteURL("v1/vm-instances", uuid, "", "deleteMode="+string(mode))
	receipt, headers, response, err := cli.httpDelete(ctx, address, true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitExpungeVmInstance submits expunging and returns the receipt or response.
func (cli *ZSClient) SubmitExpungeVmInstance(ctx context.Context, uuid string, params param.ExpungeVmInstanceParam) (string, jsonutils.JSONObject, error) {
	return cli.submitVmLifecycle(ctx, uuid, "expungeVmInstance", params.Params)
}

func (cli *ZSClient) submitVmLifecycle(ctx context.Context, uuid, action string, detail any) (string, jsonutils.JSONObject, error) {
	address := cli.getPutURL("v1/vm-instances", uuid, "actions")
	body := map[string]any{action: detail}
	receipt, headers, response, err := cli.httpPut(ctx, address, jsonMarshal(body), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}
