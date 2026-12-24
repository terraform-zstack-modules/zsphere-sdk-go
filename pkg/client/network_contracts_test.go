package client

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestExplicitIPCapacity(t *testing.T) {
	ctx := context.Background()
	type scope = param.IPCapacityScope
	ids := []string{"A", "B"}
	c, n := mockReply(t, 200, "{}")
	if _, e := c.GetIpAddressCapacity(ctx); e == nil {
		t.Fatal("R3 implicit scope")
	}
	for _, s := range []scope{{}, {ZoneUUIDs: []string{""}}, {All: true, L3NetworkUUIDs: ids}, {IPRangeUUIDs: ids, ZoneUUIDs: ids}, {ZoneUUIDs: []string{"A", "A"}}} {
		if _, e := c.GetIPCapacity(ctx, s); e == nil {
			t.Error(s)
		}
	}
	if n.Load() != 0 {
		t.Fatal("invalid capacity request")
	}
	for _, tc := range []struct {
		s           scope
		query, kind string
	}{
		{scope{L3NetworkUUIDs: ids}, "l3NetworkUuids=A&l3NetworkUuids=B", "L3NetworkVO"},
		{scope{IPRangeUUIDs: ids}, "ipRangeUuids=A&ipRangeUuids=B", "IpRangeVO"},
		{scope{ZoneUUIDs: ids}, "zoneUuids=A&zoneUuids=B", "ZoneVO"},
		{scope{All: true}, "all=true", "ZoneVO"},
	} {
		c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.URL.RequestURI() != "/zstack/v1/ip-capacity?"+tc.query {
				t.Error(r.URL)
			}
			fmt.Fprintf(w, `{"resourceType":%q,"totalCapacity":8,"availableCapacity":0,"capacityData":[{"resourceUuid":"B","totalCapacity":8,"availableCapacity":0},{"resourceUuid":"A","totalCapacity":0,"availableCapacity":0}]}`, tc.kind)
		})
		got, e := c.GetIPCapacity(ctx, tc.s)
		if e != nil || n.Load() != 1 || got.CapacityData[0].ResourceUUID != "B" || *got.AvailableCapacity != 0 || got.IPv4TotalCapacity != nil {
			t.Fatal(got, e)
		}
	}
	for _, body := range []string{`[]`, `[{"resourceUuid":"A","totalCapacity":1}]`, `[{"resourceUuid":"B","totalCapacity":1,"availableCapacity":0}]`, `[{"resourceUuid":"A","totalCapacity":1,"availableCapacity":0},{"resourceUuid":"A","totalCapacity":1,"availableCapacity":0}]`} {
		c, n := mockReply(t, 200, `{"resourceType":"L3NetworkVO","totalCapacity":1,"availableCapacity":0,"capacityData":`+body+"}")
		if _, err := c.GetIPCapacity(ctx, scope{L3NetworkUUIDs: []string{"A"}}); err == nil || n.Load() != 1 {
			t.Fatal(body)
		}
	}
	for _, code := range []string{"IPAM_DISABLED", "PERMISSION_DENIED"} {
		c, n := mockReply(t, 503, fmt.Sprintf(`{"error":{"code":%q}}`, code))
		if _, err := c.GetIPCapacity(ctx, scope{L3NetworkUUIDs: ids}); err == nil || !strings.Contains(err.Error(), code) || n.Load() != 1 {
			t.Fatal(err)
		}
	}
}
func groupParams() param.SetVmNicSecurityGroupParam {
	var p param.SetVmNicSecurityGroupParam
	p.Params.Refs = []param.SetVmNicSecurityGroup_VmNicSecurityGroupRefAOParam{{SecurityGroupUuid: "A", Priority: 1}}
	return p
}
func TestMembershipArray(t *testing.T) {
	ctx := context.Background()
	a := `{"vmNicUuid":"nic","securityGroupUuid":"A","priority":2}`
	b := `{"vmNicUuid":"nic","securityGroupUuid":"admin","priority":1}`
	for _, tc := range []struct {
		body string
		size int
	}{
		{"[]", 0}, {"[" + b + "]", 1}, {"[" + a + "," + b + "]", 2}, {"null", -1}, {"{}", -1}, {"[{}]", -1},
	} {
		c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
			raw, _ := io.ReadAll(r.Body)
			if r.Method != "PUT" || r.URL.Path != "/zstack/v1/security-groups/nics/nic/actions" || !strings.Contains(string(raw), `"refs"`) {
				t.Error(r.URL, string(raw))
			}
			fmt.Fprintf(w, `{"inventory":%s}`, tc.body)
		})
		refs, e := c.SetVmNicSecurityGroups(ctx, "nic", groupParams())
		if (e != nil) != (tc.size < 0) || e == nil && len(refs) != tc.size || n.Load() != 1 {
			t.Fatal(tc, e, refs)
		}
		if tc.size == 2 && (refs[0].Priority != 2 || refs[1].SecurityGroupUuid != "admin") {
			t.Fatal("R2 truncated or reordered")
		}
	}
	c, n := mockReply(t, 200, `{"inventory":[`+a+","+b+"]}")
	if _, err := c.SetVmNicSecurityGroup(ctx, "nic", groupParams()); err == nil || n.Load() != 1 {
		t.Fatal("legacy silently truncated")
	}
	p := groupParams()
	p.Params.Refs = append(p.Params.Refs, p.Params.Refs[0])
	if _, _, err := c.SubmitSetVmNicSecurityGroup(ctx, "nic", p); err == nil || n.Load() != 1 {
		t.Fatal("duplicate group")
	}
}

func TestScopedCapacityRejectsPartialOrWrongType(t *testing.T) {
	for _, kind := range []string{"L3NetworkVO", "IpRangeVO"} {
		c, n := mockReply(t, 200, fmt.Sprintf(`{"resourceType":%q,"totalCapacity":1,"availableCapacity":0,"capacityData":[{"resourceUuid":"a","totalCapacity":1,"availableCapacity":0}]}`, kind))
		ids := []string{"a", "disabled"}
		if kind == "IpRangeVO" {
			ids = ids[:1]
		}
		if _, err := c.GetIPCapacity(context.Background(), param.IPCapacityScope{L3NetworkUUIDs: ids}); err == nil || n.Load() != 1 {
			t.Fatal(kind)
		}
	}
}
func TestExplicitClearMembership(t *testing.T) {
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), `"refs":[]`) {
			t.Errorf("missing explicit clear %s", raw)
		}
		fmt.Fprint(w, `{"inventory":[]}`)
	})
	var p param.SetVmNicSecurityGroupParam
	if _, err := c.SetVmNicSecurityGroups(context.Background(), "nic", p); err == nil {
		t.Fatal("accepted nil")
	}
	p.Params.Refs = []param.SetVmNicSecurityGroup_VmNicSecurityGroupRefAOParam{}
	if refs, err := c.SetVmNicSecurityGroups(context.Background(), "nic", p); err != nil || refs == nil || n.Load() != 1 {
		t.Fatal(refs, err)
	}
	if _, _, err := c.SubmitSetVmNicSecurityGroup(context.Background(), "nic", p); err != nil || n.Load() != 2 {
		t.Fatal(err, n.Load())
	}
}
