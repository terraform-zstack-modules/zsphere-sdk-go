// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
)

func TestSecurityGroupDeletionRoutes(t *testing.T) {
	const (
		group = "8b000000000000000000000000000001"
		nic   = "8b000000000000000000000000000002"
		rule  = "8b000000000000000000000000000003"
	)
	requests := make(chan string, 4)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests <- r.Method + " " + r.URL.RequestURI()
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()
	cli, ctx := testReceiptClient(t, server.URL), context.Background()
	if err := cli.DeleteVmNicFromSecurityGroup(ctx, group, param.DeleteModePermissive); err == nil {
		t.Fatal("legacy NIC deletion did not reject its missing NIC UUID")
	}
	if _, _, err := cli.SubmitRemoveVmNicFromSecurityGroup(ctx, group, nic); err != nil {
		t.Fatal(err)
	}
	if _, _, err := cli.SubmitDeleteSecurityGroupRule(ctx, rule); err != nil {
		t.Fatal(err)
	}
	if err := cli.DeleteSecurityGroupRule(ctx, rule, param.DeleteModePermissive); err != nil {
		t.Fatal(err)
	}
	var got []string
	for len(requests) != 0 {
		got = append(got, <-requests)
	}
	want := []string{
		"DELETE /zstack/v1/security-groups/" + group + "/vm-instances/nics?vmNicUuids=" + nic,
		"DELETE /zstack/v1/security-groups/rules?ruleUuids=" + rule,
		"DELETE /zstack/v1/security-groups/rules?ruleUuids=" + rule,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("security group relationship requests = %v, want %v", got, want)
	}
}
