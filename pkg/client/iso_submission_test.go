package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestDetachISOUsesVMMediaRoute(t *testing.T) {
	const vmUUID = "83000000000000000000000000000001"
	const isoUUID = "83000000000000000000000000000002"
	requests := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/zstack/v1/vm-instances/"+vmUUID+"/iso" {
			t.Errorf("wrong VM media route: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests <- r.URL.RawQuery
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	cli := testReceiptClient(t, server.URL)
	if err := cli.DetachIsoFromVmInstance(context.Background(), vmUUID, param.DeleteModeEnforcing); err != nil {
		t.Fatal(err)
	}
	if _, _, err := cli.SubmitDetachIsoFromVmInstance(context.Background(), vmUUID, isoUUID); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 2 {
		t.Fatalf("expected two ejection requests, got %d", len(requests))
	}
	if legacy, exact := <-requests, <-requests; legacy != "" || exact != "isoUuid="+isoUUID {
		t.Fatalf("ejection used unexpected filters: %q, %q", legacy, exact)
	}
}
