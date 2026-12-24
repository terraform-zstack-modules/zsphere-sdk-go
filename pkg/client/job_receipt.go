package client

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	sdkerrors "github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/errors"
	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/jsonutils"
)

// ErrUnconfirmed means callers must reconcile state before issuing another write.
var ErrUnconfirmed = errors.New("unconfirmed management result")

// ErrClockSkew indicates an explicit management clock rejection. Do not retry writes.
var ErrClockSkew = errors.New("management clock skew")

type JobState string

const (
	JobUnknown    JobState = "unknown"
	JobProcessing JobState = "processing"
	JobSucceeded  JobState = "succeeded"
	JobFailed     JobState = "failed"
	JobExpired    JobState = "expired"
)

// JobResult retains the native event, including partial backup failures.
type JobResult struct {
	UUID   string
	State  JobState
	Status int
	Event  jsonutils.JSONObject
	Code   string
}

// ManagementError excludes raw diagnostics, request bodies and credentials.
type ManagementError struct {
	Status int
	Code   string
}

func (e *ManagementError) Error() string {
	return fmt.Sprintf("management HTTP %d (%s)", e.Status, e.Code)
}

func (c *ZSHttpClient) exchange(ctx context.Context, method, address string, body jsonutils.JSONObject) (int, http.Header, jsonutils.JSONObject, error) {
	h, err := c.getHeader(address, method)
	if err != nil {
		return 0, nil, nil, err
	}
	if h == nil {
		h = make(http.Header)
	}
	if id, ok := ctx.Value(jobUUIDKey{}).(string); ok && method != http.MethodGet {
		if !uuidPattern.MatchString(id) {
			return 0, nil, nil, errors.New("invalid X-Job-UUID")
		}
		h.Set("X-Job-UUID", id)
	}
	var reader io.Reader
	if body != nil {
		reader = strings.NewReader(body.String())
	}
	req, err := http.NewRequestWithContext(ctx, method, address, reader)
	if err != nil {
		return 0, nil, nil, errors.New("invalid management request")
	}
	req.Header = h
	h.Set("Content-Type", "application/json; charset=utf-8")
	resp, err := c.httpClient.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return 0, nil, nil, ctx.Err()
		}
		if errors.Is(err, sdkerrors.ErrAccountReadOnly) {
			return 0, nil, nil, sdkerrors.ErrAccountReadOnly
		}
		return 0, nil, nil, ErrUnconfirmed
	}
	defer resp.Body.Close()
	status := resp.StatusCode
	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return status, nil, nil, ErrUnconfirmed
	}
	if status == http.StatusForbidden && strings.Contains(string(raw), "requestTimeTooSkewed") {
		return status, nil, nil, ErrClockSkew
	}
	if len(raw) == 0 && (status == 202 || status == 204) {
		raw = []byte("{}")
	}
	var fields map[string]json.RawMessage
	if json.Unmarshal(raw, &fields) != nil || fields == nil {
		return status, nil, nil, ErrUnconfirmed
	}
	if data, ok := fields["error"]; ok && string(data) != "null" {
		var native struct{ Code, Details string }
		if json.Unmarshal(data, &native) != nil || !nativeCode.MatchString(native.Code) {
			return status, nil, nil, ErrUnconfirmed
		}
		if strings.Contains(native.Details, "wrong accessKey signature") || strings.Contains(native.Details, "access key id") {
			return status, nil, nil, sdkerrors.ErrInvalidAccessKey
		}
		return status, nil, nil, &ManagementError{status, native.Code}
	}
	if status < 200 || status >= 300 {
		return status, nil, nil, ErrUnconfirmed
	}
	event, err := jsonutils.Parse(raw)
	if err != nil {
		return status, nil, nil, ErrUnconfirmed
	}
	return status, resp.Header, event, nil
}

// ReceiptError exposes only validated identifiers, never the untrusted URL.
type ReceiptError struct {
	Status        int
	RequestedUUID string
	ReturnedUUIDs []string
}

func (e *ReceiptError) Error() string { return "invalid or inconsistent job receipt" }
func (e *ReceiptError) Unwrap() error { return ErrUnconfirmed }

