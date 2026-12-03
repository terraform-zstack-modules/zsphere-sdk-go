// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/errors"
)

func TestGetVMDeviceSpecReferences(t *testing.T) {
	const vm = "99000000000000000000000000000001"
	const spec = "99000000000000000000000000000002"
	const foreign = "99000000000000000000000000000003"
	for _, test := range []struct {
		route string
		field string
		get   func(*ZSClient) (string, string, error)
	}{
		{"pci-device-specs", "pciSpecUuid", func(client *ZSClient) (string, string, error) {
			row, err := client.GetVmInstancePciDeviceSpecRef(context.Background(), vm, spec)
			if err != nil {
				return "", "", err
			}
			return row.VmInstanceUuid, row.PciSpecUuid, nil
		}},
		{"mdev-device-specs", "mdevSpecUuid", func(client *ZSClient) (string, string, error) {
			row, err := client.GetVmInstanceMdevDeviceSpecRef(context.Background(), vm, spec)
			if err != nil {
				return "", "", err
			}
			return row.VmInstanceUuid, row.MdevSpecUuid, nil
		}},
	} {
		t.Run(test.route, func(t *testing.T) {
			row := map[string]string{"vmInstanceUuid": vm, test.field: spec}
			mismatch := map[string]string{"vmInstanceUuid": foreign, test.field: spec}
			for _, scenario := range []struct {
				name string
				rows []map[string]string
				err  error
			}{
				{"matched", []map[string]string{row}, nil},
				{"empty", []map[string]string{}, errors.ErrNotFound},
				{"duplicates", []map[string]string{row, row}, errors.ErrDuplicateId},
				{"wrong VM", []map[string]string{mismatch}, errors.ErrNotFound},
			} {
				t.Run(scenario.name, func(t *testing.T) {
					server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
						if r.Method != http.MethodGet || r.URL.Path != "/zstack/v1/vm-instances/"+vm+"/"+test.route+"/"+spec {
							t.Error("device specification lookup did not use the exact VM and spec route")
						}
						w.Header().Set("Content-Type", "application/json")
						_ = json.NewEncoder(w).Encode(map[string]any{"inventories": scenario.rows})
					}))
					defer server.Close()
					actualVM, actualSpec, err := test.get(testReceiptClient(t, server.URL))
					if err != scenario.err {
						t.Fatalf("lookup error = %v, want %v", err, scenario.err)
					}
					if err == nil && (actualVM != vm || actualSpec != spec) {
						t.Fatal("device specification lookup returned the wrong relationship")
					}
				})
			}
		})
	}
}
