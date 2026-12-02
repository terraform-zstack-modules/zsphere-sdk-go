// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"fmt"
	"net/url"
)

// RemoveVmNicsFromLoadBalancerListener removes only the specified NIC bindings.
func (cli *ZSClient) RemoveVmNicsFromLoadBalancerListener(ctx context.Context, listener string, nics []string) error {
	if !networkSettingUUID.MatchString(listener) || len(nics) == 0 {
		return fmt.Errorf("a load balancer listener UUID and at least one NIC UUID are required")
	}
	for _, nic := range nics {
		if !networkSettingUUID.MatchString(nic) {
			return fmt.Errorf("invalid NIC UUID for load balancer listener removal")
		}
	}
	values := url.Values{"vmNicUuids": nics}
	return cli.DeleteWithSpec(ctx, "v1/load-balancers/listeners", listener, "vm-instances/nics", values.Encode(), nil)
}
