package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"reflect"
	"strings"
	"testing"

	sdkerrors "github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/errors"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func TestTaskProgressShape(t *testing.T) {
	ctx := context.Background()
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/zstack/v1/task-progresses/id" {
			t.Error(r.URL)
		}
		fmt.Fprint(w, `{"inventories":[{"apiId":"id","currentStep":3},{"apiId":"id","taskUuid":"sub","totalStep":8}]}`)
	})
	rows, e := c.ListTaskProgress(ctx, "id")
	if e != nil || len(rows) != 2 || rows[1].TaskUuid != "sub" || rows[1].TotalStep != 8 {
		t.Fatal(rows, e)
	}
	first, e := c.GetTaskProgress(ctx, "id")
	if e != nil || first.CurrentStep != 3 || n.Load() != 2 {
		t.Fatal(first, e)
	}
	c, _ = mockReply(t, 200, `{"inventories":[]}`)
	if rows, e = c.ListTaskProgress(ctx, "id"); e != nil || len(rows) != 0 {
		t.Fatal(rows, e)
	}
	if _, e = c.GetTaskProgress(ctx, "id"); !errors.Is(e, sdkerrors.ErrNotFound) {
		t.Fatal(e)
	}
	for _, body := range []string{`{}`, `{"inventories":null}`, `{"inventories":{"apiId":"id"}}`, `{"inventories":[{"apiId":"other"}]}`} {
		c, _ = mockReply(t, 200, body)
		if _, e = c.ListTaskProgress(ctx, "id"); e == nil {
			t.Error("unexpected progress", body)
		}
	}
}

func TestMetadataNoWrites(t *testing.T) {
	ctx := context.Background()
	c, n := mockReply(t, 200, "{}")
	check := func(e error) {
		t.Helper()
		if e == nil {
			t.Error("accepted invalid argument")
		}
	}
	var d param.ResizeDataVolumeParam
	var r param.ResizeRootVolumeParam
	var tags param.CreateSystemTagsParam
	tags.Params.ResourceType = "VmInstanceVO"
	tags.Params.Tags = []string{"a", "b"}
	_, err := c.CreateSystemTags(ctx, "vm", tags)
	check(err)
	_, err = c.CreateSystemTag(ctx)
	check(err)
	for _, id := range []string{"", "../vm", "vm?q=x"} {
		d.Params.Size = 1024
		r.Params.Size = 1024
		_, e := c.ResizeRootVolume(ctx, id, r)
		check(e)
		_, e = c.ResizeDataVolume(ctx, id, d)
		check(e)
		_, _, e = c.SubmitResizeRootVolume(ctx, id, r)
		check(e)
		_, _, e = c.SubmitResizeDataVolume(ctx, id, d)
		check(e)
		_, _, e = c.SubmitDeleteVmHostname(ctx, id)
		check(e)
		check(c.DeleteVmHostname(ctx, id, param.DeleteModePermissive))
		_, _, e = c.SubmitDeleteTag(ctx, id)
		check(e)
		_, e = c.GetTaskProgress(ctx, id)
		check(e)
	}
	for _, size := range []int64{0, -1} {
		d.Params.Size = size
		r.Params.Size = size
		_, _, e := c.SubmitResizeRootVolume(ctx, "root", r)
		check(e)
		_, _, e = c.SubmitResizeDataVolume(ctx, "data", d)
		check(e)
	}
	_, err = VMUserDataTag(nil)
	check(err)
	for _, bad := range [][]string{{"userdata::"}, {"userdata::?"}, {"userdata::YQ==", "userdata::Yg=="}} {
		var p param.CreateVmInstanceParam
		p.SystemTags = bad
		_, _, e := c.SubmitCreateVmInstance(ctx, p)
		check(e)
		_, e = c.CreateVmInstance(ctx, p)
		check(e)
	}
	if n.Load() != 0 {
		t.Fatal("invalid requests reached server", n.Load())
	}
}

