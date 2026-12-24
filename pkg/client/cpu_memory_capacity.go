// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"errors"
	"net/http"
	"net/url"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/view"
)

// GetCpuMemoryCapacityWithParams queries one dimension or explicitly all zones.
// A requested resource without an eligible host may be omitted by the server.
// In that case the result is unconfirmed, not a zero-capacity measurement.
func (c *ZSClient) GetCpuMemoryCapacityWithParams(ctx context.Context, p param.GetCpuMemoryCapacityParamDetail) (*view.GetCpuMemoryCapacityView, error) {
	q := url.Values{}
	kind := ""
	wanted := map[string]bool{}
	for _, scope := range []struct {
		key, kind string
		ids       []string
	}{
		{"zoneUuids", "ZoneVO", p.ZoneUuids},
		{"clusterUuids", "ClusterVO", p.ClusterUuids},
		{"hostUuids", "HostVO", p.HostUuids},
	} {
		if len(scope.ids) == 0 {
			continue
		}
		if kind != "" || p.All {
			return nil, errors.New("choose exactly one capacity scope")
		}
		kind = scope.kind
		for _, id := range scope.ids {
			if checkIDs(id) != nil || wanted[id] {
				return nil, errors.New("invalid or duplicate capacity identifier")
			}
			wanted[id] = true
			q.Add(scope.key, id)
		}
	}
	if p.All {
		// The management server clears hypervisorType when it expands all zones.
		if p.HypervisorType != nil {
			return nil, errors.New("all zones cannot be filtered by hypervisor")
		}
		kind = "ZoneVO"
		q.Set("all", "true")
	}
	if kind == "" {
		return nil, errors.New("missing CPU and memory capacity scope")
	}
	if h := p.HypervisorType; h != nil {
		if *h != "KVM" && *h != "ESX" {
			return nil, errors.New("unsupported hypervisor type")
		}
		q.Set("hypervisorType", *h)
	}
	address := c.getListURL("v1/hosts/capacities/cpu-memory", q)
	status, _, event, err := c.exchange(ctx, http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	var result view.GetCpuMemoryCapacityView
	if status != http.StatusOK || decodeEvent(event, "", &result) != nil || result.ResourceType != kind || !capacityFieldsPresent(event) {
		return nil, ErrUnconfirmed
	}
	if event.Contains("success") && !result.Success {
		return nil, ErrUnconfirmed
	}
	rows, err := event.GetArray("capacityData")
	if err != nil || len(rows) != len(result.CapacityData) || (!p.All && len(rows) != len(wanted)) {
		return nil, ErrUnconfirmed
	}
	var sum view.CpuMemoryCapacityDataView
	seen := map[string]bool{}
	for i, row := range result.CapacityData {
		id := row.ResourceUuid
		if checkIDs(id) != nil || seen[id] || (!p.All && !wanted[id]) || !capacityFieldsPresent(rows[i]) {
			return nil, ErrUnconfirmed
		}
		seen[id] = true
		sum.TotalCpu += row.TotalCpu
		sum.AvailableCpu += row.AvailableCpu
		sum.TotalMemory += row.TotalMemory
		sum.AvailableMemory += row.AvailableMemory
		sum.ManagedCpuNum += row.ManagedCpuNum
	}
	if sum.TotalCpu != result.TotalCpu || sum.AvailableCpu != result.AvailableCpu ||
		sum.TotalMemory != result.TotalMemory || sum.AvailableMemory != result.AvailableMemory ||
		sum.ManagedCpuNum != result.ManagedCpuNum {
		return nil, ErrUnconfirmed
	}
	return &result, nil
}

// The public view uses integers. Check presence before accepting a zero value.
func capacityFieldsPresent(obj jsonutils.JSONObject) bool {
	for _, key := range []string{"totalCpu", "availableCpu", "totalMemory", "availableMemory", "managedCpuNum"} {
		v, err := obj.Get(key)
		if err != nil || v == nil || v.String() == "null" {
			return false
		}
	}
	return true
}
