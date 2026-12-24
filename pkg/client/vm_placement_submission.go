// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitCloneVmInstance preserves the asynchronous receipt and the per-clone result envelope.
func (cli *ZSClient) SubmitCloneVmInstance(ctx context.Context, uuid string, params param.CloneVmInstanceParam) (string, jsonutils.JSONObject, error) {
	return cli.submitVmLifecycle(ctx, uuid, "cloneVmInstance", cloneVmInstanceRequest(params.Params))
}

func cloneVmInstanceRequest(params param.CloneVmInstanceParamDetail) *jsonutils.JSONDict {
	detail := jsonMarshal(params).(*jsonutils.JSONDict)
	if params.VmCustomSpecification == (param.VmCustomSpecificationStructParam{}) {
		// ZSVirt requires Guest Tools whenever a customization object is present.
		detail.Remove("vmCustomSpecification")
	}
	return detail
}

// SubmitMigrateVm preserves the API job receipt for host migration.
func (cli *ZSClient) SubmitMigrateVm(ctx context.Context, uuid string, params param.MigrateVmParam) (string, jsonutils.JSONObject, error) {
	return cli.submitVmLifecycle(ctx, uuid, "migrateVm", params.Params)
}

// SubmitPrimaryStorageMigrateVm preserves the API job receipt for storage migration.
func (cli *ZSClient) SubmitPrimaryStorageMigrateVm(ctx context.Context, uuid string, params param.PrimaryStorageMigrateVmParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid, params.Params.DstPrimaryStorageUuid); err != nil {
		return "", nil, err
	}
	// Ceph pool selection lives in the top-level systemTags, outside the action.
	address := cli.getPutURL("v1/vm-instances", uuid, "actions")
	location, _, event, err := cli.httpPut(ctx, address, jsonMarshal(params), true)
	return location, event, err
}
