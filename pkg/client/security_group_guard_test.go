package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"testing"

	sdkerrors "github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/errors"
)

func TestGroupReferenceGuard(t *testing.T) {
	for _, tc := range []struct {
		name, nics, rules string
		want              error
		count             int32
	}{
		{"member", `{"inventories":[{"vmNicUuid":"nic"}]}`, "", ErrSecurityGroupInUse, 1},
		{"rule", `{"inventories":[]}`, `{"inventories":[{"remoteSecurityGroupUuid":"group"}]}`, ErrSecurityGroupInUse, 2},
		{"missing", `{}`, "", ErrUnconfirmed, 1},
		{"null", `{"inventories":[]}`, `{"inventories":null}`, ErrUnconfirmed, 2},
		{"free", `{"inventories":[]}`, `{"inventories":[]}`, nil, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
				q := r.URL.Query()["q"]
				switch r.Method + " " + r.URL.Path {
				case "GET /zstack/v1/security-groups/vm-instances/nics":
					if len(q) != 1 || q[0] != "securityGroupUuid=group" {
						t.Error(q)
					}
					fmt.Fprint(w, tc.nics)
				case "GET /zstack/v1/security-groups/rules":
					if len(q) != 2 || q[0] != "remoteSecurityGroupUuid=group" || q[1] != "securityGroupUuid!=group" {
						t.Error(q)
					}
					fmt.Fprint(w, tc.rules)
				case "DELETE /zstack/v1/security-groups/group":
					if tc.want != nil || r.Header.Get("X-Job-UUID") != jobA {
						t.Error("unexpected delete")
					}
					w.WriteHeader(202)
					fmt.Fprintf(w, `{"location":%q}`, jobBase+jobA)
				default:
					t.Error(r.Method, r.URL)
				}
			})
			loc, _, e := c.SubmitDeleteUnusedSecurityGroup(WithJobUUID(context.Background(), jobA), "group")
			if !errors.Is(e, tc.want) || n.Load() != tc.count || tc.want == nil && loc != jobBase+jobA {
				t.Fatal(e, n.Load(), loc)
			}
		})
	}
}

func TestGlobalLicenseResponse(t *testing.T) {
	ctx := context.Background()
	c, _ := mockReply(t, 404, "")
	if _, e := c.GetLicenseInfo(ctx); !errors.Is(e, sdkerrors.ErrNotSupported) {
		t.Fatal(e)
	}
	c, _ = mockReply(t, 200, `{"inventory":{"platformId":"site","expiredDate":"2030-01-01"}}`)
	v, e := c.GetLicenseInfo(ctx)
	if e != nil || v.PlatformId != "site" || v.ExpiredDate != "2030-01-01" {
		t.Fatal(v, e)
	}
	c, _ = mockReply(t, 200, `{"inventory":{}}`)
	if _, e = c.GetLicenseInfo(ctx); !errors.Is(e, ErrUnconfirmed) {
		t.Fatal(e)
	}
}
