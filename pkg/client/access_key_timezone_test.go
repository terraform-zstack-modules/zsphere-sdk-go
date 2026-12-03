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
	"sync/atomic"
	"testing"
	"time"
	_ "time/tzdata"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestAccessKeyDateUsesClientLocation(t *testing.T) {
	berlin, err := time.LoadLocation("Europe/Berlin")
	if err != nil {
		t.Fatal(err)
	}
	config := DefaultZSConfig("manager.example.test")
	utc := NewZSClient(config.WithAccessKeyTimeZone(time.UTC))
	regional := NewZSClient(config.WithAccessKeyTimeZone(berlin))
	local := NewZSClient(config.WithAccessKeyTimeZone(nil))
	winter := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	summer := winter.AddDate(0, 6, 0)
	for _, tc := range []struct {
		client   *ZSClient
		instant  time.Time
		expected string
	}{
		{utc, winter, "Fri, 02 Jan 2026 03:04:05 GMT"},
		{regional, winter, "Fri, 02 Jan 2026 04:04:05 CET"},
		{regional, summer, "Thu, 02 Jul 2026 05:04:05 CEST"},
		{local, winter, formatDateForZStack(winter.Local())},
	} {
		if actual := tc.client.accessKeyDate(tc.instant); actual != tc.expected {
			t.Errorf("Date = %q, want %q", actual, tc.expected)
		}
	}
}

func TestAccessKeyTimeZoneSignsSubmissionAndPolling(t *testing.T) {
	const vm = "81000000000000000000000000000001"
	const location = "/zstack/v1/api-jobs/synthetic-timezone"
	var polls atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		date := r.Header.Get("Date")
		parsed, err := time.Parse(http.TimeFormat, date)
		mac := hmac.New(sha1.New, []byte("synthetic-secret"))
		fmt.Fprintf(mac, "%s\n%s\n%s", r.Method, date, strings.TrimPrefix(r.URL.EscapedPath(), "/zstack"))
		expected := "ZStack synthetic-access:" + base64.StdEncoding.EncodeToString(mac.Sum(nil))
		if err != nil || time.Since(parsed).Abs() > time.Minute || r.Header.Get("Authorization") != expected {
			t.Errorf("incorrect Date or signature for %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusForbidden)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		switch {
		case r.Method == http.MethodPut && r.URL.Path == "/zstack/v1/vm-instances/"+vm+"/actions":
			w.WriteHeader(http.StatusAccepted)
			fmt.Fprintf(w, `{"location":%q}`, location)
		case r.Method == http.MethodGet && r.URL.Path == location:
			if polls.Add(1) == 1 {
				w.WriteHeader(http.StatusAccepted)
				return
			}
			fmt.Fprintf(w, `{"inventory":{"uuid":%q}}`, vm)
		default:
			t.Errorf("unexpected SDK request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()
	config := testReceiptClient(t, server.URL).ZSConfig.WithAccessKeyTimeZone(time.UTC).RetryInterval(0)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	inventory, err := NewZSClient(config).RebootVmInstance(ctx, vm, param.RebootVmInstanceParam{})
	if err != nil || inventory == nil || inventory.UUID != vm || polls.Load() != 2 {
		t.Fatalf("reboot did not return the exact inventory after two polls: %v (%d polls)", err, polls.Load())
	}
}
