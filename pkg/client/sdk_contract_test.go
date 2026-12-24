package client_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"sync/atomic"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/client"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// This file also runs from an independent consumer module.
func TestPublicSubmissionContracts(t *testing.T) {
	const id = "1234567890abcdef1234567890abcdef"
	const location = "/zstack/v1/api-jobs/" + id
	var writes, reads atomic.Int32
	type call func() (string, jsonutils.JSONObject, error)
	var c *client.ZSClient
	ctx := client.WithJobUUID(context.Background(), id)
	var nic param.CreateVmNicParam
	nic.Params.L3NetworkUuid = "network"
	var refs param.SetVmNicSecurityGroupParam
	refs.Params.Refs = []param.SetVmNicSecurityGroup_VmNicSecurityGroupRefAOParam{{SecurityGroupUuid: "group", Priority: 1}}
	var rule param.ChangeSecurityGroupRuleStateParam
	rule.Params.State = "Enabled"
	rule.Params.RuleUuids = []string{"rule"}
	var change param.ChangeVmImageParam
	change.Params.ImageUuid = "image"
	var template param.CreateDataVolumeFromVolumeTemplateParam
	template.Params.PrimaryStorageUuid = "store"
	template.Params.Name = "data"
	var snap param.CreateDataVolumeFromVolumeSnapshotParam
	snap.Params.Name = "data"
	var root param.CreateRootVolumeTemplateFromRootVolumeParam
	root.Params.Name = "image"
	var image param.CreateRootVolumeTemplateFromVolumeSnapshotParam
	image.Params.Name = "image"
	image.Params.BackupStorageUuids = []string{"store"}
	cases := []struct {
		method, path, key string
		invoke            call
	}{
		{"POST", "nics", "params", func() (string, jsonutils.JSONObject, error) { return c.SubmitCreateVmNic(ctx, nic) }},
		{"PUT", "security-groups/nics/nic/actions", "setVmNicSecurityGroup", func() (string, jsonutils.JSONObject, error) { return c.SubmitSetVmNicSecurityGroup(ctx, "nic", refs) }},
		{"PUT", "security-groups/group/rules/state/actions", "changeSecurityGroupRuleState", func() (string, jsonutils.JSONObject, error) {
			return c.SubmitChangeSecurityGroupRuleState(ctx, "group", rule)
		}},
		{"PUT", "vm-instances/vm/actions", "changeVmImage", func() (string, jsonutils.JSONObject, error) { return c.SubmitChangeVmImage(ctx, "vm", change) }},
		{"POST", "volumes/data/from/data-volume-templates/image", "params", func() (string, jsonutils.JSONObject, error) {
			return c.SubmitCreateDataVolumeFromVolumeTemplate(ctx, "image", template)
		}},
		{"POST", "volumes/data/from/volume-snapshots/snap", "params", func() (string, jsonutils.JSONObject, error) {
			return c.SubmitCreateDataVolumeFromVolumeSnapshot(ctx, "snap", snap)
		}},
		{"POST", "images/root-volume-templates/from/volumes/vol", "params", func() (string, jsonutils.JSONObject, error) {
			return c.SubmitCreateRootVolumeTemplateFromRootVolume(ctx, "vol", root)
		}},
		{"POST", "images/root-volume-templates/from/volume-snapshots/snap", "params", func() (string, jsonutils.JSONObject, error) {
			return c.SubmitCreateRootVolumeTemplateFromVolumeSnapshot(ctx, "snap", image)
		}},
	}
	for _, tc := range cases {
		t.Run(tc.path, func(t *testing.T) {
			writes.Store(0)
			reads.Store(0)
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" {
					reads.Add(1)
					if r.URL.Path != location || r.Header.Get("X-Job-UUID") != "" {
						t.Error("invalid job query")
					}
					fmt.Fprint(w, `{"inventory":{"uuid":"resource"},"failures":[{"backupStorageUuid":"store"}]}`)
					return
				}
				writes.Add(1)
				var body map[string]map[string]any
				if r.Method != tc.method || r.URL.Path != "/zstack/v1/"+tc.path || r.Header.Get("X-Job-UUID") != id || json.NewDecoder(r.Body).Decode(&body) != nil || len(body[tc.key]) == 0 {
					t.Errorf("request %s %s %v", r.Method, r.URL, body)
				}
				w.WriteHeader(202)
				fmt.Fprintf(w, `{"location":%q}`, location)
			}))
			defer server.Close()
			u, _ := url.Parse(server.URL)
			port, _ := strconv.Atoi(u.Port())
			cfg := client.NewZSConfig(u.Hostname(), port, "zstack").AccessKey("mock", "mock")
			c = client.NewZSClient(cfg)
			loc, _, err := tc.invoke()
			if err != nil || loc != location || reads.Load() != 0 || writes.Load() != 1 {
				t.Fatalf("unexpected submission %s %v", loc, err)
			}
			result, e := client.NewZSClient(cfg).QueryJob(context.Background(), id)
			if e != nil || result.State != client.JobSucceeded || reads.Load() != 1 || writes.Load() != 1 || !result.Event.Contains("failures") {
				t.Fatal(e, result)
			}
		})
	}
}

func TestPublicReadbackContracts(t *testing.T) {
	var c *client.ZSClient
	ctx := context.Background()
	q := param.NewQueryParam()
	q.AddQ("uuid=resource")
	for _, tc := range []struct {
		path string
		call func() error
	}{
		{"zones", func() error { _, err := c.QueryZone(ctx, &q); return err }},
		{"clusters", func() error { _, err := c.QueryCluster(ctx, &q); return err }},
		{"instance-offerings", func() error { _, err := c.QueryInstanceOffering(ctx, &q); return err }},
		{"l3-networks/port-group", func() error { _, err := c.QueryPortGroup(ctx, &q); return err }},
		{"l3-networks", func() error { _, err := c.QueryL3Network(ctx, &q); return err }},
		{"security-groups", func() error { _, err := c.QuerySecurityGroup(ctx, &q); return err }},
		{"security-groups/vm-instances/nics", func() error { _, err := c.QueryVmNicInSecurityGroup(ctx, &q); return err }},
		{"vm-instances", func() error { _, err := c.QueryVmInstance(ctx, &q); return err }},
		{"vm-instances/nics", func() error { _, err := c.QueryVmNic(ctx, &q); return err }},
		{"volumes", func() error { _, err := c.QueryVolume(ctx, &q); return err }},
		{"volume-snapshots", func() error { _, err := c.QueryVolumeSnapshot(ctx, &q); return err }},
		{"images", func() error { _, err := c.QueryImage(ctx, &q); return err }},
	} {
		t.Run(tc.path, func(t *testing.T) {
			var calls atomic.Int32
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				calls.Add(1)
				if r.Method != "GET" || r.URL.Path != "/zstack/v1/"+tc.path || r.URL.Query().Get("q") != "uuid=resource" {
					t.Error(r.Method, r.URL)
				}
				fmt.Fprint(w, `{"inventories":[{"uuid":"resource"}]}`)
			}))
			defer s.Close()
			u, _ := url.Parse(s.URL)
			port, _ := strconv.Atoi(u.Port())
			c = client.NewZSClient(client.NewZSConfig(u.Hostname(), port, "zstack").AccessKey("mock", "mock"))
			if err := tc.call(); err != nil || calls.Load() != 1 {
				t.Fatal(err, calls.Load())
			}
		})
	}
}
