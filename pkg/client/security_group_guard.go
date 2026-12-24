package client

import (
	"context"
	"errors"
	"net/http"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// ErrSecurityGroupInUse means a visible NIC or another group's rule references the group.
var ErrSecurityGroupInUse = errors.New("security group still referenced")

// SubmitDeleteUnusedSecurityGroup checks visible references before submitting
// one delete. Callers must have full visibility and serialize competing changes.
// The server does not atomically enforce these preconditions.
func (c *ZSClient) SubmitDeleteUnusedSecurityGroup(ctx context.Context, id string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(id); err != nil {
		return "", nil, err
	}
	for _, ref := range []struct{ path, key string }{
		{"v1/security-groups/vm-instances/nics", "securityGroupUuid"},
		{"v1/security-groups/rules", "remoteSecurityGroupUuid"},
	} {
		q := param.NewQueryParam()
		q.AddQ(ref.key + "=" + id).Limit(1)
		if ref.key == "remoteSecurityGroupUuid" {
			// Default self rules disappear with the group.
			q.AddQ("securityGroupUuid!=" + id)
		}
		status, _, event, err := c.exchange(ctx, http.MethodGet, c.getListURL(ref.path, q.Values), nil)
		if err != nil {
			return "", nil, err
		}
		var rows []struct{}
		if status != http.StatusOK || decodeEvent(event, "inventories", &rows) != nil || rows == nil {
			return "", nil, ErrUnconfirmed
		}
		if len(rows) > 0 {
			return "", nil, ErrSecurityGroupInUse
		}
	}
	return c.SubmitDeleteSecurityGroup(ctx, id)
}
