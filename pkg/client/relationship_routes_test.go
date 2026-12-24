package client

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func mockAPI(t *testing.T, handler http.HandlerFunc) (*ZSClient, *atomic.Int32) {
	t.Helper()
	var count atomic.Int32
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		count.Add(1)
		w.Header().Set("Content-Type", "application/json")
		handler(w, r)
	}))
	t.Cleanup(s.Close)
	return testReceiptClient(t, s.URL), &count
}
func mockReply(t *testing.T, status int, body string) (*ZSClient, *atomic.Int32) {
	return mockAPI(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(status); fmt.Fprint(w, body) })
}
func TestMissingRelationshipIDs(t *testing.T) {
	c, n := mockReply(t, 204, "")
	ctx := context.Background()
	for _, bad := range []string{"", " ", "../x", "a/b", "?a"} {
		for _, pair := range [][2]string{{bad, "ok"}, {"ok", bad}} {
			a, b := pair[0], pair[1]
			if _, _, e := c.SubmitRemoveVmNicFromSecurityGroup(ctx, a, b); e == nil {
				t.Error("R1 accepted missing ID")
			}
			if _, _, e := c.SubmitDetachIsoFromVmInstance(ctx, a, b); e == nil {
				t.Error("ISO")
			}
			if _, _, e := c.SubmitDetachDataVolumeFromVm(ctx, a, b); e == nil {
				t.Error("volume")
			}
		}
		if _, _, e := c.SubmitDeleteSecurityGroupRule(ctx, bad); e == nil {
			t.Error("rule")
		}
		if c.DeleteSecurityGroupRule(ctx, bad, param.DeleteModePermissive) == nil || c.DetachIsoFromVmInstance(ctx, bad, "") == nil || c.DetachDataVolumeFromVm(ctx, bad, "") == nil {
			t.Error("missing legacy ID")
		}
	}
	if n.Load() != 0 {
		t.Fatal("sent invalid request")
	}
}
func TestRelationshipFailureNeverDeletesParent(t *testing.T) {
	for _, status := range []int{403, 503, 202, 200} {
		c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "DELETE" || r.URL.RequestURI() != "/zstack/v1/security-groups/group/vm-instances/nics?vmNicUuids=nic" {
				t.Errorf("unsafe route %s", r.URL)
			}
			w.WriteHeader(status)
			fmt.Fprint(w, "broken")
		})
		if _, _, err := c.SubmitRemoveVmNicFromSecurityGroup(context.Background(), "group", "nic"); err == nil || n.Load() != 1 {
			t.Fatal(status, err, n.Load())
		}
	}
}
