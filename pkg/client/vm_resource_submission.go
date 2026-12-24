// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/url"
	"strings"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// SubmitDetachVmNic requests detachment without releasing the NIC or its IP.
// Detachment can remove security group memberships. Capture their order
// before detaching and reconcile explicitly after reattachment.
// Use only with servers supporting releaseVmNicAfterDetachVmNic. Verify the
// NIC by UUID after completion. Never retry via SubmitDetachL3NetworkFromVm.
func (c *ZSClient) SubmitDetachVmNic(ctx context.Context, nicUUID string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(nicUUID); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServiceDelete(ctx, "v1/vm-instances/nics", nicUUID, "", url.Values{
		"systemTags": {"releaseVmNicAfterDetachVmNic::false"},
	})
}

// SubmitAttachVmNicToVm attaches an existing NIC and returns the receipt or immediate event.
func (c *ZSClient) SubmitAttachVmNicToVm(ctx context.Context, vmUUID, nicUUID string, p param.AttachVmNicToVmParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(vmUUID, nicUUID); err != nil {
		return "", nil, err
	}
	// The generic SDK marshaler drops the empty params object.
	raw, err := json.Marshal(p)
	if err != nil {
		return "", nil, err
	}
	body, err := jsonutils.Parse(raw)
	if err != nil {
		return "", nil, err
	}
	// The server's APIAttachVmNicToVmMsg spells this path segment "nices".
	return networkServiceReceipt(c.httpPost(ctx, c.getPostURL("v1/vm-instances/"+vmUUID+"/nices/"+nicUUID), body, true))
}

// SubmitDeleteVmNic deletes a NIC, unlike SubmitDetachVmNic which requests retention.
func (c *ZSClient) SubmitDeleteVmNic(ctx context.Context, nicUUID string, mode param.DeleteMode) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(nicUUID); err != nil {
		return "", nil, err
	}
	if mode != param.DeleteModePermissive && mode != param.DeleteModeEnforcing {
		return "", nil, errors.New("invalid NIC deletion mode")
	}
	return c.submitNetworkServiceDelete(ctx, "v1/nics", nicUUID, "", url.Values{"deleteMode": {string(mode)}})
}

// SubmitChangeVmPassword submits a guest password change without waiting for completion.
func (c *ZSClient) SubmitChangeVmPassword(ctx context.Context, vmUUID string, p param.ChangeVmPasswordParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(vmUUID); err != nil {
		return "", nil, err
	}
	if strings.TrimSpace(p.Params.Account) == "" || p.Params.Password == "" {
		return "", nil, errors.New("guest account and password are required")
	}
	return c.submitNetworkServiceUpdate(ctx, "v1/vm-instances", vmUUID, p)
}

// SubmitChangeInstanceOffering submits a VM offering change and preserves its job receipt.
func (c *ZSClient) SubmitChangeInstanceOffering(ctx context.Context, vmUUID string, p param.ChangeInstanceOfferingParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(vmUUID, p.Params.InstanceOfferingUuid); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServiceUpdate(ctx, "v1/vm-instances", vmUUID, p)
}
