package client

import (
	"context"
	"go/ast"
	"go/parser"
	"go/token"
	"net/http"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

// Keep imports from broader product catalogs from restoring unsupported operations.
func TestZSVirtDeletionScope(t *testing.T) {
	excluded := []string{
		"DeleteCdpPolicy",
		"DeleteCdpTask",
		"DeleteFlowCollector",
		"DeleteFlowMeter",
		"DeleteMulticastRouter",
		"DeleteFirewallRuleSet",
		"DeleteFirewallIpSetTemplate",
		"DeleteFirewallRuleTemplate",
		"DeleteFirewall",
		"DeleteFirewallRule",
		"DeletePolicyRouteRule",
		"DeletePolicyRouteRuleSet",
		"DeletePolicyRouteTable",
		"DeletePolicyRouteTableRouteEntry",
		"DeleteSlbGroup",
		"DeleteVCenter",
	}
	clientType := reflect.TypeOf((*ZSClient)(nil))
	removed := make(map[string]bool)
	for _, name := range excluded {
		if _, ok := clientType.MethodByName(name); ok {
			t.Errorf("unexpected method %s", name)
		}
		for _, suffix := range []string{"Param", "ParamDetail", "EventView"} {
			removed[name+suffix] = true
		}
	}
	for _, dir := range []string{"param", "view"} {
		files, err := filepath.Glob(filepath.Join("..", dir, "*.go"))
		if err != nil || len(files) == 0 {
			t.Fatalf("reading %s: %v", dir, err)
		}
		for _, path := range files {
			file, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
			if err != nil {
				t.Fatal(err)
			}
			for _, decl := range file.Decls {
				gen, ok := decl.(*ast.GenDecl)
				if !ok || gen.Tok != token.TYPE {
					continue
				}
				for _, spec := range gen.Specs {
					if name := spec.(*ast.TypeSpec).Name.Name; removed[name] {
						t.Errorf("unexpected type %s.%s", dir, name)
					}
				}
			}
		}
	}
}

func TestDeleteVxlanL2NetworkRoute(t *testing.T) {
	c, count := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete || r.URL.RequestURI() != "/zstack/v1/l2-networks/vxlan/network-id?deleteMode=Permissive" {
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
		w.WriteHeader(http.StatusNoContent)
	})
	ctx := context.Background()
	for _, id := range []string{"", "..", "a/b", "a?x"} {
		if err := c.DeleteVxlanL2Network(ctx, id, param.DeleteModePermissive); err == nil {
			t.Errorf("accepted %q", id)
		}
	}
	if count.Load() != 0 {
		t.Fatal("invalid identifier sent")
	}
	if err := c.DeleteVxlanL2Network(ctx, "network-id", param.DeleteModePermissive); err != nil || count.Load() != 1 {
		t.Fatal(err, count.Load())
	}
}
