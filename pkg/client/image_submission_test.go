// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestImageExpungeActionsRoute(t *testing.T) {
	const image = "94000000000000000000000000000001"
	const storage = "94000000000000000000000000000002"
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.Method != http.MethodPut || r.URL.Path != "/zstack/v1/images/"+image+"/actions" {
			t.Errorf("wrong SDK expunge route: %s %s", r.Method, r.URL.Path)
		}
		var request struct {
			ExpungeImage param.ExpungeImageParamDetail
		}
		if err := json.NewDecoder(r.Body).Decode(&request); err != nil ||
			!slices.Equal(request.ExpungeImage.BackupStorageUuids, []string{storage}) {
			t.Errorf("wrong SDK expunge parameters: %v", err)
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	cli := testReceiptClient(t, server.URL)
	ctx := context.Background()
	params := param.ExpungeImageParam{Params: param.ExpungeImageParamDetail{BackupStorageUuids: []string{storage}}}
	if err := cli.ExpungeImage(ctx, image, params); err != nil {
		t.Fatal(err)
	}
	if _, _, err := cli.SubmitExpungeImage(ctx, image, params); err != nil {
		t.Fatal(err)
	}
	if requests.Load() != 2 {
		t.Fatalf("expected 2 Image expunge requests, got %d", requests.Load())
	}
}
