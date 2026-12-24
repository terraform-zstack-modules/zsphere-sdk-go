package client

import (
	"context"
	"errors"
	"net/url"
	"regexp"
	"strings"
)

type jobUUIDKey struct{}

var uuidPattern = regexp.MustCompile(`^[0-9a-fA-F]{32}$`)
var platformCode = regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_-]*[.][0-9]+$`)
var nativeCode = regexp.MustCompile(`^[a-zA-Z0-9_][a-zA-Z0-9_.-]{0,95}$`)
var segment = regexp.MustCompile(`^[a-zA-Z0-9_-]+$`)

// WithJobUUID binds a preallocated UUID to one write. Use a fresh context per operation.
// Invalid IDs fail locally before the request is sent.
func WithJobUUID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, jobUUIDKey{}, id)
}

func checkIDs(ids ...string) error {
	for _, id := range ids {
		if !segment.MatchString(id) {
			return errors.New("missing or invalid resource identifier")
		}
	}
	return nil
}

// Only the configured API job collection may supply a polling target.
// Preserve opaque single-segment IDs for existing Wait callers.
func (c *ZSHttpClient) jobID(location string) (string, error) {
	base, err := url.Parse(c.getRequestURL("v1/api-jobs/"))
	if err != nil {
		return "", ErrUnconfirmed
	}
	u, err := url.Parse(location)
	if err != nil || u.User != nil || u.RawQuery != "" || u.ForceQuery || strings.ContainsAny(location, "#%") || strings.HasPrefix(location, "//") || !strings.HasPrefix(u.Path, base.Path) {
		return "", ErrUnconfirmed
	}
	if u.IsAbs() && (u.Scheme != base.Scheme || u.Host != base.Host) {
		return "", ErrUnconfirmed
	}
	id := strings.TrimPrefix(u.Path, base.Path)
	if !segment.MatchString(id) {
		return "", ErrUnconfirmed
	}
	return id, nil
}

// ValidJobReceiptOrigin excludes paths, credentials, fragments and escapes.
func ValidJobReceiptOrigin(origin string) bool {
	u, err := url.Parse(origin)
	return err == nil && (u.Scheme == "https" || u.Scheme == "http") && u.Hostname() != "" && u.User == nil && origin == u.Scheme+"://"+u.Host && !strings.ContainsAny(origin, "#%?")
}

func (c *ZSHttpClient) receiptID(location, expected string) (string, error) {
	if id, e := c.jobID(location); e == nil {
		return id, nil
	}
	if !uuidPattern.MatchString(expected) {
		return "", ErrUnconfirmed
	}
	for _, origin := range c.receiptOrigins {
		if ValidJobReceiptOrigin(origin) && location == origin+c.jobPath(expected) {
			return expected, nil
		}
	}
	return "", ErrUnconfirmed
}
func (c *ZSHttpClient) jobPath(id string) string {
	u, _ := url.Parse(c.getRequestURL("v1/api-jobs/" + id))
	return u.Path
}
