package client

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestReceiptSources(t *testing.T) {
	a, b := jobBase+jobA, jobBase+jobB
	for _, tc := range []struct {
		header, body string
		ok           bool
	}{
		{a, "", true}, {"", a, true}, {a, a, true}, {"", "", false}, {a, b, false}, {b, "", false}, {"", b, false}, {"", "http://outside.invalid" + a, false}, {"", "/not-a-job", false},
	} {
		c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
			if tc.header != "" {
				w.Header().Set("Location", tc.header)
			}
			w.WriteHeader(202)
			if tc.body != "" {
				fmt.Fprintf(w, `{"location":%q,"apiTimeout":5000}`, tc.body)
			}
		})
		ctx := WithJobUUID(context.Background(), jobA)
		loc, _, err := c.SubmitRebootVmInstance(ctx, "vm", param.RebootVmInstanceParam{})
		if !tc.ok {
			var conflict *ReceiptError
			if !errors.As(err, &conflict) || conflict.Status != 202 || conflict.RequestedUUID != jobA {
				t.Fatal("missing receipt evidence", err)
			}
		}
		if tc.ok && (loc != a || err != nil) || !tc.ok && (!errors.Is(err, ErrUnconfirmed) || loc != "") || n.Load() != 1 {
			t.Errorf("R6 %v: %s %v", tc, loc, err)
		}
	}
	c, n := mockReply(t, 200, `{"inventory":{"uuid":"vm"}}`)
	loc, body, err := c.SubmitRebootVmInstance(context.Background(), "vm", param.RebootVmInstanceParam{})
	if err != nil || loc != "" || !body.Contains("inventory") || n.Load() != 1 {
		t.Fatal(loc, body, err)
	}
}
func TestSingleQueryClassification(t *testing.T) {
	for _, tc := range []struct {
		status int
		body   string
		state  JobState
	}{
		{202, "{}", JobProcessing}, {200, `{"inventory":[{"uuid":"vm"}]}`, JobSucceeded}, {200, `{"inventory":{"uuid":"vm"}}`, JobSucceeded},
		{503, `{"error":{"code":"SYS.1001","details":"private"}}`, JobFailed}, {404, "expired", JobExpired}, {503, "proxy private", JobUnknown}, {200, "broken", JobUnknown}, {200, "null", JobUnknown}, {200, `{"location":"bad"}`, JobUnknown},
	} {
		c, n := mockReply(t, tc.status, tc.body)
		r, e := c.QueryJob(context.Background(), jobA)
		if r.State != tc.state || r.Status != tc.status || n.Load() != 1 || (e == nil) != (tc.state == JobProcessing || tc.state == JobSucceeded) {
			t.Fatal(tc, r, e)
		}
		if e != nil && strings.Contains(e.Error(), "private") {
			t.Fatal("sensitive diagnostic")
		}
		if r.State == JobFailed && r.Code != "SYS.1001" {
			t.Fatal(r)
		}
		if r.State == JobSucceeded {
			var out any
			if r.Decode("inventory", &out) != nil || out == nil || r.Decode("missing", &out) == nil {
				t.Fatal("invalid event")
			}
		}
	}
	c, _ := mockReply(t, 200, "{}")
	if c.Wait(context.Background(), jobBase+jobA, "inventory", new(map[string]string)) == nil {
		t.Fatal("empty inventory accepted")
	}
}
func TestRestartAfterDisconnect(t *testing.T) {
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PUT":
			if r.Header.Get("X-Job-UUID") != jobA {
				t.Error("wrong ID")
			}
			conn, _, err := w.(http.Hijacker).Hijack()
			if err != nil {
				t.Error(err)
				return
			}
			conn.Close()
		case "GET":
			if r.URL.Path != jobBase+jobA {
				t.Error(r.URL)
			}
			fmt.Fprint(w, `{"inventory":{"uuid":"vm"}}`)
		default:
			t.Error(r.Method)
		}
	})
	ctx := context.Background()
	if _, _, err := c.SubmitRebootVmInstance(WithJobUUID(ctx, jobA), "vm", param.RebootVmInstanceParam{}); !errors.Is(err, ErrUnconfirmed) {
		t.Fatal(err)
	}
	result, e := NewZSClient(c.ZSConfig).QueryJob(ctx, jobA)
	if e != nil || result.State != JobSucceeded || n.Load() != 2 {
		t.Fatal(result, e, n.Load())
	}
}
func TestNoRetryOnTimeoutOrDuplicate(t *testing.T) {
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) { <-r.Context().Done() })
	ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
	defer cancel()
	if r, e := c.QueryJob(ctx, jobA); !errors.Is(e, context.DeadlineExceeded) || r.State != JobUnknown || n.Load() != 1 {
		t.Fatal(r, e)
	}
	c, n = mockReply(t, 400, `{"error":{"code":"DUPLICATE","details":"private"}}`)
	_, _, e := c.SubmitRebootVmInstance(WithJobUUID(context.Background(), jobA), "vm", param.RebootVmInstanceParam{})
	if e == nil || strings.Contains(e.Error(), "private") || n.Load() != 1 {
		t.Fatal(e)
	}
}

