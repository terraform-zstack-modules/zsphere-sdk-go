package client

import (
	"context"
	"crypto/hmac"
	"crypto/sha1"
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

const jobA = "12345678123456781234567812345678"
const jobB = "abcdef0123456789abcdef0123456789"
const jobBase = "/zstack/v1/api-jobs/"

func TestSignedJobRoundTrips(t *testing.T) {
	for _, zone := range []*time.Location{nil, time.UTC} {
		var gets atomic.Int32
		c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
			date := r.Header.Get("Date")
			mac := hmac.New(sha1.New, []byte("synthetic-secret"))
			fmt.Fprintf(mac, "%s\n%s\n%s", r.Method, date, strings.TrimPrefix(r.URL.Path, "/zstack"))
			if date == "" || r.Header.Get("Authorization") != "ZStack synthetic-access:"+base64.StdEncoding.EncodeToString(mac.Sum(nil)) {
				t.Error("incorrect signature")
			}
			if r.Method == "PUT" {
				if r.Header.Get("X-Job-UUID") != jobA {
					t.Error("missing UUID")
				}
				w.WriteHeader(202)
				fmt.Fprintf(w, `{"location":%q}`, jobBase+jobA)
				return
			}
			if r.Method != "GET" || r.URL.Path != jobBase+jobA || r.Header.Get("X-Job-UUID") != "" {
				t.Error("invalid poll")
			}
			if gets.Add(1) == 1 {
				w.WriteHeader(202)
				fmt.Fprint(w, "{}")
				return
			}
			fmt.Fprint(w, `{"inventory":{"uuid":"vm"}}`)
		})
		if zone == nil {
			c.ZSConfig.WithAPITransport("", nil)
		}
		c = NewZSClient(c.ZSConfig.WithAccessKeyTimeZone(zone).RetryInterval(0))
		ctx := WithJobUUID(context.Background(), jobA)
		vm, e := c.RebootVmInstance(ctx, "vm", param.RebootVmInstanceParam{})
		if e != nil || vm.UUID != "vm" {
			t.Fatal(e)
		}
		var row map[string]string
		if e = c.Wait(ctx, jobBase+jobA, "inventory", &row); e != nil || row["uuid"] != "vm" {
			t.Fatal(e)
		}
		if _, e = c.QueryJob(ctx, jobA); e != nil || n.Load() != 5 {
			t.Fatal(e, n.Load())
		}
	}
}
func TestIsolatedJobIDs(t *testing.T) {
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		id := r.Header.Get("X-Job-UUID")
		if id == "" || !strings.Contains(r.URL.Path, "/"+id+"/") {
			t.Error("leaked UUID")
		}
		w.WriteHeader(204)
	})
	for _, id := range []string{"", "abc", strings.Repeat("g", 32), jobA + "0"} {
		if _, _, e := c.SubmitRebootVmInstance(WithJobUUID(context.Background(), id), "vm", param.RebootVmInstanceParam{}); e == nil {
			t.Error("accepted invalid UUID")
		}
	}
	var wg sync.WaitGroup
	for _, id := range []string{jobA, jobB} {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, e := c.SubmitRebootVmInstance(WithJobUUID(context.Background(), id), id, param.RebootVmInstanceParam{}); e != nil {
				t.Error(e)
			}
		}()
	}
	wg.Wait()
	if n.Load() != 2 {
		t.Fatal(n.Load())
	}
}
func TestTrustedJobTarget(t *testing.T) {
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) { http.Redirect(w, r, jobBase+jobB, 307) })
	ctx := context.Background()
	for _, loc := range []string{"https://foreign.invalid" + jobBase + jobA, "//other" + jobBase + jobA, "/zstack/v1/vm-instances/x", jobBase + "../bad", jobBase + "x%2fy", jobBase + "x?x", jobBase + "x#x"} {
		if c.Wait(ctx, loc, "", nil) == nil {
			t.Error(loc)
		}
	}
	if n.Load() != 0 {
		t.Fatal("unsafe follow")
	}
	if _, e := c.QueryJob(ctx, jobA); e == nil || n.Load() != 1 {
		t.Fatal("redirect followed")
	}
	canceled, cancel := context.WithCancel(ctx)
	cancel()
	if c.Wait(canceled, jobBase+jobA, "", nil) == nil || n.Load() != 1 {
		t.Fatal("ignored cancellation")
	}
}
func TestVerifiedTLS(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, `{"inventory":{"uuid":"x"}}`) }))
	defer s.Close()
	cfg := testReceiptClient(t, strings.Replace(s.URL, "https:", "http:", 1)).ZSConfig
	trusted := s.Client().Transport.(*http.Transport)
	c := NewZSClient(cfg.WithAPITransport("https", trusted))
	if _, err := c.QueryJob(context.Background(), jobA); err != nil {
		t.Fatal(err)
	}
	if c.Wait(context.Background(), strings.Replace(s.URL, "https:", "http:", 1)+jobBase+jobA, "", nil) == nil {
		t.Fatal("downgrade")
	}
	if _, err := NewZSClient(cfg.WithAPITransport("https", nil)).QueryJob(context.Background(), jobA); err == nil {
		t.Fatal("untrusted certificate")
	}
	cfg.hostname = "localhost"
	if _, err := NewZSClient(cfg.WithAPITransport("https", trusted)).QueryJob(context.Background(), jobA); err == nil {
		t.Fatal("wrong hostname")
	}
}

func TestCancelDuringPoll(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	entered := make(chan struct{}, 1)
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(202); entered <- struct{}{} })
	c.RetryInterval(60)
	done := make(chan error, 1)
	go func() { done <- c.Wait(ctx, jobBase+jobA, "", nil) }()
	select {
	case <-entered:
		cancel()
	case <-time.After(2 * time.Second):
		t.Fatal("poll not started")
	}
	select {
	case err := <-done:
		if err == nil || n.Load() != 1 {
			t.Fatal(err, n.Load())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("retry did not stop")
	}
}

func TestReadOnlyAndRedactedFailure(t *testing.T) {
	c, n := mockReply(t, 503, `{"error":{"code":"SYS.1006","details":"private-data"}}`)
	ctx := context.Background()
	cfg := c.ZSConfig.Debug(true).ReadOnly(true)
	if _, _, err := NewZSClient(cfg).SubmitDeleteSecurityGroupRule(ctx, "rule"); err == nil || n.Load() != 0 {
		t.Fatal("read-only write")
	}
	c = NewZSClient(cfg.ReadOnly(false))
	err := c.Post(ctx, "v1/volumes/data", map[string]string{"name": "private-data"}, nil)
	if err == nil || strings.Contains(err.Error(), "private-data") || strings.Contains(err.Error(), "synthetic-secret") || n.Load() != 1 {
		t.Fatal(err)
	}
}
