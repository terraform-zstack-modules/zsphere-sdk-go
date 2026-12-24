// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/view"
)

var _ = param.BaseParam{} // avoid unused import
var _ view.MapView // avoid unused import

// DeleteBilling deletes Billing
func (cli *ZSClient) DeleteBilling(ctx context.Context, uuid string, deleteMode param.DeleteMode) error {
	return missingTarget("DeleteBillingWithTargets")
}
