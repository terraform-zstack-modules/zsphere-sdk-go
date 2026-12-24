package client

import (
	"context"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	sdkerrors "github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/errors"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestListAndSingleActionContracts(t *testing.T) {
	ctx := context.Background()
	for _, tc := range []struct {
		body   string
		size   int
		single error
	}{
		{`{"inventories":[]}`, 0, sdkerrors.ErrNotFound},
		{`{"inventories":[{"uuid":"one"}]}`, 1, nil},
		{`{"inventories":[{"uuid":"one"},{"uuid":"two"}]}`, 2, sdkerrors.ErrDuplicateId},
		{`{"inventory":{"uuid":"one"}}`, -1, ErrUnconfirmed},
		{`{"inventories":{"uuid":"one"}}`, -1, ErrUnconfirmed},
		{`{"inventories":null}`, -1, ErrUnconfirmed},
	} {
		c, count := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.URL.Path != "/zstack/v1/vm-instances/vm/l3-networks-candidates" {
				t.Error(r.URL)
			}
			fmt.Fprint(w, tc.body)
		})
		rows, err := c.GetVmAttachableL3NetworkList(ctx, "vm")
		if (tc.size < 0 && err != ErrUnconfirmed) || (tc.size >= 0 && (err != nil || len(rows) != tc.size)) {
			t.Errorf("%s: rows=%v err=%v", tc.body, rows, err)
		}
		row, err := c.GetVmAttachableL3Network(ctx, "vm")
		if err != tc.single || err == nil && (row == nil || row.UUID != "one") || count.Load() != 2 {
			t.Errorf("%s: %v %v", tc.body, row, err)
		}
	}
}
func TestActionScopeAndRequiredFields(t *testing.T) {
	ctx := context.Background()
	c, count := mockReply(t, 200, `{"inventories":[]}`)
	_, a := c.GetVmAttachableDataVolumeList(ctx, "../vm")
	_, b := c.GetResourceNames(ctx)
	_, d := c.GetResourceNamesList(ctx, param.GetResourceNamesParamDetail{Uuids: []string{"id", ""}})
	_, e := c.CreateVolumesSnapshotList(ctx, param.CreateVolumesSnapshotParam{})
	_, f := c.SetVmBootMode(ctx, "", param.SetVmBootModeParam{Params: param.SetVmBootModeParamDetail{BootMode: "Legacy"}})
	_, g := c.SetVmBootMode(ctx, "vm", param.SetVmBootModeParam{})
	_, h := c.GetVipUsedPortsList(ctx, "vip", param.GetVipUsedPortsParamDetail{})
	for i, err := range []error{a, b, d, e, f, g, h} {
		if err == nil {
			t.Errorf("case %d accepted invalid input", i)
		}
	}
	if count.Load() != 0 {
		t.Fatal(count.Load())
	}
	c, count = mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/zstack/v1/resources/names" || !reflect.DeepEqual(r.URL.Query()["uuids"], []string{"a", "b"}) {
			t.Error(r.URL)
		}
		fmt.Fprint(w, `{"inventories":[{"name":"first"},{"name":"second"}]}`)
	})
	rows, err := c.GetResourceNamesList(ctx, param.GetResourceNamesParamDetail{Uuids: []string{"a", "b"}})
	if err != nil || len(rows) != 2 || count.Load() != 1 {
		t.Fatal(rows, err)
	}
}
func TestListWriteNeverReplayed(t *testing.T) {
	ctx := context.Background()
	c, count := mockReply(t, 200, `{"inventories":[{"uuid":"a"},{"uuid":"b"}]}`)
	p := param.CreateVolumesSnapshotParam{Params: param.CreateVolumesSnapshotParamDetail{VolumeUuids: []string{"first", "second"}}}
	rows, err := c.CreateVolumesSnapshotList(ctx, p)
	if err != nil || len(rows) != 2 || rows[1].UUID != "b" || count.Load() != 1 {
		t.Fatal(rows, err)
	}
	_, err = c.CreateVolumesSnapshot(ctx, p)
	if err != sdkerrors.ErrDuplicateId || count.Load() != 2 {
		t.Fatal(err, count.Load())
	}
}

