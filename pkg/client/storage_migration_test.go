// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"testing"

	sdkerrors "github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/errors"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func rootOnlyMigration() param.PrimaryStorageMigrateVmParam {
	no := false
	return param.PrimaryStorageMigrateVmParam{
		BaseParam: param.BaseParam{SystemTags: []string{"ceph::rootPoolName::pool-a", "extra::tag"}, UserTags: []string{"owner"}},
		Params:    param.PrimaryStorageMigrateVmParamDetail{DstPrimaryStorageUuid: "ps", WithDataVolumes: &no, WithSnapshots: &no},
	}
}

func TestStorageMigrationEnvelope(t *testing.T) {
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "PUT" || r.URL.RequestURI() != "/zstack/v1/vm-instances/vm/actions" || r.Header.Get("Authorization") == "" {
			t.Error(r.Method, r.URL)
		}
		var body map[string]any
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Error(err)
		}
		detail, ok := body["primaryStorageMigrateVm"].(map[string]any)
		if !ok || detail["dstPrimaryStorageUuid"] != "ps" || detail["withDataVolumes"] != false || detail["withSnapshots"] != false || detail["systemTags"] != nil || !reflect.DeepEqual(body["systemTags"], []any{"ceph::rootPoolName::pool-a", "extra::tag"}) || !reflect.DeepEqual(body["userTags"], []any{"owner"}) {
			t.Errorf("bad migration envelope: %v", body)
		}
		fmt.Fprint(w, `{"inventory":{"uuid":"vm"}}`)
	})
	ctx := context.Background()
	v, err := c.PrimaryStorageMigrateVm(ctx, "vm", rootOnlyMigration())
	if err != nil || v == nil || v.UUID != "vm" {
		t.Fatal(v, err)
	}
	loc, event, err := c.SubmitPrimaryStorageMigrateVm(ctx, "vm", rootOnlyMigration())
	if err != nil || loc != "" || !event.Contains("inventory") || n.Load() != 2 {
		t.Fatal(loc, err, n.Load())
	}
}

func TestStorageMigrationReceipt(t *testing.T) {
	ctx := WithJobUUID(context.Background(), jobA)
	for _, id := range []string{jobA, jobB} {
		c, n := mockReply(t, 202, fmt.Sprintf(`{"location":%q}`, jobBase+id))
		loc, _, err := c.SubmitPrimaryStorageMigrateVm(ctx, "vm", rootOnlyMigration())
		if id == jobA && (loc != jobBase+id || err != nil) || id != jobA && (loc != "" || !errors.Is(err, ErrUnconfirmed)) || n.Load() != 1 {
			t.Fatal(loc, err, n.Load())
		}
	}
	c, n := mockReply(t, 503, `{"error":{"code":"SYS.1007"}}`)
	_, _, err := c.SubmitPrimaryStorageMigrateVm(ctx, "vm", rootOnlyMigration())
	var native *ManagementError
	if !errors.As(err, &native) || native.Code != "SYS.1007" || n.Load() != 1 {
		t.Fatal(err)
	}
}

func TestStorageMigrationInvalidIDs(t *testing.T) {
	c, n := mockReply(t, 200, `{"inventory":{"uuid":"vm"}}`)
	ctx := context.Background()
	for _, pair := range [][2]string{{"", "ps"}, {"../vm", "ps"}, {"vm", ""}, {"vm", "ps?x"}} {
		p := rootOnlyMigration()
		p.Params.DstPrimaryStorageUuid = pair[1]
		if _, err := c.PrimaryStorageMigrateVm(ctx, pair[0], p); err == nil {
			t.Error("sync accepted", pair)
		}
		if _, _, err := c.SubmitPrimaryStorageMigrateVm(ctx, pair[0], p); err == nil {
			t.Error("submit accepted", pair)
		}
	}
	if n.Load() != 0 {
		t.Fatal(n.Load())
	}
}

