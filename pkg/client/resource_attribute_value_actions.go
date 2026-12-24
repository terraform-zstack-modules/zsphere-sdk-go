// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/view"
)

var _ = param.BaseParam{} // avoid unused import
var _ view.MapView // avoid unused import

// DeleteResourceAttributeValue deletes ResourceAttributeValue
func (cli *ZSClient) DeleteResourceAttributeValue(ctx context.Context, uuid string, deleteMode param.DeleteMode) error {
	return missingTarget("DeleteResourceAttributeValueWithTargets")
}
// CreateResourceAttributeValue creates ResourceAttributeValue
func (cli *ZSClient) CreateResourceAttributeValue(ctx context.Context, keyUuid string, params param.CreateResourceAttributeValueParam) (*view.CreateResourceAttributeResultView, error) {
	return singleResult(cli.CreateResourceAttributeValueList(ctx, keyUuid, params))
}
// QueryResourceAttributeValue queries ResourceAttributeValue list
func (cli *ZSClient) QueryResourceAttributeValue(ctx context.Context, params *param.QueryParam) ([]view.ResourceAttributeValueInventoryView, error) {
	var resp []view.ResourceAttributeValueInventoryView
	return resp, cli.List(ctx, "v1/resource-attributes", params, &resp)
}

// PageResourceAttributeValue Pagination
func (cli *ZSClient) PageResourceAttributeValue(ctx context.Context, params *param.QueryParam) ([]view.ResourceAttributeValueInventoryView, int, error) {
	var resourceAttributeValues []view.ResourceAttributeValueInventoryView
	total, err := cli.Page(ctx, "v1/resource-attributes", params, &resourceAttributeValues)
	return resourceAttributeValues, total, err
}
