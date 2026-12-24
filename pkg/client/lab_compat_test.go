package client

import (
	"context"
	"errors"
	"fmt"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"net/http"
	"testing"
	"time"
)

func TestManagementDates(t *testing.T) {
	c, n := mockReply(t, 200, `{"inventory":[{"vmNicUuid":"nic","priority":1,"securityGroupUuid":"A","createDate":"Dec 23, 2026 11:23:29 AM","lastOpDate":"2026-12-23T03:23:29Z"}]}`)
	refs, err := c.SetVmNicSecurityGroups(context.Background(), "nic", groupParams())
	if err != nil || len(refs) != 1 || refs[0].CreateDate.IsZero() || !refs[0].CreateDate.Equal(refs[0].LastOpDate) || n.Load() != 1 {
		t.Fatal(refs, err)
	}
	var nested []struct {
		Items []struct {
			CreateDate time.Time
			Size       int64
		}
	}
	if DecodeInventory([]byte(`[{"items":[{"createDate":"Dec 1, 2026 12:00:00 PM","size":9007199254740993}]}]`), &nested) != nil || nested[0].Items[0].Size != 9007199254740993 {
		t.Fatal(nested)
	}
	if DecodeInventory([]byte(`[{"items":[{"createDate":"bad"}]}]`), &nested) == nil {
		t.Fatal("malformed date accepted")
	}
}
func TestVIPReceiptAndClock(t *testing.T) {
	const host = "http://node.invalid:8080"
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") == "" {
			t.Error("missing signature")
		}
		if date, e := time.Parse(time.RFC1123Z, r.Header.Get("Date")); e != nil || time.Since(date).Abs() > time.Minute || date.Format("-0700") != "+0800" {
			t.Error(date, e)
		}
		if r.Method != "GET" || r.URL.Path == jobBase+jobA && r.Header.Get("X-Job-UUID") != "" {
			w.Header().Set("Location", host+jobBase+jobA)
			w.WriteHeader(202)
			fmt.Fprintf(w, `{"location":%q}`, host+jobBase+jobA)
			return
		}
		if r.URL.Path != jobBase+jobA {
			t.Error(r.URL)
		}
		fmt.Fprint(w, `{"inventory":{"uuid":"vm"}}`)
	})
	c = NewZSClient(c.ZSConfig.WithJobReceiptOrigins(host).WithManagementTimeZone(time.FixedZone("management", 28800)))
	ctx := WithJobUUID(context.Background(), jobA)
	loc, _, err := c.SubmitRebootVmInstance(ctx, "vm", param.RebootVmInstanceParam{})
	if err != nil || loc != c.getRequestURL("v1/api-jobs/"+jobA) || c.Wait(ctx, loc, "inventory", new(map[string]string)) != nil || n.Load() != 2 {
		t.Fatal(err, loc, n.Load())
	}
	for _, bad := range []string{host + jobBase + jobB, host + jobBase + jobA + "?", host + ".bad" + jobBase + jobA, host + jobBase + jobA + "#", "http://u@node.invalid:8080" + jobBase + jobA} {
		if _, e := c.receiptID(bad, jobA); e == nil {
			t.Error(bad)
		}
	}
	if _, _, e := c.SubmitRebootVmInstance(context.Background(), "vm", param.RebootVmInstanceParam{}); e == nil || n.Load() != 3 {
		t.Fatal("unbound job")
	}
	if c.Wait(ctx, host+jobBase+jobA, "inventory", nil) == nil || n.Load() != 3 {
		t.Fatal("foreign target")
	}
	c, n = mockReply(t, 403, "requestTimeTooSkewed")
	if _, _, err = c.SubmitRebootVmInstance(ctx, "vm", param.RebootVmInstanceParam{}); !errors.Is(err, ErrClockSkew) || n.Load() != 1 {
		t.Fatal(err, n.Load())
	}
}

func TestManagementJobIdentity(t *testing.T) {
	const origin = "http://mn.invalid:8080"
	for _, conflict := range []bool{false, true} {
		c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
			if r.Method != "GET" || r.URL.Path != jobBase+jobA {
				t.Error(r.Method, r.URL)
			}
			id := jobA
			if conflict {
				id = jobB
			}
			w.Header().Set("Location", origin+jobBase+id)
			w.WriteHeader(202)
			fmt.Fprintf(w, `{"location":%q}`, origin+jobBase+jobA)
		})
		c = NewZSClient(c.ZSConfig.WithJobReceiptOrigins(origin))
		job, e := c.QueryJob(context.Background(), jobA)
		if (e != nil) != conflict || (!conflict && job.State != JobProcessing) || n.Load() != 1 {
			t.Fatal(job, e)
		}
	}
	c, n := mockReply(t, 200, `{"inventory":{"uuid":"assigned","l3NetworkUuid":"network","createDate":"Dec 23, 2026 11:23:29 AM"}}`)
	job, e := c.QueryJob(context.Background(), jobA)
	var nic struct {
		UUID, L3NetworkUuid string
		CreateDate          time.Time
	}
	if e != nil || job.Decode("inventory", &nic) != nil || nic.UUID != "assigned" || nic.L3NetworkUuid != "network" || nic.CreateDate.IsZero() || n.Load() != 1 {
		t.Fatal(nic, e)
	}
}