func TestMetadataReadback(t *testing.T) {
	ctx := context.Background()
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method + " " + r.URL.Path {
		case "GET /zstack/v1/vm-instances/vm/hostnames":
			fmt.Fprint(w, `{"hostname":"new-name"}`)
		case "DELETE /zstack/v1/vm-instances/vm/hostnames":
			w.WriteHeader(204)
		case "POST /zstack/v1/system-tags":
			fmt.Fprint(w, `{"inventory":{"uuid":"t1","tag":"one"}}`)
		case "POST /zstack/v1/system-tags/vm/tags":
			fmt.Fprint(w, `{"inventories":[{"uuid":"t1"},{"uuid":"t2"}]}`)
		default:
			t.Error("unexpected parent resource access", r.Method, r.URL)
		}
	})
	h, e := c.GetVmHostname(ctx, "vm")
	if e != nil || h.Hostname != "new-name" {
		t.Fatal(h, e)
	}
	if e = c.DeleteVmHostname(ctx, "vm", param.DeleteModePermissive); e != nil {
		t.Fatal(e)
	}
	var p param.CreateSystemTagParam
	p.Params.ResourceType = "VmInstanceVO"
	p.Params.ResourceUuid = "vm"
	p.Params.Tag = "one"
	tag, e := c.CreateSystemTagWithParams(ctx, p)
	if e != nil || tag.UUID != "t1" {
		t.Fatal(tag, e)
	}
	var b param.CreateSystemTagsParam
	b.Params.ResourceType = "VmInstanceVO"
	b.Params.Tags = []string{"one", "two"}
	tags, e := c.CreateSystemTagsBatch(ctx, "vm", b)
	if e != nil || len(tags) != 2 || tags[1].UUID != "t2" || n.Load() != 4 {
		t.Fatal(tags, e)
	}
}

func TestMetadataSubmissionContracts(t *testing.T) {
	ctx := WithJobUUID(context.Background(), jobA)
	tag, e := VMUserDataTag([]byte("abc"))
	if e != nil || tag != "userdata::YWJj" {
		t.Fatal("encoding")
	}
	var vm param.UpdateVmInstanceParam
	vm.Params.Name = "vm"
	vm.SystemTags = []string{tag}
	vm.UserTags = []string{"test"}
	var h param.SetVmHostnameParam
	h.Params.Hostname = "host"
	var s param.CreateSystemTagParam
	s.Params.ResourceType = "VmInstanceVO"
	s.Params.ResourceUuid = "vm"
	s.Params.Tag = "one"
	var b param.CreateSystemTagsParam
	b.Params.ResourceType = "VmInstanceVO"
	b.Params.Tags = []string{"one", "two"}
	var u param.UpdateSystemTagParam
	u.Params.Tag = "two"
	var d param.ResizeDataVolumeParam
	d.Params.Size = 2 << 30
	var g param.AddSecurityGroupRuleParam
	dst, port, proto := "192.0.2.0/24", "443", "TCP"
	g.Params.Rules = []param.AddSecurityGroupRule_SecurityGroupRuleAOParam{{Type: "Egress", DstIpRange: &dst, DstPortRange: &port, Protocol: &proto}}
	type call func() (string, jsonutils.JSONObject, error)
	var c *ZSClient
	for _, tc := range []struct {
		method, path string
		payload      any
		submit       call
	}{
		{"POST", "system-tags", s, func() (string, jsonutils.JSONObject, error) { return c.SubmitCreateSystemTag(ctx, s) }},
		{"POST", "system-tags/vm/tags", b, func() (string, jsonutils.JSONObject, error) { return c.SubmitCreateSystemTags(ctx, "vm", b) }},
		{"PUT", "system-tags/t/actions", u, func() (string, jsonutils.JSONObject, error) { return c.SubmitUpdateSystemTag(ctx, "t", u) }},
		{"DELETE", "tags/t", nil, func() (string, jsonutils.JSONObject, error) { return c.SubmitDeleteTag(ctx, "t") }},
		{"PUT", "vm-instances/vm/actions", vm, func() (string, jsonutils.JSONObject, error) { return c.SubmitUpdateVmInstance(ctx, "vm", vm) }},
		{"PUT", "vm-instances/vm/actions", h, func() (string, jsonutils.JSONObject, error) { return c.SubmitSetVmHostname(ctx, "vm", h) }},
		{"DELETE", "vm-instances/vm/hostnames", nil, func() (string, jsonutils.JSONObject, error) { return c.SubmitDeleteVmHostname(ctx, "vm") }},
		{"PUT", "volumes/data/resize/d/actions", d, func() (string, jsonutils.JSONObject, error) { return c.SubmitResizeDataVolume(ctx, "d", d) }},
		{"POST", "security-groups/g/rules", g, func() (string, jsonutils.JSONObject, error) { return c.SubmitAddSecurityGroupRule(ctx, "g", g) }},
	} {
		t.Run(tc.path, func(t *testing.T) {
			srv, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != tc.method || r.URL.Path != "/zstack/v1/"+tc.path || r.Header.Get("X-Job-UUID") != jobA {
					t.Error(r.Method, r.URL)
				}
				if tc.payload != nil {
					raw, _ := io.ReadAll(r.Body)
					want, _ := json.Marshal(tc.payload)
					var got, expected any
					if json.Unmarshal(raw, &got) != nil || json.Unmarshal(want, &expected) != nil || !reflect.DeepEqual(got, expected) {
						t.Error("payload mismatch")
					}
				}
				w.WriteHeader(202)
				fmt.Fprintf(w, `{"location":%q}`, jobBase+jobA)
			})
			c = srv
			loc, _, e := tc.submit()
			if e != nil || loc != jobBase+jobA || n.Load() != 1 {
				t.Fatal(loc, e)
			}
		})
	}
}

