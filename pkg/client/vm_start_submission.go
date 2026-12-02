// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitStartVmInstance submits one start request. A nonempty location is an
// API job receipt. Otherwise the returned response describes the immediate
// outcome. Wait can be used separately to observe a received API job.
func (cli *ZSClient) SubmitStartVmInstance(ctx context.Context, uuid string, params param.StartVmInstanceParam) (string, jsonutils.JSONObject, error) {
	address := cli.getPutURL("v1/vm-instances", uuid, "actions")
	body := map[string]interface{}{"startVmInstance": params.Params}
	location, headers, response, err := cli.httpPut(ctx, address, jsonMarshal(body), true)
	if err == nil && location == "" {
		location = headers.Get("Location")
	}
	return location, response, err
}
