// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func (cli *ZSClient) SubmitCreateAccount(ctx context.Context, params param.CreateAccountParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/accounts", params)
}

func (cli *ZSClient) SubmitUpdateAccount(ctx context.Context, uuid string, params param.UpdateAccountParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	location := cli.getPutURL("v1/accounts", uuid, "")
	return networkServiceReceipt(cli.httpPut(ctx, location, jsonMarshal(params), true))
}

func (cli *ZSClient) SubmitDeleteAccount(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/accounts", uuid, "", url.Values{"deleteMode": {"Permissive"}})
}

func (cli *ZSClient) SubmitCreateRole(ctx context.Context, params param.CreateRoleParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/identities/roles", params)
}

func (cli *ZSClient) SubmitUpdateRole(ctx context.Context, uuid string, params param.UpdateRoleParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/identities/roles", uuid, params)
}

func (cli *ZSClient) SubmitDeleteRole(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/identities/roles", uuid, "", url.Values{"deleteMode": {"Permissive"}})
}

func (cli *ZSClient) SubmitAttachRoleToAccount(ctx context.Context, role, account string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(role, account); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServicePost(ctx, "v1/identities/accounts/"+account+"/roles/"+role, param.AttachRoleToAccountParam{})
}

func (cli *ZSClient) SubmitDetachRoleFromAccount(ctx context.Context, role, account string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(role, account); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServiceDelete(ctx, "v1/identities/accounts", account, "roles/"+role, nil)
}

// SubmitCreateAccountGroup returns the account group creation receipt.
func (cli *ZSClient) SubmitCreateAccountGroup(ctx context.Context, params param.CreateAccountGroupParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/account-groups", params)
}

// SubmitUpdateAccountGroup returns the account group metadata update receipt.
func (cli *ZSClient) SubmitUpdateAccountGroup(ctx context.Context, uuid string, params param.UpdateAccountGroupParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/account-groups", uuid, params)
}

// SubmitDeleteAccountGroup returns the account group deletion receipt.
func (cli *ZSClient) SubmitDeleteAccountGroup(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/account-groups", uuid, "", url.Values{"deleteMode": {"Permissive"}})
}