// Exercise generated methods as well as handwritten submission helpers after regeneration.
func TestResourceMethodsRejectMissingIdentifiers(t *testing.T) {
	c, count := mockReply(t, 204, "")
	v := reflect.ValueOf(c)
	for i := 0; i < v.NumMethod(); i++ {
		n := strings.TrimPrefix(v.Type().Method(i).Name, "Submit")
		if !strings.HasPrefix(v.Type().Method(i).Name, "Submit") && !strings.HasPrefix(n, "Delete") && !strings.HasPrefix(n, "Detach") && !strings.HasPrefix(n, "Remove") {
			continue
		}
		m := v.Method(i)
		typ := m.Type()
		if typ.NumIn() < 2 || typ.In(1).Kind() != reflect.String || typ.In(0) != reflect.TypeFor[context.Context]() {
			continue
		}
		args := []reflect.Value{reflect.ValueOf(context.Background())}
		for j := 1; j < typ.NumIn(); j++ {
			args = append(args, reflect.Zero(typ.In(j)))
		}
		before := count.Load()
		result := m.Call(args)
		if result[len(result)-1].IsNil() || count.Load() != before {
			t.Errorf("%s accepted missing scope", v.Type().Method(i).Name)
		}
	}
}

// Generated resource deletes must have a unique owner. A second method using
// the same URL usually means a nested route was truncated during generation.
func TestGeneratedDeletionOwnership(t *testing.T) {
	files, err := filepath.Glob("*_actions.go")
	if err != nil || len(files) == 0 {
		t.Fatal("missing generated actions", err)
	}
	owners := map[string]string{}
	for _, path := range files {
		file, err := parser.ParseFile(token.NewFileSet(), path, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok || fn.Recv == nil {
				continue
			}
			ast.Inspect(fn.Body, func(node ast.Node) bool {
				call, ok := node.(*ast.CallExpr)
				if !ok {
					return true
				}
				selector, ok := call.Fun.(*ast.SelectorExpr)
				if !ok || selector.Sel.Name != "Delete" || len(call.Args) != 4 {
					return true
				}
				target, ok := call.Args[1].(*ast.BasicLit)
				if !ok {
					t.Errorf("%s uses dynamic resource deletion", fn.Name)
					return false
				}
				if other := owners[target.Value]; other != "" {
					t.Errorf("%s and %s both delete %s", fn.Name, other, target.Value)
				}
				owners[target.Value] = fn.Name.Name
				return false
			})
		}
	}
	if owners[`"v1/vm-instances"`] != "DestroyVmInstance" {
		t.Error("unexpected VM deletion owner")
	}
}
func TestLegacySingletonSelectors(t *testing.T) {
	ctx := context.Background()
	for _, x := range []struct {
		path, key string
		run       func(*ZSClient) error
	}{
		{"/zstack/v1/monitoring/alerts", "uuids", func(c *ZSClient) error { return c.DeleteAlert(ctx, "one", "") }},
		{"/zstack/v1/delete/directory", "uuid", func(c *ZSClient) error { return c.DeleteDirectory(ctx, "one", "") }},
		{"/zstack/v1/routerArea/networks", "uuids", func(c *ZSClient) error { return c.RemoveVRouterNetworksFromOspfArea(ctx, "one", "") }},
	} {
		c, count := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "DELETE" || r.URL.Path != x.path || r.URL.Query().Get(x.key) != "one" {
				t.Error(r.URL)
			}
			w.WriteHeader(204)
		})
		if err := x.run(c); err != nil || count.Load() != 1 {
			t.Fatal(err, count.Load())
		}
	}
}

func TestGeneratedAsyncTargets(t *testing.T) {
	ctx := context.Background()
	c, count := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "POST" || r.URL.Path != "/zstack/v1/database-backups" {
			t.Error(r.URL)
		}
		w.Header().Set("Location", "/zstack/v1/api-jobs/00000000000000000000000000000001")
		w.WriteHeader(202)
	})
	_, a := c.CreateVolumeBackupAsync(ctx, param.CreateVolumeBackupParam{})
	_, b := c.CreateVmBackupAsync(ctx, param.CreateVmBackupParam{})
	_, d := c.CreateRootVolumeTemplateFromRootVolumeAsync(ctx, param.CreateRootVolumeTemplateFromRootVolumeParam{})
	_, e := c.CreateDataVolumeTemplateFromVolumeAsync(ctx, param.CreateDataVolumeTemplateFromVolumeParam{})
	_, f := c.EnableCdpTaskAsync(ctx, param.EnableCdpTaskParam{})
	if a == nil || b == nil || d == nil || e == nil || f == nil || count.Load() != 0 {
		t.Fatal("sent incomplete async target")
	}
	loc, err := c.CreateDatabaseBackupAsync(ctx, param.CreateDatabaseBackupParam{Params: param.CreateDatabaseBackupParamDetail{Name: "backup", BackupStorageUuid: "store"}})
	if err != nil || loc == "" || count.Load() != 1 {
		t.Fatal(loc, err, count.Load())
	}
}
