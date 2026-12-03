// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"errors"
	"regexp"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

var globalConfigSegment = regexp.MustCompile(`^[A-Za-z0-9_][A-Za-z0-9_.-]*$`)

func (cli *ZSClient) SubmitUpdateGlobalConfig(ctx context.Context, category, name string, params param.UpdateGlobalConfigParam) (string, jsonutils.JSONObject, error) {
	if !globalConfigSegment.MatchString(category) || !globalConfigSegment.MatchString(name) {
		return "", nil, errors.New("invalid global configuration key")
	}
	endpoint := cli.getPutURL("v1/global-configurations", category, name+"/actions")
	return networkServiceReceipt(cli.httpPut(ctx, endpoint, jsonMarshal(params), true))
}
