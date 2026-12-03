package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestCloneVmInstanceOmitsUnspecifiedGuestCustomization(t *testing.T) {
	const vmUUID = "82000000000000000000000000000001"
	const cloneName = "synthetic-clone"
	strategy := "CreateStopped"
	hostname := "synthetic-guest"
	for _, test := range []struct {
		name   string
		legacy bool
		custom param.VmCustomSpecificationStructParam
	}{
		{name: "submit default"},
		{name: "legacy default", legacy: true},
		{name: "submit customized", custom: param.VmCustomSpecificationStructParam{Hostname: &hostname}},
		{name: "legacy customized", legacy: true, custom: param.VmCustomSpecificationStructParam{Hostname: &hostname}},
	} {
		t.Run(test.name, func(t *testing.T) {
			full := false
			var requests int
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				requests++
				if r.Method != http.MethodPut || r.URL.Path != "/zstack/v1/vm-instances/"+vmUUID+"/actions" {
					t.Errorf("unexpected clone route: %s %s", r.Method, r.URL.Path)
				}
				var body map[string]struct {
					Names    []string        `json:"names"`
					Strategy string          `json:"strategy"`
					Full     *bool           `json:"full"`
					Custom   json.RawMessage `json:"vmCustomSpecification"`
				}
				if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
					t.Errorf("decode clone request: %v", err)
					w.WriteHeader(http.StatusBadRequest)
					return
				}
				clone := body["cloneVmInstance"]
				if len(clone.Names) != 1 || clone.Names[0] != cloneName || clone.Strategy != strategy || clone.Full == nil || *clone.Full {
					t.Errorf("clone request lost its name, strategy or explicit false full flag: %+v", clone)
				}
				if test.custom.Hostname == nil {
					if clone.Custom != nil {
						t.Errorf("clone sent unspecified guest customization: %s", clone.Custom)
					}
				} else {
					var custom struct {
						Hostname string `json:"hostname"`
					}
					if err := json.Unmarshal(clone.Custom, &custom); err != nil || custom.Hostname != hostname {
						t.Errorf("clone lost supplied guest customization: %s (%v)", clone.Custom, err)
					}
				}
				w.Header().Set("Content-Type", "application/json")
				_, _ = w.Write([]byte(`{}`))
			}))
			params := param.CloneVmInstanceParam{Params: param.CloneVmInstanceParamDetail{
				Names: []string{cloneName}, Strategy: &strategy, Full: &full, VmCustomSpecification: test.custom,
			}}
			cli := testReceiptClient(t, server.URL)
			var err error
			if test.legacy {
				_, err = cli.CloneVmInstance(context.Background(), vmUUID, params)
			} else {
				_, _, err = cli.SubmitCloneVmInstance(context.Background(), vmUUID, params)
			}
			server.Close()
			if err != nil || requests != 1 {
				t.Fatalf("expected one successful clone submission, got %d (%v)", requests, err)
			}
		})
	}
}
