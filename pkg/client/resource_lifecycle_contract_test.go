// Copyright (c) ZStack.io, Inc.

package client_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/client"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

// Run this test unchanged in a separate module during release verification.
func TestPublicMultiTemplateLifecycle(t *testing.T) {
	ctx := context.Background()
	const id = "1234567890abcdef1234567890abcdef"
	const job = "/zstack/v1/api-jobs/" + id
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "POST /zstack/v1/vm-instances":
			var p param.CreateVmInstanceParam
			if json.NewDecoder(r.Body).Decode(&p) != nil || len(p.Params.DiskAOs) != 3 || len(p.SystemTags) != 1 || p.SystemTags[0] != "userdata::YWJj" || r.Header.Get("X-Job-UUID") != id {
				t.Error("invalid create")
				return
			}
			for i, d := range p.Params.DiskAOs {
				if d.TemplateUuid == nil || *d.TemplateUuid != []string{"root", "first", "second"}[i] || d.Boot != (i == 0) {
					t.Error("unexpected disk order")
				}
			}
			w.WriteHeader(202)
			fmt.Fprintf(w, `{"location":%q}`, job)
		case "GET /zstack/v1/api-jobs/" + id:
			fmt.Fprint(w, `{"inventory":{"uuid":"vm"}}`)
		case "GET /zstack/v1/vm-instances":
			if r.URL.Query().Get("q") != "state=Destroyed" {
				t.Error("missing destroyed filter")
			}
			fmt.Fprint(w, `{"inventories":[{"uuid":"vm","state":"Destroyed","lastOpDate":"Dec 24, 2026 2:00:00 PM"}]}`)
		default:
			t.Error(r.Method, r.URL)
		}
	}))
	defer srv.Close()
	u, _ := url.Parse(srv.URL)
	port, _ := strconv.Atoi(u.Port())
	cfg := client.NewZSConfig(u.Hostname(), port, "zstack").AccessKey("mock", "mock")
	c := client.NewZSClient(cfg)
	var p param.CreateVmInstanceParam
	tag, err := client.VMUserDataTag([]byte("abc"))
	if err != nil {
		t.Fatal(err)
	}
	p.SystemTags = []string{tag}
	for i, name := range []string{"root", "first", "second"} {
		p.Params.DiskAOs = append(p.Params.DiskAOs, param.DiskAOParam{Boot: i == 0, TemplateUuid: &name})
	}
	loc, _, err := c.SubmitCreateVmInstance(client.WithJobUUID(ctx, id), p)
	if loc != job || err != nil {
		t.Fatal(loc, err)
	}
	result, err := client.NewZSClient(cfg).QueryJob(ctx, id)
	if err != nil || result.State != client.JobSucceeded {
		t.Fatal(err, result.State)
	}
	q := param.NewQueryParam()
	rows, err := c.QueryVmInstance(ctx, q.AddQ("state=Destroyed"))
	if err != nil || len(rows) != 1 || rows[0].State != "Destroyed" || rows[0].LastOpDate.IsZero() {
		t.Fatal(rows, err)
	}
}
