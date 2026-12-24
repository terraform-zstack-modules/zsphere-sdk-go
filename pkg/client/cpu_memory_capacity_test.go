// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestCPUCapacityRequiresScope(t *testing.T) {
	c, n := mockReply(t, 200, "{}")
	if _, err := c.GetCpuMemoryCapacity(context.Background()); err == nil || n.Load() != 0 {
		t.Fatalf("implicit scope: %v, calls %d", err, n.Load())
	}
}

func TestCPUCapacityInvalidScopes(t *testing.T) {
	c, n := mockReply(t, 200, "{}")
	bad, kvm := "unknown", "KVM"
	ids := []string{"id"}
	for _, p := range []param.GetCpuMemoryCapacityParamDetail{
		{}, {ZoneUuids: []string{""}}, {ClusterUuids: []string{"a", "a"}}, {HostUuids: []string{"a&b"}},
		{ZoneUuids: ids, ClusterUuids: ids}, {All: true, HostUuids: ids}, {HypervisorType: &kvm},
		{ZoneUuids: ids, HypervisorType: &bad}, {All: true, HypervisorType: &kvm},
	} {
		if _, err := c.GetCpuMemoryCapacityWithParams(context.Background(), p); err == nil {
			t.Errorf("accepted %+v", p)
		}
	}
	if n.Load() != 0 {
		t.Fatal(n.Load())
	}
}

const capacityCounts = `"totalCpu":8,"availableCpu":0,"totalMemory":8589934592,"availableMemory":0,"managedCpuNum":4`

func capacityResponse(kind string, ids ...string) string {
	rows := []string{}
	for _, id := range ids {
		rows = append(rows, fmt.Sprintf(`{"resourceUuid":%q,%s}`, id, capacityCounts))
	}
	n := int64(len(ids))
	return fmt.Sprintf(`{"resourceType":%q,"totalCpu":%d,"availableCpu":0,"totalMemory":%d,"availableMemory":0,"managedCpuNum":%d,"capacityData":[%s]}`, kind, 8*n, 8589934592*n, 4*n, strings.Join(rows, ","))
}

func TestCPUCapacityQueries(t *testing.T) {
	type scope = param.GetCpuMemoryCapacityParamDetail
	kvm, esx := "KVM", "ESX"
	for _, x := range []struct {
		p           scope
		query, kind string
		ids         []string
	}{
		{scope{ZoneUuids: []string{"z"}}, "zoneUuids=z", "ZoneVO", []string{"z"}},
		{scope{ClusterUuids: []string{"a", "b"}, HypervisorType: &kvm}, "clusterUuids=a&clusterUuids=b&hypervisorType=KVM", "ClusterVO", []string{"b", "a"}},
		{scope{HostUuids: []string{"h"}, HypervisorType: &esx}, "hostUuids=h&hypervisorType=ESX", "HostVO", []string{"h"}},
		{scope{All: true}, "all=true", "ZoneVO", []string{"zone"}},
	} {
		t.Run(x.kind+x.query, func(t *testing.T) {
			c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != "GET" || r.URL.RequestURI() != "/zstack/v1/hosts/capacities/cpu-memory?"+x.query || r.Header.Get("Authorization") == "" {
					t.Errorf("bad request %s %s", r.Method, r.URL)
				}
				fmt.Fprint(w, capacityResponse(x.kind, x.ids...))
			})
			result, err := c.GetCpuMemoryCapacityWithParams(context.Background(), x.p)
			if err != nil || n.Load() != 1 || result.ResourceType != x.kind || result.AvailableCpu != 0 || result.TotalMemory != 8589934592*int64(len(x.ids)) || len(result.CapacityData) != len(x.ids) || result.CapacityData[0].ResourceUuid != x.ids[0] {
				t.Fatal(result, err)
			}
		})
	}
}

func TestCPUCapacityRejectsIncompleteResults(t *testing.T) {
	p := param.GetCpuMemoryCapacityParamDetail{HostUuids: []string{"a", "b"}}
	body := capacityResponse("HostVO", "a", "b")
	for _, bad := range []string{
		"{}",
		capacityResponse("ZoneVO", "a", "b"),
		capacityResponse("HostVO", "a"),
		capacityResponse("HostVO", "a", "a"),
		capacityResponse("HostVO", "a", "other"),
		strings.Replace(body, `"availableCpu":0,`, "", 1),
		strings.Replace(body, `"resourceUuid":"b","totalCpu":8`, `"resourceUuid":"b","totalCpu":null`, 1),
		strings.Replace(body, `"totalMemory":8589934592`, `"totalMemory":"invalid"`, 1),
		strings.Replace(body, `"totalCpu":16`, `"totalCpu":15`, 1),
		strings.Replace(body, "{", `{"success":false,`, 1),
		`{"resourceType":"HostVO",` + capacityCounts + `,"capacityData":null}`,
	} {
		c, _ := mockReply(t, 200, bad)
		if v, err := c.GetCpuMemoryCapacityWithParams(context.Background(), p); v != nil || !errors.Is(err, ErrUnconfirmed) {
			t.Fatal(bad, v, err)
		}
	}
	c, n := mockReply(t, 503, `{"error":{"code":"SYS.1007"}}`)
	_, err := c.GetCpuMemoryCapacityWithParams(context.Background(), p)
	var native *ManagementError
	if !errors.As(err, &native) || native.Code != "SYS.1007" || n.Load() != 1 {
		t.Fatal(err)
	}
}
