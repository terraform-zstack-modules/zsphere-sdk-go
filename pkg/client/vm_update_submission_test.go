package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestVMUpdateReceiptPreservesExplicitFields(t *testing.T) {
	const vmUUID = "10000000000000000000000000000001"
	const jobPath = "/zstack/v1/api-jobs/synthetic-vm-update"
	want := map[string]map[string]any{"updateVmInstance": {
		"description": "", "memorySize": json.Number("9007199254740993"), "reservedMemorySize": json.Number("0"),
	}}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/zstack/v1/vm-instances/"+vmUUID+"/actions" {
			t.Errorf("unexpected VM update route: %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		var body map[string]map[string]any
		decoder := json.NewDecoder(r.Body)
		decoder.UseNumber()
		if err := decoder.Decode(&body); err != nil || !reflect.DeepEqual(body, want) {
			t.Errorf("unexpected update fields: %v: %v", body, err)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		w.Header().Set("Location", jobPath)
		w.WriteHeader(http.StatusAccepted)
	}))
	defer server.Close()
	cli := testReceiptClient(t, server.URL)
	empty, memory, reservation := "", int64(9007199254740993), int64(0)
	receipt, _, err := cli.SubmitUpdateVmInstance(context.Background(), vmUUID, param.UpdateVmInstanceParam{
		Params: param.UpdateVmInstanceParamDetail{Description: &empty, MemorySize: &memory, ReservedMemorySize: &reservation},
	})
	if err != nil || receipt != jobPath {
		t.Fatalf("expected update receipt %q, got %q: %v", jobPath, receipt, err)
	}
}