func TestCreateDiskSources(t *testing.T) {
	ctx := context.Background()
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		raw, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(raw), `"diskAOs"`) || strings.Contains(string(raw), "dataDiskSizes") || r.URL.Path != "/zstack/v1/vm-instances" {
			t.Error(string(raw))
		}
		fmt.Fprint(w, `{"inventory":{"uuid":"created"}}`)
	})
	root, img := "root", "image"
	boot := param.DiskAOParam{Boot: true, TemplateUuid: &root}
	disk := param.DiskAOParam{TemplateUuid: &img}
	for _, p := range []param.CreateVmInstanceParamDetail{
		{DataDiskSizes: []int64{4}},
		{DiskAOs: []param.DiskAOParam{disk}},
		{DiskAOs: []param.DiskAOParam{boot, boot}},
		{DiskAOs: []param.DiskAOParam{boot, {}}},
		{DiskAOs: []param.DiskAOParam{boot, {Size: 10, TemplateUuid: &img}}},
		{DiskAOs: []param.DiskAOParam{boot, disk}, DataDiskOfferingUuids: []string{"duplicate"}},
		{DiskAOs: []param.DiskAOParam{boot}, ImageUuid: &img},
	} {
		if _, _, e := c.SubmitCreateVmInstance(ctx, param.CreateVmInstanceParam{Params: p}); e == nil {
			t.Error("invalid disk accepted")
		}
	}
	var p param.CreateVmInstanceParam
	p.Params.DiskAOs = []param.DiskAOParam{boot, disk, {Size: 10}}
	if _, _, e := c.SubmitCreateVmInstance(ctx, p); e != nil || n.Load() != 1 {
		t.Fatal(e, n.Load())
	}
}
func TestSingleSnapshotAndPartialImage(t *testing.T) {
	ctx := context.Background()
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "DELETE" || r.URL.Path != "/zstack/v1/volume-snapshots/snap" || r.URL.Query().Get("scope") != "single" || r.URL.Query().Get("deleteMode") != "Permissive" {
			t.Error(r.URL)
		}
		w.WriteHeader(204)
	})
	if _, _, e := c.SubmitDeleteSingleVolumeSnapshot(ctx, "snap"); e != nil || n.Load() != 1 {
		t.Fatal(e)
	}
	for _, body := range []string{`{"inventory":{"uuid":"img"},"failures":[{"backupStorageUuid":"store"}]}`, `{"inventory":{}}`, `{"inventory":{"uuid":"img"}}`} {
		c, n := mockReply(t, 200, body)
		a, e := c.CreateRootVolumeTemplateFromVolumeSnapshot(ctx, "s", param.CreateRootVolumeTemplateFromVolumeSnapshotParam{Params: param.CreateRootVolumeTemplateFromVolumeSnapshotParamDetail{Name: "image", BackupStorageUuids: []string{"store"}}})
		b, f := c.CreateDataVolumeTemplateFromVolumeSnapshot(ctx, "s", param.CreateDataVolumeTemplateFromVolumeSnapshotParam{Params: param.CreateDataVolumeTemplateFromVolumeSnapshotParamDetail{Name: "image", BackupStorageUuids: []string{"store"}}})
		if strings.Contains(body, "failures") {
			for _, err := range []error{e, f} {
				var partial *PartialImageError
				if !errors.As(err, &partial) || partial.Failures[0].BackupStorageUuid != "store" {
					t.Fatal(err)
				}
			}
		} else if strings.Contains(body, "uuid") {
			if e != nil || f != nil || a.UUID != "img" || b.UUID != "img" {
				t.Fatal(e, f)
			}
		} else if e == nil || f == nil {
			t.Error("missing image")
		}
		if n.Load() != 2 {
			t.Error("replayed image creation")
		}
	}
}

