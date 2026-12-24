// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"fmt"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitCreateVmInstance submits creation and returns the API job receipt or immediate response.
func (cli *ZSClient) SubmitCreateVmInstance(ctx context.Context, params param.CreateVmInstanceParam) (string, jsonutils.JSONObject, error) {
	if err := validateTags(params.SystemTags); err != nil {
		return "", nil, err
	}
	if err := validateDisks(params.Params); err != nil {
		return "", nil, err
	}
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
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	if err := validateTags(params.SystemTags); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServiceUpdate(ctx, "v1/vm-instances", uuid, params)
}

// SubmitDestroyVmInstance submits deletion and returns the receipt or response.
func (cli *ZSClient) SubmitDestroyVmInstance(ctx context.Context, uuid string, mode param.DeleteMode) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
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
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	address := cli.getPutURL("v1/vm-instances", uuid, "actions")
	body := map[string]any{action: detail}
	receipt, headers, response, err := cli.httpPut(ctx, address, jsonMarshal(body), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitChangeVmImage returns the receipt or immediate event without polling.
func (c *ZSClient) SubmitChangeVmImage(ctx context.Context, id string, p param.ChangeVmImageParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(id, p.Params.ImageUuid); err != nil {
		return "", nil, err
	}
	location, _, event, err := c.httpPut(ctx, c.getPutURL("v1/vm-instances", id, "actions"), jsonMarshal(p), true)
	return location, event, err
}

func validateDisks(p param.CreateVmInstanceParamDetail) error {
	if len(p.DataDiskSizes) != 0 {
		return fmt.Errorf("use diskAOs instead of dataDiskSizes")
	}
	if len(p.DiskAOs) == 0 {
		return nil
	}
	if len(p.DataDiskOfferingUuids) > 0 {
		return fmt.Errorf("use only diskAOs for data disks")
	}
	roots := 0
	for _, d := range p.DiskAOs {
		if d.Boot {
			roots++
			if p.ImageUuid != nil && d.TemplateUuid != nil && *d.TemplateUuid != *p.ImageUuid {
				return fmt.Errorf("conflicting root image")
			}
			continue
		}
		count := 0
		if d.Size > 0 {
			count++
		}
		for _, id := range []*string{d.TemplateUuid, d.DiskOfferingUuid, d.SourceUuid} {
			if id != nil {
				if err := checkIDs(*id); err != nil {
					return err
				}
				count++
			}
		}
		if count != 1 || d.Size < 0 {
			return fmt.Errorf("expected one data disk source")
		}
		if d.SourceUuid != nil && (d.SourceType == nil || (*d.SourceType != "VolumeVO" && *d.SourceType != "LunVO")) {
			return fmt.Errorf("invalid source type")
		}
	}
	if roots != 1 {
		return fmt.Errorf("expected one boot disk")
	}
	return nil
}