func TestStorageMigrationLegacyCandidates(t *testing.T) {
	ctx := context.Background()
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.RequestURI() != "/zstack/v1/vm-instances/vm/storage-migration-candidates" {
			t.Error(r.Method, r.URL)
		}
		fmt.Fprint(w, `{"inventories":[{"uuid":"a"},{"uuid":"b"}]}`)
	})
	rows, err := c.GetPrimaryStorageCandidatesForVmMigrationList(ctx, "vm")
	if err != nil || len(rows) != 2 {
		t.Fatal(rows, err)
	}
	if _, err := c.GetPrimaryStorageCandidatesForVmMigration(ctx, "vm"); !errors.Is(err, sdkerrors.ErrDuplicateId) || n.Load() != 2 {
		t.Fatal(err)
	}
}

func TestStorageMigrationCandidateFilters(t *testing.T) {
	type query = param.GetPrimaryStorageCandidatesForVmMigrationParamDetail
	yes, no := true, false
	for _, tc := range []struct {
		p      query
		suffix string
	}{
		{query{}, ""},
		{query{WithDataVolumes: &no}, "?withDataVolumes=false"},
		{query{WithDataVolumes: &yes, MigrateStorageOnly: &no}, "?migrateStorageOnly=false&withDataVolumes=true"},
		{query{WithDataVolumes: &no, MigrateStorageOnly: &yes}, "?migrateStorageOnly=true&withDataVolumes=false"},
	} {
		c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.URL.RequestURI() != "/zstack/v1/vm-instances/vm/storage-migration-candidates"+tc.suffix || r.Header.Get("Authorization") == "" {
				t.Error(r.Method, r.URL)
			}
			fmt.Fprint(w, `{"inventories":[{"uuid":"a"},{"uuid":"b"}]}`)
		})
		rows, err := c.GetPrimaryStorageCandidatesForVmMigrationListWithParams(context.Background(), "vm", tc.p)
		if err != nil || len(rows) != 2 || rows[0].UUID != "a" || rows[1].UUID != "b" || n.Load() != 1 {
			t.Fatal(rows, err)
		}
	}
	ctx := context.Background()
	c, n := mockReply(t, 200, `{"inventories":[]}`)
	if _, err := c.GetPrimaryStorageCandidatesForVmMigrationListWithParams(ctx, "../vm", query{}); err == nil || n.Load() != 0 {
		t.Fatal(err, n.Load())
	}
	if rows, err := c.GetPrimaryStorageCandidatesForVmMigrationListWithParams(ctx, "vm", query{WithDataVolumes: &no}); err != nil || len(rows) != 0 || n.Load() != 1 {
		t.Fatal(rows, err)
	}
	c, n = mockReply(t, 503, `{"error":{"code":"SYS.1007"}}`)
	_, err := c.GetPrimaryStorageCandidatesForVmMigrationListWithParams(ctx, "vm", query{WithDataVolumes: &no})
	var native *ManagementError
	if !errors.As(err, &native) || native.Code != "SYS.1007" || n.Load() != 1 {
		t.Fatal(err)
	}
}

func TestStorageMigrationSyncPollWithoutPool(t *testing.T) {
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PUT":
			var body map[string]any
			if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
				t.Error(err)
			}
			detail, ok := body["primaryStorageMigrateVm"].(map[string]any)
			if !ok || detail["dstPrimaryStorageUuid"] != "ps" || detail["withDataVolumes"] != nil || detail["withSnapshots"] != nil || body["systemTags"] != nil {
				t.Errorf("unexpected migration defaults: %v", body)
			}
			w.Header().Set("Location", jobBase+jobA)
			w.WriteHeader(202)
			fmt.Fprint(w, "{}")
		case "GET":
			if r.URL.Path != jobBase+jobA {
				t.Error(r.URL)
			}
			fmt.Fprint(w, `{"inventory":{"uuid":"vm"}}`)
		default:
			t.Error(r.Method)
		}
	})
	p := param.PrimaryStorageMigrateVmParam{Params: param.PrimaryStorageMigrateVmParamDetail{DstPrimaryStorageUuid: "ps"}}
	v, err := c.PrimaryStorageMigrateVm(WithJobUUID(context.Background(), jobA), "vm", p)
	if err != nil || v == nil || v.UUID != "vm" || n.Load() != 2 {
		t.Fatal(v, err, n.Load())
	}
}
