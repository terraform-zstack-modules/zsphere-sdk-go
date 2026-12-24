// Copyright (c) ZStack.io, Inc.

package client

import (
	"context"
	"encoding/base64"
	"errors"
	"net/http"
	"net/url"
	"strings"

	sdkerrors "github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/errors"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/param"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/view"
)

// ListTaskProgress returns the aggregate followed by the native substeps.
// An empty list does not establish completion. Use QueryJob for the terminal state.
func (c *ZSClient) ListTaskProgress(ctx context.Context, apiID string) ([]view.TaskProgressInventoryView, error) {
	if err := checkIDs(apiID); err != nil {
		return nil, err
	}
	var rows []view.TaskProgressInventoryView
	_, _, event, err := c.httpGet(ctx, c.getGetURL("v1/task-progresses", apiID, ""), false)
	if err != nil {
		return nil, err
	}
	if err := decodeEvent(event, "inventories", &rows); err != nil {
		return nil, err
	}
	if rows == nil {
		return nil, ErrUnconfirmed
	}
	for _, r := range rows {
		if r.ApiId != "" && r.ApiId != apiID {
			return nil, ErrUnconfirmed
		}
	}
	return rows, nil
}

func (c *ZSClient) mainTaskProgress(ctx context.Context, id string) (*view.TaskProgressInventoryView, error) {
	rows, err := c.ListTaskProgress(ctx, id)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, sdkerrors.ErrNotFound
	}
	return &rows[0], nil
}

func validateResize(id string, size int64, vm *string) error {
	if size <= 0 {
		return errors.New("volume size must be positive")
	}
	if vm != nil {
		if err := checkIDs(*vm); err != nil {
			return err
		}
	}
	return checkIDs(id)
}

const userDataPrefix = "userdata::"

// VMUserDataTag encodes raw user data once for a VM system tag.
// Treat the returned tag as sensitive.
func VMUserDataTag(raw []byte) (string, error) {
	if len(raw) == 0 {
		return "", errors.New("empty user data")
	}
	return userDataPrefix + base64.StdEncoding.EncodeToString(raw), nil
}

func validateTags(tags []string) error {
	seen := false
	for _, tag := range tags {
		if strings.TrimSpace(tag) == "" {
			return errors.New("empty system tag")
		}
		encoded, ok := strings.CutPrefix(tag, userDataPrefix)
		if !ok {
			continue
		}
		if seen {
			return errors.New("duplicate user data")
		}
		seen = true
		// Java's basic decoder also accepts a final unpadded quantum.
		encoding := base64.StdEncoding
		if !strings.Contains(encoded, "=") {
			encoding = base64.RawStdEncoding
		}
		if b, e := encoding.Strict().DecodeString(encoded); e != nil || len(b) == 0 || strings.ContainsAny(encoded, "\r\n") {
			return errors.New("invalid user data encoding")
		}
	}
	return nil
}

func validateTagCreate(p param.CreateSystemTagParam) error {
	if err := checkIDs(p.Params.ResourceUuid, p.Params.ResourceType); err != nil {
		return err
	}
	return validateTags([]string{p.Params.Tag})
}

// CreateSystemTagWithParams supplies the resource and tag missing from the legacy API.
func (c *ZSClient) CreateSystemTagWithParams(ctx context.Context, p param.CreateSystemTagParam) (*view.SystemTagInventoryView, error) {
	if err := validateTagCreate(p); err != nil {
		return nil, err
	}
	var out view.SystemTagInventoryView
	if err := c.Post(ctx, "v1/system-tags", p, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// SubmitCreateSystemTag returns a receipt or the single tag event.
func (c *ZSClient) SubmitCreateSystemTag(ctx context.Context, p param.CreateSystemTagParam) (string, jsonutils.JSONObject, error) {
	if err := validateTagCreate(p); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServicePost(ctx, "v1/system-tags", p)
}

func validateBatchTags(id string, p param.CreateSystemTagsParam) error {
	if err := checkIDs(id, p.Params.ResourceType); err != nil {
		return err
	}
	if len(p.Params.Tags) == 0 {
		return errors.New("missing system tags")
	}
	return validateTags(p.Params.Tags)
}

// CreateSystemTagsBatch returns all created tag inventories in server order.
func (c *ZSClient) CreateSystemTagsBatch(ctx context.Context, id string, p param.CreateSystemTagsParam) ([]view.SystemTagInventoryView, error) {
	if err := validateBatchTags(id, p); err != nil {
		return nil, err
	}
	var rows []view.SystemTagInventoryView
	if err := c.PostWithRespKey(ctx, "v1/system-tags/"+id+"/tags", "inventories", p, &rows); err != nil {
		return nil, err
	}
	if len(rows) != len(p.Params.Tags) {
		return rows, ErrUnconfirmed
	}
	return rows, nil
}

// SubmitCreateSystemTags submits a batch. Decode the event's inventories array.
func (c *ZSClient) SubmitCreateSystemTags(ctx context.Context, id string, p param.CreateSystemTagsParam) (string, jsonutils.JSONObject, error) {
	if err := validateBatchTags(id, p); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServicePost(ctx, "v1/system-tags/"+id+"/tags", p)
}

func validateTagUpdate(id string, p param.UpdateSystemTagParam) error {
	if err := checkIDs(id); err != nil {
		return err
	}
	return validateTags([]string{p.Params.Tag})
}

// SubmitUpdateSystemTag changes one existing tag by tag UUID.
func (c *ZSClient) SubmitUpdateSystemTag(ctx context.Context, id string, p param.UpdateSystemTagParam) (string, jsonutils.JSONObject, error) {
	if err := validateTagUpdate(id, p); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServiceUpdate(ctx, "v1/system-tags", id, p)
}

// SubmitDeleteTag removes one tag by its tag UUID.
func (c *ZSClient) SubmitDeleteTag(ctx context.Context, id string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(id); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServiceDelete(ctx, "v1/tags", id, "", url.Values{"deleteMode": {"Permissive"}})
}

func validateHostname(id string, p param.SetVmHostnameParam) error {
	if strings.TrimSpace(p.Params.Hostname) == "" {
		return errors.New("missing hostname")
	}
	return checkIDs(id)
}

// SubmitSetVmHostname updates the hostname on the specified VM.
func (c *ZSClient) SubmitSetVmHostname(ctx context.Context, id string, p param.SetVmHostnameParam) (string, jsonutils.JSONObject, error) {
	if err := validateHostname(id, p); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServiceUpdate(ctx, "v1/vm-instances", id, p)
}

// SubmitDeleteVmHostname removes only the VM hostname.
func (c *ZSClient) SubmitDeleteVmHostname(ctx context.Context, id string) (string, jsonutils.JSONObject, error) {
	if err := checkIDs(id); err != nil {
		return "", nil, err
	}
	return c.submitNetworkServiceDelete(ctx, "v1/vm-instances", id, "hostnames", nil)
}

func (c *ZSClient) licenseInventory(ctx context.Context) (*view.LicenseInventoryView, error) {
	status, _, event, err := c.exchange(ctx, http.MethodGet, c.getRequestURL("v1/licenses"), nil)
	if status == http.StatusNotFound {
		return nil, sdkerrors.ErrNotSupported
	}
	if err != nil {
		return nil, err
	}
	var item view.LicenseInventoryView
	if err := decodeEvent(event, "inventory", &item); err != nil {
		return nil, err
	}
	return &item, nil
}
