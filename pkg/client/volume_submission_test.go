package client

import (
	"context"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestSubmitResizeRootVolumePreservesReceipt(t *testing.T) {
	const volumeID = "81000000000000000000000000000001"
	const vmID = "81000000000000000000000000000002"
	const location = "/zstack/v1/api-jobs/synthetic-root-resize"
	owner := vmID
	params := param.ResizeRootVolumeParam{Params: param.ResizeRootVolumeParamDetail{VmInstanceUuid: &owner, Size: 16 << 30}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var got param.ResizeRootVolumeParam
		if r.Method != http.MethodPut || r.URL.Path != "/zstack/v1/volumes/resize/"+volumeID+"/actions" ||
			json.NewDecoder(r.Body).Decode(&got) != nil || got.Params.VmInstanceUuid == nil ||
			*got.Params.VmInstanceUuid != vmID || got.Params.Size != params.Params.Size {
			t.Errorf("unexpected root resize submission: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Location", location)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()
	receipt, _, err := testReceiptClient(t, server.URL).SubmitResizeRootVolume(context.Background(), volumeID, params)
	if err != nil || receipt != location {
		t.Fatalf("expected root resize receipt %q, got %q and %v", location, receipt, err)
	}
}

func TestDetachDataVolumeUsesVMRelationshipRoute(t *testing.T) {
	const volumeUUID = "81000000000000000000000000000001"
	const vmUUID = "81000000000000000000000000000002"
	requests := make(chan string, 2)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.Path != "/zstack/v1/volumes/"+volumeUUID+"/vm-instances" {
			t.Errorf("wrong data volume relationship route: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		requests <- r.URL.RawQuery
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	cli := testReceiptClient(t, server.URL)
	if err := cli.DetachDataVolumeFromVm(context.Background(), volumeUUID, param.DeleteModeEnforcing); err != nil {
		t.Fatal(err)
	}
	if _, _, err := cli.SubmitDetachDataVolumeFromVm(context.Background(), volumeUUID, vmUUID); err != nil {
		t.Fatal(err)
	}
	if len(requests) != 2 {
		t.Fatalf("expected two detachment requests, got %d", len(requests))
	}
	if legacy, exact := <-requests, <-requests; legacy != "" || exact != "vmUuid="+vmUUID {
		t.Fatalf("detachment used unexpected filters: %q, %q", legacy, exact)
	}
}

func testReceiptClient(t *testing.T, address string) *ZSClient {
	t.Helper()
	host, port, err := net.SplitHostPort(strings.TrimPrefix(address, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	portNumber, err := strconv.Atoi(port)
	if err != nil {
		t.Fatal(err)
	}
	config := NewZSConfig(host, portNumber, "zstack").
		AccessKey("synthetic-access", "synthetic-secret").
		WithAPITransport("http", http.DefaultTransport.(*http.Transport).Clone())
	return NewZSClient(config)
}
