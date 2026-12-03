package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestNetworkServiceDetachUsesNICRelationshipRoute(t *testing.T) {
	const resource = "8b000000000000000000000000000001"
	const nic = "8b000000000000000000000000000002"
	const otherNic = "8b000000000000000000000000000003"
	detaches := map[string]string{
		"/zstack/v1/eips/" + resource + "/vm-instances/nics":                     "",
		"/zstack/v1/port-forwarding/" + resource + "/vm-instances/nics":          "",
		"/zstack/v1/load-balancers/listeners/" + resource + "/vm-instances/nics": nic + "," + otherNic,
	}
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		nics, ok := detaches[r.URL.Path]
		if !ok || r.Method != http.MethodDelete || strings.Join(r.URL.Query()["vmNicUuids"], ",") != nics {
			t.Errorf("unexpected removal route %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	cli := testReceiptClient(t, server.URL)
	ctx := context.Background()
	if err := cli.RemoveVmNicFromLoadBalancer(ctx, resource, param.DeleteModePermissive); err == nil || requests.Load() != 0 {
		t.Fatal("removal without NIC identities must fail before sending a request")
	}
	if err := cli.DetachEip(ctx, resource, param.DeleteModePermissive); err != nil {
		t.Fatal(err)
	}
	if err := cli.DetachPortForwardingRule(ctx, resource, param.DeleteModePermissive); err != nil {
		t.Fatal(err)
	}
	if err := cli.RemoveVmNicsFromLoadBalancerListener(ctx, resource, []string{nic, otherNic}); err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 3 {
		t.Fatalf("expected exactly three scoped removals, got %d", requests.Load())
	}
}
