// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/view"
)

var _ = param.BaseParam{} // avoid unused import
var _ view.MapView // avoid unused import

// GetVmDns gets VmDns by uuid
func (cli *ZSClient) GetVmDns(ctx context.Context, uuid string) (*view.VmDnsInventoryView, error) {
	return singleResult(cli.GetVmDnsList(ctx, uuid))
}
// SetVmDns operates on VmDns
func (cli *ZSClient) SetVmDns(ctx context.Context, vmInstanceUuid string, params param.SetVmDnsParam) (*view.VmDnsInventoryView, error) {
	return singleResult(cli.SetVmDnsList(ctx, vmInstanceUuid, params))
}
