package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestRemoveHostRouteUsesExactPrefix(t *testing.T) {
	const group = "89000000000000000000000000000001"
	const prefix = "192.0.2.0/24"
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodDelete || r.URL.Path != "/zstack/v1/l3-networks/"+group+"/hostroute" ||
			len(r.URL.Query()) != 1 || r.URL.Query().Get("prefix") != prefix {
			t.Errorf("unexpected scoped host route request: %s %s", r.Method, r.URL.String())
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	cli := testReceiptClient(t, server.URL)
	if err := cli.RemoveHostRouteFromL3Network(context.Background(), group, param.DeleteModePermissive); err == nil || requests.Load() != 0 {
		t.Fatal("legacy call without a route prefix must fail before sending a request")
	}
	if err := cli.RemoveHostRouteFromL3NetworkByPrefix(context.Background(), group, prefix); err != nil {
		t.Fatal(err)
	}
	if _, _, err := cli.SubmitRemoveHostRouteFromL3Network(context.Background(), group, prefix); err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected two prefix-scoped requests, got %d", requests.Load())
	}
}
