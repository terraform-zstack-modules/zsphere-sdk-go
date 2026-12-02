// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"fmt"
	"net/netip"
	"net/url"
	"regexp"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

var networkSettingUUID = regexp.MustCompile(`(?i)^(?:[a-f0-9]{32}|[a-f0-9]{8}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{4}-[a-f0-9]{12})$`)

// SubmitAddDnsToL3Network preserves the API receipt for adding a DNS server.
func (cli *ZSClient) SubmitAddDnsToL3Network(ctx context.Context, uuid string, params param.AddDnsToL3NetworkParam) (string, jsonutils.JSONObject, error) {
	return cli.submitL3SettingPost(ctx, uuid, "dns", params)
}

// SubmitAddHostRouteToL3Network preserves the API receipt for adding a route.
func (cli *ZSClient) SubmitAddHostRouteToL3Network(ctx context.Context, uuid string, params param.AddHostRouteToL3NetworkParam) (string, jsonutils.JSONObject, error) {
	return cli.submitL3SettingPost(ctx, uuid, "hostroute", params)
}

// SubmitAddIpRange preserves the API receipt for one IPv4 interval.
func (cli *ZSClient) SubmitAddIpRange(ctx context.Context, uuid string, params param.AddIpRangeParam) (string, jsonutils.JSONObject, error) {
	return cli.submitL3SettingPost(ctx, uuid, "ip-ranges", params)
}

// SubmitAddIpRangeByNetworkCidr preserves the receipt and all created intervals.
func (cli *ZSClient) SubmitAddIpRangeByNetworkCidr(ctx context.Context, uuid string, params param.AddIpRangeByNetworkCidrParam) (string, jsonutils.JSONObject, error) {
	return cli.submitL3SettingPost(ctx, uuid, "ip-ranges/by-cidr", params)
}

// SubmitAddIpv6Range preserves the API receipt for one IPv6 interval.
func (cli *ZSClient) SubmitAddIpv6Range(ctx context.Context, uuid string, params param.AddIpv6RangeParam) (string, jsonutils.JSONObject, error) {
	return cli.submitL3SettingPost(ctx, uuid, "ipv6-ranges", params)
}

// SubmitAddIpv6RangeByNetworkCidr preserves the IPv6 CIDR creation receipt.
func (cli *ZSClient) SubmitAddIpv6RangeByNetworkCidr(ctx context.Context, uuid string, params param.AddIpv6RangeByNetworkCidrParam) (string, jsonutils.JSONObject, error) {
	return cli.submitL3SettingPost(ctx, uuid, "ipv6-ranges/by-cidr", params)
}

// SubmitDeleteIpRange uses permissive deletion on the range itself.
func (cli *ZSClient) SubmitDeleteIpRange(ctx context.Context, uuid string) (string, jsonutils.JSONObject, error) {
	if !networkSettingUUID.MatchString(uuid) {
		return "", nil, fmt.Errorf("an IP range UUID is required")
	}
	address := cli.getDeleteURL("v1/l3-networks/ip-ranges", uuid, "", "deleteMode=Permissive")
	receipt, headers, response, err := cli.httpDelete(ctx, address, true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

// SubmitRemoveDnsFromL3Network preserves the API receipt for removing a DNS server.
func (cli *ZSClient) SubmitRemoveDnsFromL3Network(ctx context.Context, uuid, dns string) (string, jsonutils.JSONObject, error) {
	if address, err := netip.ParseAddr(dns); err != nil || address.Zone() != "" {
		return "", nil, fmt.Errorf("a DNS address is required")
	}
	return cli.submitL3SettingDelete(ctx, uuid, "dns/"+url.PathEscape(dns), "")
}

// SubmitRemoveHostRouteFromL3Network removes an exact route prefix and preserves the API receipt.
func (cli *ZSClient) SubmitRemoveHostRouteFromL3Network(ctx context.Context, uuid, prefix string) (string, jsonutils.JSONObject, error) {
	query, err := hostRouteQuery(prefix)
	if err != nil {
		return "", nil, err
	}
	return cli.submitL3SettingDelete(ctx, uuid, "hostroute", query)
}

// RemoveHostRouteFromL3NetworkByPrefix waits for removal of the specified route.
func (cli *ZSClient) RemoveHostRouteFromL3NetworkByPrefix(ctx context.Context, uuid, prefix string) error {
	if !networkSettingUUID.MatchString(uuid) {
		return fmt.Errorf("an L3 network UUID is required")
	}
	query, err := hostRouteQuery(prefix)
	if err != nil {
		return err
	}
	return cli.DeleteWithSpec(ctx, "v1/l3-networks", uuid, "hostroute", query, nil)
}

func hostRouteQuery(prefix string) (string, error) {
	network, err := netip.ParsePrefix(prefix)
	if err != nil || !network.Addr().Is4() {
		return "", fmt.Errorf("a valid IPv4 host route prefix is required")
	}
	return url.Values{"prefix": {prefix}}.Encode(), nil
}

func (cli *ZSClient) submitL3SettingPost(ctx context.Context, uuid, setting string, params any) (string, jsonutils.JSONObject, error) {
	if !networkSettingUUID.MatchString(uuid) {
		return "", nil, fmt.Errorf("an L3 network UUID is required")
	}
	address := cli.getPostURL("v1/l3-networks/" + uuid + "/" + setting)
	receipt, headers, response, err := cli.httpPost(ctx, address, jsonMarshal(params), true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}

func (cli *ZSClient) submitL3SettingDelete(ctx context.Context, uuid, setting, query string) (string, jsonutils.JSONObject, error) {
	if !networkSettingUUID.MatchString(uuid) {
		return "", nil, fmt.Errorf("an L3 network UUID is required")
	}
	address := cli.getDeleteURL("v1/l3-networks", uuid, setting, query)
	receipt, headers, response, err := cli.httpDelete(ctx, address, true)
	if err == nil && receipt == "" {
		receipt = headers.Get("Location")
	}
	return receipt, response, err
}
