package client

import (
	"context"
	"fmt"
	"net/http"
	"testing"
)

func TestGuestToolsReadOnly(t *testing.T) {
	ctx := context.Background()
	c, n := mockAPI(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" {
			t.Error("unexpected guest write")
		}
		switch r.URL.RequestURI() {
		case "/zstack/v1/images/i/qga":
			fmt.Fprint(w, `{"enable":false}`)
		case "/zstack/v1/vm-instances/v/qga":
			fmt.Fprint(w, `{"enable":true}`)
		case "/zstack/v1/vm-instances/v/guest-tools-infos":
			fmt.Fprint(w, `{"version":"1","status":"Offline","features":{"x":"false"}}`)
		case "/zstack/v1/guesttools?q=vmInstanceUuid%3Dv":
			fmt.Fprint(w, `{"inventories":[{"vmInstanceUuid":"v","qgaState":"Stopped"}]}`)
		default:
			t.Error(r.URL)
		}
	})
	if v, e := c.GetVmQga(ctx, "v"); e != nil || !v.Enable {
		t.Fatal(v, e)
	}
	if i, e := c.GetImageQga(ctx, "i"); e != nil || i.Enable {
		t.Fatal(i, e)
	}
	if d, e := c.GetVmGuestToolsInfo(ctx, "v"); e != nil || d.Status != "Offline" || d.Features["x"] != "false" || d.Version != "1" {
		t.Fatal(d, e)
	}
	if s, e := c.GetGuestToolsState(ctx, "v"); e != nil || s.QgaState != "Stopped" || s.Version != "" || n.Load() != 4 {
		t.Fatal(s, e)
	}
}
func TestGuestToolsAmbiguousOrDenied(t *testing.T) {
	for _, body := range []string{`{"inventories":[]}`, `{"inventories":[{"vmInstanceUuid":"other"}]}`, `{"inventories":[{"vmInstanceUuid":"v"},{"vmInstanceUuid":"v"}]}`, `{}`, `{"error":{"code":"DENIED"}}`} {
		c, n := mockReply(t, 200, body)
		if _, e := c.GetGuestToolsState(context.Background(), "v"); e == nil {
			t.Error(body)
		}
		if _, e := c.GetVmQga(context.Background(), "v"); e == nil || n.Load() != 2 {
			t.Error(body)
		}
	}
}
