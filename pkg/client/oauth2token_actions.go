// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/view"
)

var _ = param.BaseParam{} // avoid unused import
var _ view.MapView // avoid unused import

// GetOAuth2Token gets OAuth2Token by uuid
func (cli *ZSClient) GetOAuth2Token(ctx context.Context) (*view.OAuth2TokenInventoryView, error) {
	return readAction[view.OAuth2TokenInventoryView](ctx, cli, "v1/get/oauth2/token","","inventory",nil)
}