func (c *ZSHttpClient) writeRequest(ctx context.Context, method, address string, body jsonutils.JSONObject, async bool) (string, http.Header, jsonutils.JSONObject, error) {
	status, h, event, err := c.exchange(ctx, method, address, body)
	if err != nil {
		return "", nil, nil, err
	}
	if status != 202 {
		if event.Contains("location") && status == http.StatusOK {
			return "", nil, nil, ErrUnconfirmed
		}
		// Non-job Location on a completed resource creation is not a receipt.
		h.Del("Location")
		return "", h, event, nil
	}
	expected, _ := ctx.Value(jobUUIDKey{}).(string)
	conflict := &ReceiptError{Status: status, RequestedUUID: expected}
	sources := h.Values("Location")
	if event.Contains("location") {
		var loc string
		if decodeEvent(event, "location", &loc) != nil {
			return "", nil, nil, conflict
		}
		sources = append([]string{loc}, sources...)
	}
	if len(sources) == 0 {
		return "", nil, nil, conflict
	}
	for _, loc := range sources {
		id, e := c.receiptID(loc, expected)
		if e != nil {
			return "", nil, nil, conflict
		}
		conflict.ReturnedUUIDs = append(conflict.ReturnedUUIDs, id)
	}
	for _, id := range conflict.ReturnedUUIDs {
		if expected != "" && id != expected {
			return "", nil, nil, conflict
		}
		expected = id
	}
	if _, err := c.jobID(sources[0]); err != nil {
		sources[0] = c.getRequestURL("v1/api-jobs/" + expected)
	}
	if h.Get("Location") != "" {
		h.Set("Location", sources[0])
	}
	if async {
		return sources[0], h, event, nil
	}
	headers, result, err := c.waitJob(ctx, sources[0])
	return sources[0], headers, result, err
}

// QueryJob performs one GET, never polling or replaying the original request.
// Inspect State even when err is non-nil. Only query IDs owned by this caller.
func (c *ZSHttpClient) QueryJob(ctx context.Context, id string) (JobResult, error) {
	if !uuidPattern.MatchString(id) {
		return JobResult{State: JobUnknown}, ErrUnconfirmed
	}
	r, _, err := c.queryJob(ctx, id)
	return r, err
}

func (c *ZSHttpClient) queryJob(ctx context.Context, id string) (JobResult, http.Header, error) {
	r := JobResult{UUID: id, State: JobUnknown}
	if checkIDs(id) != nil {
		return r, nil, ErrUnconfirmed
	}
	status, h, event, err := c.exchange(ctx, http.MethodGet, c.getRequestURL("v1/api-jobs/"+id), nil)
	r.Status = status
	if status == http.StatusNotFound {
		r.State = JobExpired
		return r, nil, ErrUnconfirmed
	}
	if err != nil {
		var native *ManagementError
		if errors.As(err, &native) {
			r.Code = native.Code
			if status == http.StatusServiceUnavailable && platformCode.MatchString(native.Code) {
				r.State = JobFailed
			}
		}
		return r, nil, err
	}
	switch status {
	case 202:
		for _, loc := range h.Values("Location") {
			if got, e := c.receiptID(loc, id); e != nil || got != id {
				return r, nil, ErrUnconfirmed
			}
		}
		if event.Contains("location") {
			var loc string
			if decodeEvent(event, "location", &loc) != nil {
				return r, nil, ErrUnconfirmed
			}
			if returned, e := c.receiptID(loc, id); e != nil || returned != id {
				return r, nil, ErrUnconfirmed
			}
		}
		r.State = JobProcessing
	case 200:
		if event.Contains("location") {
			return r, nil, ErrUnconfirmed
		}
		r.State = JobSucceeded
		r.Event = event
	default:
		return r, nil, ErrUnconfirmed
	}
	return r, h, nil
}

// Decode checks the event shape for the operation. Empty events are valid only for void actions.
func (r JobResult) Decode(key string, out any) error {
	if r.State != JobSucceeded {
		return ErrUnconfirmed
	}
	return decodeEvent(r.Event, key, out)
}

func decodeEvent(event jsonutils.JSONObject, key string, out any) error {
	if event == nil {
		return ErrUnconfirmed
	}
	if key != "" {
		var err error
		event, err = event.Get(key)
		if err != nil || event == nil {
			return ErrUnconfirmed
		}
	}
	raw := event.String()
	if raw == "null" || raw == "{}" || DecodeInventory([]byte(raw), out) != nil {
		return ErrUnconfirmed
	}
	return nil
}

func (c *ZSHttpClient) waitJob(ctx context.Context, location string) (http.Header, jsonutils.JSONObject, error) {
	id, err := c.jobID(location)
	if err != nil {
		return nil, nil, err
	}
	for retries := c.retryTimes; ; retries-- {
		r, h, err := c.queryJob(ctx, id)
		if err != nil {
			return nil, nil, err
		}
		if r.State == JobSucceeded {
			return h, r.Event, nil
		}
		if retries == 0 {
			return nil, nil, sdkerrors.NewJobRunningError("job still processing")
		}
		if err := waitForRetry(ctx, time.Duration(c.retryInterval)*time.Second); err != nil {
			return nil, nil, err
		}
	}
}
