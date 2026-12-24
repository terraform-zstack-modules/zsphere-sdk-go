// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func (cli *ZSClient) SubmitCreateSecurityGroup(ctx context.Context, params param.CreateSecurityGroupParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/security-groups", params)
}

func (cli *ZSClient) SubmitUpdateSecurityGroup(ctx context.Context, uuid string, params param.UpdateSecurityGroupParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/security-groups", uuid, params)
}

// SubmitDeleteSecurityGroup requests native deletion without a reference check.
// Use SubmitDeleteUnusedSecurityGroup when references must prevent removal.
func (cli *ZSClient) SubmitDeleteSecurityGroup(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServiceDelete(ctx, "v1/security-groups", uuid, "", url.Values{"deleteMode": {"Permissive"}})
}

func (cli *ZSClient) SubmitAttachSecurityGroupToL3Network(ctx context.Context, group, network string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(group, network); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServicePost(ctx, "v1/security-groups/"+group+"/l3-networks/"+network, param.AttachSecurityGroupToL3NetworkParam{})
}

func (cli *ZSClient) SubmitDetachSecurityGroupFromL3Network(ctx context.Context, group, network string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(group, network); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServiceDelete(ctx, "v1/security-groups", group, "l3-networks/"+network, nil)
}

func (cli *ZSClient) SubmitAddVmNicToSecurityGroup(ctx context.Context, group, nic string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(group, nic); err != nil {
		return "", nil, err
	}
	params := param.AddVmNicToSecurityGroupParam{Params: param.AddVmNicToSecurityGroupParamDetail{VmNicUuids: []string{nic}}}
	return cli.submitNetworkServicePost(ctx, "v1/security-groups/"+group+"/vm-instances/nics", params)
}

func (cli *ZSClient) SubmitRemoveVmNicFromSecurityGroup(ctx context.Context, group, nic string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(group, nic); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServiceDelete(ctx, "v1/security-groups", group, "vm-instances/nics", url.Values{"vmNicUuids": {nic}})
}

func (cli *ZSClient) SubmitAddSecurityGroupRule(ctx context.Context, group string, params param.AddSecurityGroupRuleParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(group); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServicePost(ctx, "v1/security-groups/"+group+"/rules", params)
}

func (cli *ZSClient) SubmitDeleteSecurityGroupRule(ctx context.Context, rule string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(rule); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServiceDelete(ctx, "v1/security-groups/rules", "", "", url.Values{"ruleUuids": {rule}})
}

// SubmitCreateVip accepts the optional IP family supported by the management API.
func (cli *ZSClient) SubmitCreateVip(ctx context.Context, params param.CreateVipParam, ipVersion *int) (string, jsonutils.JSONObject, error) {
	request := struct {
		param.BaseParam
		Params struct {
			param.CreateVipParamDetail
			IpVersion *int `json:"ipVersion,omitempty"`
		} `json:"params"`
	}{BaseParam: params.BaseParam}
	request.Params.CreateVipParamDetail = params.Params
	request.Params.IpVersion = ipVersion
	return cli.submitNetworkServicePost(ctx, "v1/vips", request)
}

func (cli *ZSClient) SubmitUpdateVip(ctx context.Context, uuid string, params param.UpdateVipParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/vips", uuid, params)
}

func (cli *ZSClient) SubmitDeleteVip(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/vips", uuid, "", url.Values{"deleteMode": {"Permissive"}})
}

func (cli *ZSClient) SubmitCreateEip(ctx context.Context, params param.CreateEipParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/eips", params)
}

func (cli *ZSClient) SubmitUpdateEip(ctx context.Context, uuid string, params param.UpdateEipParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceUpdate(ctx, "v1/eips", uuid, params)
}

func (cli *ZSClient) SubmitDeleteEip(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/eips", uuid, "", url.Values{"deleteMode": {"Permissive"}})
}

func (cli *ZSClient) SubmitAttachEip(ctx context.Context, eip, nic string, params param.AttachEipParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(eip, nic); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServicePost(ctx, "v1/eips/"+eip+"/vm-instances/nics/"+nic, params)
}

func (cli *ZSClient) SubmitDetachEip(ctx context.Context, eip string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/eips", eip, "vm-instances/nics", nil)
}

