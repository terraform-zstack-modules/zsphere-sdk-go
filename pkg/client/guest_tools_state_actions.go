// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/errors"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/view"
)

var _ = param.BaseParam{} // avoid unused import
var _ view.MapView        // avoid unused import

// QueryGuestToolsState queries GuestToolsState list
func (cli *ZSClient) QueryGuestToolsState(ctx context.Context, params *param.QueryParam) ([]view.GuestToolsStateInventoryView, error) {
	var resp []view.GuestToolsStateInventoryView
	return resp, cli.List(ctx, "v1/guesttools", params, &resp)
}

// GetGuestToolsState looks up exactly one record by VM UUID, not a state record ID.
func (cli *ZSClient) GetGuestToolsState(ctx context.Context, uuid string) (*view.GuestToolsStateInventoryView, error) {
	if err := checkIDs(uuid); err != nil {
		return nil, err
	}
	q := param.NewQueryParam()
	q.AddQ("vmInstanceUuid=" + uuid)
	rows, err := cli.QueryGuestToolsState(ctx, &q)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.ErrNotFound
	}
	if len(rows) > 1 {
		return nil, errors.ErrDuplicateId
	}
	if rows[0].VmInstanceUuid != uuid {
		return nil, ErrUnconfirmed
	}
	return &rows[0], nil
}

// PageGuestToolsState Pagination
func (cli *ZSClient) PageGuestToolsState(ctx context.Context, params *param.QueryParam) ([]view.GuestToolsStateInventoryView, int, error) {
	var guestToolsStates []view.GuestToolsStateInventoryView
	total, err := cli.Page(ctx, "v1/guesttools", params, &guestToolsStates)
	return guestToolsStates, total, err
}

// UpdateGuestToolsState updates GuestToolsState
func (cli *ZSClient) UpdateGuestToolsState(ctx context.Context, vmInstanceUuid string, params param.UpdateGuestToolsStateParam) (*view.GuestToolsStateInventoryView, error) {
	resp := view.GuestToolsStateInventoryView{}
	if err := cli.PutWithSpec(ctx, "v1/vm-instances", vmInstanceUuid, "guesttools-state", "inventory", map[string]interface{}{
		"updateGuestToolsState": params.Params,
	}, &resp); err != nil {
		return nil, err
	}
	return &resp, nil
}
