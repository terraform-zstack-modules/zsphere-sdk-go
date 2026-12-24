package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

func TestVMResourceReceipts(t *testing.T) {
	const id = "1234567890abcdef1234567890abcdef"
	const job = "/zstack/v1/api-jobs/" + id
	ctx := WithJobUUID(context.Background(), id)
	var password param.ChangeVmPasswordParam
	password.Params.Account = "guest"
	password.Params.Password = "mock-value"
	var offering param.ChangeInstanceOfferingParam
	offering.Params.InstanceOfferingUuid = "new"
	type submit func(*ZSClient) (string, jsonutils.JSONObject, error)
	for _, tc := range []struct {
		name, method, path, body string
		call                     submit
	}{
		{"detach", "DELETE", "vm-instances/nics/nic?systemTags=releaseVmNicAfterDetachVmNic%3A%3Afalse", "", func(c *ZSClient) (string, jsonutils.JSONObject, error) { return c.SubmitDetachVmNic(ctx, "nic") }},
		{"legacy", "DELETE", "vm-instances/nics/nic?deleteMode=Permissive", "", func(c *ZSClient) (string, jsonutils.JSONObject, error) {
			return c.SubmitDetachL3NetworkFromVm(ctx, "nic", param.DeleteModePermissive)
		}},
		{"attach", "POST", "vm-instances/vm/nices/nic", `{"params":{}}`, func(c *ZSClient) (string, jsonutils.JSONObject, error) {
			return c.SubmitAttachVmNicToVm(ctx, "vm", "nic", param.AttachVmNicToVmParam{})
		}},
		{"delete", "DELETE", "nics/nic?deleteMode=Permissive", "", func(c *ZSClient) (string, jsonutils.JSONObject, error) {
			return c.SubmitDeleteVmNic(ctx, "nic", param.DeleteModePermissive)
		}},
		{"password", "PUT", "vm-instances/vm/actions", `{"changeVmPassword":{"account":"guest","password":"mock-value"}}`, func(c *ZSClient) (string, jsonutils.JSONObject, error) {
			return c.SubmitChangeVmPassword(ctx, "vm", password)
		}},
		{"offering", "PUT", "vm-instances/vm/actions", `{"changeInstanceOffering":{"instanceOfferingUuid":"new"}}`, func(c *ZSClient) (string, jsonutils.JSONObject, error) {
			return c.SubmitChangeInstanceOffering(ctx, "vm", offering)
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method == "GET" {
					if r.URL.Path != job || r.Header.Get("X-Job-UUID") != "" {
						t.Error("incorrect recovery query")
					}
					if tc.name == "password" || tc.name == "delete" {
						fmt.Fprint(w, `{}`)
						return
					}
					fmt.Fprint(w, `{"inventory":{"uuid":"vm"}}`)
					return
				}
				if r.Method != tc.method || r.URL.RequestURI() != "/zstack/v1/"+tc.path || r.Header.Get("X-Job-UUID") != id {
					t.Errorf("unexpected request %s %s", r.Method, r.URL)
				}
				if tc.body != "" {
					var got, want any
					if json.Unmarshal([]byte(tc.body), &want) != nil || json.NewDecoder(r.Body).Decode(&got) != nil || !reflect.DeepEqual(got, want) {
						t.Error("unexpected action envelope")
					}
				} else if r.ContentLength != 0 {
					t.Error("unexpected DELETE body")
				}
				w.Header().Set("Location", job)
				w.WriteHeader(202)
			})
			loc, _, err := tc.call(c)
			if err != nil || loc != job || n.Load() != 1 {
				t.Fatal(loc, err, n.Load())
			}
			result, err := c.QueryJob(context.Background(), id)
			if err != nil || result.State != JobSucceeded || n.Load() != 2 {
				t.Fatal(result.State, err)
			}
			c, n = mockReply(t, 202, `{"location":"/zstack/v1/api-jobs/different"}`)
			if l, _, e := tc.call(c); l != "" || !errors.Is(e, ErrUnconfirmed) || n.Load() != 1 {
				t.Fatal("untrusted receipt accepted or replayed", e)
			}
			c, n = mockReply(t, 200, `{"inventory":{"uuid":"resource"}}`)
			if l, event, e := tc.call(c); l != "" || e != nil || event == nil || !event.Contains("inventory") || n.Load() != 1 {
				t.Fatal("immediate event lost", e)
			}
			c, n = mockReply(t, 503, `{"error":{"code":"SYS.1006","details":"mock-value"}}`)
			if _, _, e := tc.call(c); e == nil || strings.Contains(e.Error(), password.Params.Password) || n.Load() != 1 {
				t.Fatal("failure was retried, ignored or exposed sensitive details")
			}
		})
	}
}