func (cli *ZSClient) SubmitCreatePortForwardingRule(ctx context.Context, params param.CreatePortForwardingRuleParam) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServicePost(ctx, "v1/port-forwarding", params)
}

func (cli *ZSClient) SubmitDeletePortForwardingRule(ctx context.Context, rule string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/port-forwarding", rule, "", url.Values{"deleteMode": {"Permissive"}})
}

func (cli *ZSClient) SubmitAttachPortForwardingRule(ctx context.Context, rule, nic string, params param.AttachPortForwardingRuleParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(rule, nic); err != nil {
		return "", nil, err
	}
	return cli.submitNetworkServicePost(ctx, "v1/port-forwarding/"+rule+"/vm-instances/nics/"+nic, params)
}

func (cli *ZSClient) SubmitDetachPortForwardingRule(ctx context.Context, rule string) (string, jsonutils.JSONObject, error) {
	return cli.submitNetworkServiceDelete(ctx, "v1/port-forwarding", rule, "vm-instances/nics", nil)
}

func (cli *ZSClient) submitNetworkServicePost(ctx context.Context, resource string, params any) (string, jsonutils.JSONObject, error) {
	return networkServiceReceipt(cli.httpPost(ctx, cli.getPostURL(resource), jsonMarshal(params), true))
}

func (cli *ZSClient) submitNetworkServiceUpdate(ctx context.Context, resource, uuid string, params any) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	return networkServiceReceipt(cli.httpPut(ctx, cli.getPutURL(resource, uuid, "actions"), jsonMarshal(params), true))
}

func (cli *ZSClient) submitNetworkServiceDelete(ctx context.Context, resource, uuid, spec string, query url.Values) (string, jsonutils.JSONObject, error) {
	if resource == "v1/security-groups/rules" {
		if err := checkIDs(query.Get("ruleUuids")); err != nil {
			return "", nil, err
		}
	} else if err := checkIDs(uuid); err != nil {
		return "", nil, err
	}
	return networkServiceReceipt(cli.httpDelete(ctx, cli.getDeleteURL(resource, uuid, spec, query.Encode()), true))
}

func networkServiceReceipt(location string, headers http.Header, response jsonutils.JSONObject, err error) (string, jsonutils.JSONObject, error) {
	if err == nil && location == "" {
		location = headers.Get("Location")
	}
	return location, response, err
}

// SubmitCreateVmNic returns the receipt or immediate event without polling.
func (c *ZSClient) SubmitCreateVmNic(ctx context.Context, p param.CreateVmNicParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(p.Params.L3NetworkUuid); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServicePost(ctx, "v1/nics", p)
}

// SubmitSetVmNicSecurityGroup returns the receipt or immediate event without polling.
func (c *ZSClient) SubmitSetVmNicSecurityGroup(ctx context.Context, id string, p param.SetVmNicSecurityGroupParam) (string, jsonutils.JSONObject, error) {
	return c.writeMembership(ctx, id, p, true)
}

// SubmitChangeSecurityGroupRuleState returns the receipt or immediate event without polling.
func (c *ZSClient) SubmitChangeSecurityGroupRuleState(ctx context.Context, id string, p param.ChangeSecurityGroupRuleStateParam) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(id); err != nil {
		return "", nil, err
	}
	if len(p.Params.RuleUuids) == 0 || checkIDs(p.Params.RuleUuids...) != nil || (p.Params.State != "Enabled" && p.Params.State != "Disabled") {
		return "", nil, fmt.Errorf("invalid group rule state or IDs")
	}
	location, _, event, err := c.httpPut(ctx, c.getPutURL("v1/security-groups", id, "rules/state/actions"), jsonMarshal(p), true)
	return location, event, err
}

func (c *ZSClient) writeMembership(ctx context.Context, nic string, p param.SetVmNicSecurityGroupParam, async bool) (string, jsonutils.JSONObject, error) {
	if err := validateMembership(nic, p); err != nil {
		return "", nil, err
	}
	// The generic SDK marshaler drops empty slices. Preserve an explicit refs: [].
	raw, err := json.Marshal(p)
	if err != nil {
		return "", nil, err
	}
	body, err := jsonutils.Parse(raw)
	if err != nil {
		return "", nil, err
	}
	location, _, event, err := c.httpPut(ctx, c.getPutURL("v1/security-groups/nics", nic, "actions"), body, async)
	return location, event, err
}
