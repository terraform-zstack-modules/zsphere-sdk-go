// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestUserDataUpdateRejectionDoesNotReplaceTag(t *testing.T) {
	tag, err := VMUserDataTag([]byte("example"))
	if err != nil {
		t.Fatal(err)
	}
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" || r.URL.Path != "/zstack/v1/system-tags/tag-id/actions" {
			t.Errorf("unexpected action %s %s", r.Method, r.URL)
		}
		w.WriteHeader(503)
		fmt.Fprintf(w, `{"error":{"code":"SYS.1007","details":"duplicate %s"}}`, tag)
	})
	_, err = c.UpdateSystemTag(context.Background(), "tag-id", param.UpdateSystemTagParam{Params: param.UpdateSystemTagParamDetail{Tag: tag}})
	var native *ManagementError
	if !errors.As(err, &native) || native.Code != "SYS.1007" || strings.Contains(err.Error(), tag) || n.Load() != 1 {
		t.Fatalf("unexpected error or write count (%T, %d)", err, n.Load())
	}
}

func TestVMPolicyReads(t *testing.T) {
	ctx := context.Background()
	c, count := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error(r.Method)
		}
		switch r.URL.Path {
		case "/zstack/v1/global-configurations":
			if r.URL.Query().Get("q") != "category=vm" {
				t.Error(r.URL)
			}
			fmt.Fprint(w, `{"inventories":[{"category":"vm","name":"deletionPolicy","value":"Never"},{"category":"vm","name":"expungePeriod","value":"0"},{"category":"vm","name":"expungeInterval","value":"60"}]}`)
		case "/zstack/v1/vm-instances":
			if r.URL.Query().Get("q") != "state=Destroyed" {
				t.Error(r.URL)
			}
			fmt.Fprint(w, `{"inventories":[{"uuid":"vm","state":"Destroyed","lastOpDate":"2026-01-01T10:00:00Z"}]}`)
		case "/zstack/v1/system-tags":
			if r.URL.Query().Get("q") != "resourceUuid=vm" {
				t.Error(r.URL)
			}
			fmt.Fprint(w, `{"inventories":[{"uuid":"tag-id","resourceUuid":"vm","resourceType":"VmInstanceVO","tag":"userdata::YWJj"}]}`)
		default:
			t.Error(r.URL)
		}
	})
	q := param.NewQueryParam()
	configs, err := c.QueryGlobalConfig(ctx, q.AddQ("category=vm"))
	if err != nil || len(configs) != 3 || configs[0].Name != "deletionPolicy" || configs[0].Value != "Never" || configs[1].Value != "0" || configs[2].Value != "60" {
		t.Fatal(configs, err)
	}
	q = param.NewQueryParam()
	vms, err := c.QueryVmInstance(ctx, q.AddQ("state=Destroyed"))
	if err != nil || len(vms) != 1 || vms[0].LastOpDate.IsZero() || vms[0].State != "Destroyed" {
		t.Fatal(err)
	}
	q = param.NewQueryParam()
	tags, err := c.QuerySystemTag(ctx, q.AddQ("resourceUuid=vm"))
	if err != nil || len(tags) != 1 || tags[0].ResourceUuid != "vm" || tags[0].UUID != "tag-id" || tags[0].Tag != "userdata::YWJj" || count.Load() != 3 {
		t.Fatal(err, count.Load())
	}
}