func TestVMResourceValidation(t *testing.T) {
	c, n := mockReply(t, 200, "{}")
	ctx := context.Background()
	check := func(_ string, _ jsonutils.JSONObject, err error) {
		t.Helper()
		if err == nil {
			t.Error("invalid input accepted")
		}
	}
	var p param.ChangeVmPasswordParam
	var o param.ChangeInstanceOfferingParam
	p.Params.Account = "guest"
	check(c.SubmitChangeVmPassword(ctx, "vm", p))
	p.Params.Account = ""
	p.Params.Password = "mock-value"
	check(c.SubmitChangeVmPassword(ctx, "vm", p))
	p.Params.Account = "guest"
	check(c.SubmitChangeInstanceOffering(ctx, "vm", o))
	o.Params.InstanceOfferingUuid = "new"
	check(c.SubmitDeleteVmNic(ctx, "nic", "Permissive&other=true"))
	for _, bad := range []string{"", "../nic", "nic?systemTags=bad"} {
		check(c.SubmitDetachVmNic(ctx, bad))
		check(c.SubmitAttachVmNicToVm(ctx, bad, "nic", param.AttachVmNicToVmParam{}))
		check(c.SubmitAttachVmNicToVm(ctx, "vm", bad, param.AttachVmNicToVmParam{}))
		check(c.SubmitDeleteVmNic(ctx, bad, param.DeleteModePermissive))
		check(c.SubmitChangeVmPassword(ctx, bad, p))
		check(c.SubmitChangeInstanceOffering(ctx, bad, o))
		invalid := o
		invalid.Params.InstanceOfferingUuid = bad
		check(c.SubmitChangeInstanceOffering(ctx, "vm", invalid))
	}
	if n.Load() != 0 {
		t.Fatalf("%d unexpected requests", n.Load())
	}
}

// A disconnected guest agent fails after acceptance. The caller must recover
// the original job and must never see guest credentials in the error.
func TestPasswordJobFailureAfterAcceptance(t *testing.T) {
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "PUT":
			w.WriteHeader(202)
			fmt.Fprintf(w, `{"location":%q}`, jobBase+jobA)
		case "GET":
			if r.URL.Path != jobBase+jobA {
				t.Error("wrong job")
			}
			w.WriteHeader(503)
			fmt.Fprint(w, `{"error":{"code":"VM.1011","details":"mock-private"}}`)
		default:
			t.Error("unexpected method")
		}
	})
	var p param.ChangeVmPasswordParam
	p.Params.Account = "guest"
	p.Params.Password = "mock-private"
	ctx := context.Background()
	loc, _, err := c.SubmitChangeVmPassword(WithJobUUID(ctx, jobA), "vm", p)
	if loc != jobBase+jobA || err != nil || n.Load() != 1 {
		t.Fatal("unexpected submission")
	}
	result, err := c.QueryJob(ctx, jobA)
	if err == nil || result.State != JobFailed || result.Code != "VM.1011" || strings.Contains(err.Error(), p.Params.Password) || n.Load() != 2 {
		t.Error("expected one failed job with redacted diagnostics")
	}
}

// Losing the response must never trigger a second, potentially destructive
// detach. A new client can reconcile using the UUID reserved before the write.
func TestDetachRecoveryAfterLostReceipt(t *testing.T) {
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case "DELETE":
			if r.URL.Query().Get("systemTags") != "releaseVmNicAfterDetachVmNic::false" || r.Header.Get("X-Job-UUID") != jobA {
				t.Error("missing retention or job ID")
			}
			w.Header().Set("Content-Length", "100")
			w.WriteHeader(http.StatusAccepted)
			fmt.Fprint(w, `{"location":`)
		case "GET":
			if r.URL.Path != jobBase+jobA {
				t.Error("wrong job")
			}
			fmt.Fprint(w, `{"inventory":{"uuid":"vm","vmNics":[{"uuid":"primary"}]}}`)
		default:
			t.Error("unexpected method")
		}
	})
	ctx := context.Background()
	if loc, _, e := c.SubmitDetachVmNic(WithJobUUID(ctx, jobA), "secondary"); loc != "" || !errors.Is(e, ErrUnconfirmed) || n.Load() != 1 {
		t.Fatal("lost response must be unconfirmed")
	}
	fresh := testReceiptClient(t, strings.TrimSuffix(c.getRequestURL("v1/api-jobs/"), jobBase))
	r, e := fresh.QueryJob(ctx, jobA)
	if e != nil || r.State != JobSucceeded || n.Load() != 2 {
		t.Fatal("failed recovery", e)
	}
}