func TestTagFailureRedactsDetails(t *testing.T) {
	c, n := mockReply(t, 503, `{"error":{"code":"SYS.1006","details":"private-tag"}}`)
	var b param.CreateSystemTagsParam
	b.Params.ResourceType = "VmInstanceVO"
	b.Params.Tags = []string{"private-tag"}
	_, _, e := c.SubmitCreateSystemTags(context.Background(), "vm", b)
	if e == nil || strings.Contains(e.Error(), "private-tag") || n.Load() != 1 {
		t.Fatal("unexpected result")
	}
}

func TestTagBatchCardinality(t *testing.T) {
	ctx := context.Background()
	var tags param.CreateSystemTagsParam
	tags.Params.ResourceType = "VmInstanceVO"
	tags.Params.Tags = []string{"first"}
	c, n := mockReply(t, 200, `{"inventories":[{"uuid":"t1"}]}`)
	row, err := c.CreateSystemTags(ctx, "vm", tags)
	if err != nil || row.UUID != "t1" {
		t.Fatal(row, err)
	}
	tags.Params.Tags = append(tags.Params.Tags, "second")
	rows, err := c.CreateSystemTagsBatch(ctx, "vm", tags)
	if !errors.Is(err, ErrUnconfirmed) || len(rows) != 1 || n.Load() != 2 {
		t.Fatal(rows, err)
	}
}

func TestMetadataInvalidTargets(t *testing.T) {
	ctx := context.Background()
	c, n := mockReply(t, 204, "")
	_, _, e := c.SubmitCreateSystemTag(ctx, param.CreateSystemTagParam{})
	if e == nil {
		t.Error("missing tag fields")
	}
	_, _, e = c.SubmitUpdateSystemTag(ctx, "tag", param.UpdateSystemTagParam{})
	if e == nil {
		t.Error("empty tag")
	}
	_, _, e = c.SubmitSetVmHostname(ctx, "vm", param.SetVmHostnameParam{})
	if e == nil {
		t.Error("empty hostname")
	}
	_, _, e = c.SubmitDeleteUnusedSecurityGroup(ctx, "")
	if e == nil {
		t.Error("missing group")
	}
	_, _, e = c.SubmitDeleteSecurityGroup(ctx, "")
	if e == nil {
		t.Error("missing group on native delete")
	}
	var p param.ResizeRootVolumeParam
	empty := ""
	p.Params.VmInstanceUuid = &empty
	p.Params.Size = 100
	_, _, e = c.SubmitResizeRootVolume(ctx, "root", p)
	if e == nil || n.Load() != 0 {
		t.Fatal("invalid write", n.Load())
	}
	if e := validateTags([]string{"userdata::YQ"}); e != nil {
		t.Fatal(e)
	}
}
