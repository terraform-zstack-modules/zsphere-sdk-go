// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestL2ClusterAttachmentParameters(t *testing.T) {
	const (
		network = "8e000000000000000000000000000001"
		cluster = "8e000000000000000000000000000002"
	)
	var calls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodPost || r.URL.RequestURI() != "/zstack/v1/l2-networks/"+network+"/clusters/"+cluster {
			t.Errorf("wrong cluster attachment route: %s %s", r.Method, r.URL.RequestURI())
		}
		var request struct {
			Params param.AttachL2NetworkToClusterParamDetail `json:"null"`
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil ||
			request.Params.L2ProviderType == nil || *request.Params.L2ProviderType != "LinuxBridge" ||
			request.Params.HostParams == nil || *request.Params.HostParams != "[]" {
			t.Errorf("cluster attachment lost its provider or host settings: %v", err)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"inventory":{"uuid":"` + network + `"}}`))
	}))
	defer server.Close()
	provider, settings := "LinuxBridge", "[]"
	params := param.AttachL2NetworkToClusterParam{Params: param.AttachL2NetworkToClusterParamDetail{
		L2ProviderType: &provider, HostParams: &settings,
	}}
	client := testReceiptClient(t, server.URL)
	if _, _, err := client.SubmitAttachL2NetworkToCluster(context.Background(), network, cluster, params); err != nil {
		t.Fatal(err)
	}
	if _, err := client.AttachL2NetworkToCluster(context.Background(), network, cluster, params); err != nil {
		t.Fatal(err)
	}
	if calls.Load() != 2 {
		t.Fatalf("expected 2 native attachment requests, got %d", calls.Load())
	}
}