func TestLifecycleReceipts(t *testing.T) {
	var sequence int
	next := func() context.Context {
		sequence++
		return WithJobUUID(context.Background(), fmt.Sprintf("%032x", sequence))
	}
	requests := make(chan string, 20)
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Job-UUID")
		if !uuidPattern.MatchString(id) {
			t.Error("expected write UUID")
		}
		raw, _ := io.ReadAll(r.Body)
		requests <- r.Method + " " + r.URL.Path + " " + string(raw)
		w.WriteHeader(202)
		fmt.Fprintf(w, `{"location":%q}`, jobBase+id)
	})
	check := func(method, path, action string) func(string, any, error) {
		return func(loc string, _ any, err error) {
			t.Helper()
			if err != nil || loc != jobBase+fmt.Sprintf("%032x", sequence) {
				t.Fatal(loc, err)
			}
			got := <-requests
			if !strings.HasPrefix(got, method+" /zstack/v1/"+path+" ") || !strings.Contains(got, action) {
				t.Fatal(got)
			}
		}
	}
	check("PUT", "vm-instances/vm/actions", "startVmInstance")(c.SubmitStartVmInstance(next(), "vm", param.StartVmInstanceParam{}))
	check("PUT", "vm-instances/vm/actions", "stopVmInstance")(c.SubmitStopVmInstance(next(), "vm", param.StopVmInstanceParam{}))
	check("DELETE", "vm-instances/vm", "")(c.SubmitDestroyVmInstance(next(), "vm", param.DeleteModePermissive))
	check("POST", "volumes/disk/vm-instances/vm", "")(c.SubmitAttachDataVolumeToVm(next(), "disk", "vm", param.AttachDataVolumeToVmParam{}))
	check("DELETE", "volumes/disk/vm-instances", "")(c.SubmitDetachDataVolumeFromVm(next(), "disk", "vm"))
	check("POST", "volumes/disk/volume-snapshots", "")(c.SubmitCreateVolumeSnapshot(next(), "disk", param.CreateVolumeSnapshotParam{}))
	check("PUT", "volume-snapshots/snap/actions", "revertVolumeFromSnapshot")(c.SubmitRevertVolumeFromSnapshot(next(), "snap", param.RevertVolumeFromSnapshotParam{}))
	check("POST", "security-groups/g/l3-networks/net", "")(c.SubmitAttachSecurityGroupToL3Network(next(), "g", "net"))
	check("POST", "security-groups/g/vm-instances/nics", "vmNicUuids")(c.SubmitAddVmNicToSecurityGroup(next(), "g", "nic"))
	check("DELETE", "security-groups/g/vm-instances/nics", "")(c.SubmitRemoveVmNicFromSecurityGroup(next(), "g", "nic"))
	check("DELETE", "security-groups/g/l3-networks/net", "")(c.SubmitDetachSecurityGroupFromL3Network(next(), "g", "net"))
	if n.Load() != 11 {
		t.Error(n.Load())
	}
}
