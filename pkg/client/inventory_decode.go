package client

import (
	"bytes"
	"encoding/json"
	"errors"
	"time"

	"github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/util/timeutils"
)

// DecodeInventory accepts RFC3339 and the legacy ZStack inventory date format.
// Keep JSON field types, empty arrays and integer precision on the fallback path.
func DecodeInventory(raw []byte, out any) error {
	err := json.Unmarshal(raw, out)
	var dateErr *time.ParseError
	if !errors.As(err, &dateErr) {
		return err
	}
	var value any
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if dec.Decode(&value) != nil {
		return err
	}
	normalizeDates(value)
	converted, e := json.Marshal(value)
	if e != nil {
		return err
	}
	return json.Unmarshal(converted, out)
}

func normalizeDates(value any) {
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			normalizeDates(item)
		}
	case map[string]any:
		for key, item := range v {
			switch key {
			case "createDate", "lastOpDate", "lastAttachDate", "lastDetachDate":
				if s, ok := item.(string); ok {
					if date, err := timeutils.ParseZStackDate(s); err == nil {
						v[key] = date.Format(time.RFC3339Nano)
					}
				}
			default:
				normalizeDates(item)
			}
		}
	}
}
