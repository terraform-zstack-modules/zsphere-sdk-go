package client

import (
	"context"
	"fmt"
	"net/url"
	"reflect"
	"strings"

	sdkerrors "github.com/terraform-zstack-modules/zsphere-sdk-go/pkg/errors"
)

// singleResult preserves the legacy return type without silently truncating a list.
func singleResult[T any](items []T, err error) (*T, error) {
	if err != nil {
		return nil, err
	}
	switch len(items) {
	case 0:
		return nil, sdkerrors.ErrNotFound
	case 1:
		return &items[0], nil
	default:
		return nil, sdkerrors.ErrDuplicateId
	}
}

func requireActionParams(detail any) error {
	v := reflect.ValueOf(detail)
	for i := 0; i < v.NumField(); i++ {
		f := v.Type().Field(i)
		if f.Tag.Get("validate") != "required" {
			continue
		}
		value := v.Field(i)
		name := strings.Split(f.Tag.Get("json"), ",")[0]
		switch value.Kind() {
		case reflect.String:
			if strings.TrimSpace(value.String()) == "" {
				return fmt.Errorf("missing %s", name)
			}
			if strings.HasSuffix(strings.ToLower(name), "uuid") {
				if err := checkIDs(value.String()); err != nil {
					return err
				}
			}
		case reflect.Slice, reflect.Map:
			if value.Len() == 0 {
				return fmt.Errorf("missing %s", name)
			}
			if ids, ok := value.Interface().([]string); ok {
				for _, s := range ids {
					if strings.TrimSpace(s) == "" {
						return fmt.Errorf("empty %s element", name)
					}
				}
				if strings.HasSuffix(strings.ToLower(name), "uuids") {
					if err := checkIDs(ids...); err != nil {
						return err
					}
				}
			}
		case reflect.Pointer, reflect.Interface:
			if value.IsNil() {
				return fmt.Errorf("missing %s", name)
			}
		}
	}
	return nil
}

func readAction[T any](ctx context.Context, c *ZSClient, path, id, key string, detail any) (*T, error) {
	if strings.Contains(path, "{id}") {
		if err := checkIDs(id); err != nil {
			return nil, err
		}
		path = strings.Replace(path, "{id}", id, 1)
	}
	if detail != nil {
		if err := requireActionParams(detail); err != nil {
			return nil, err
		}
		q := url.Values{}
		v := reflect.ValueOf(detail)
		for i := 0; i < v.NumField(); i++ {
			name := strings.Split(v.Type().Field(i).Tag.Get("json"), ",")[0]
			value := reflect.Indirect(v.Field(i))
			if !value.IsValid() || name == "" || name == "-" {
				continue
			}
			switch value.Kind() {
			case reflect.Slice:
				for j := 0; j < value.Len(); j++ {
					q.Add(name, fmt.Sprint(value.Index(j).Interface()))
				}
			case reflect.Struct, reflect.Map:
				return nil, fmt.Errorf("unsupported query parameter %s", name)
			default:
				q.Set(name, fmt.Sprint(value.Interface()))
			}
		}
		if len(q) > 0 {
			path += "?" + q.Encode()
		}
	}
	var out T
	if err := c.GetWithRespKey(ctx, path, "", key, nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

func readList[T any](ctx context.Context, c *ZSClient, path, id, key string, detail any) ([]T, error) {
	rows, err := readAction[[]T](ctx, c, path, id, key, detail)
	if err != nil {
		return nil, err
	}
	return *rows, nil
}

func missingActionParams(method string) error {
	return fmt.Errorf("use %s for the complete request and response", method)
}

// Only inspect generated detail structs. Custom request maps retain their own validators.
func validateActionBody(body any) error {
	v := reflect.Indirect(reflect.ValueOf(body))
	if !v.IsValid() {
		return nil
	}
	if v.Kind() == reflect.Map {
		for _, item := range v.MapKeys() {
			value := v.MapIndex(item)
			if value.CanInterface() {
				if err := validateDetail(value.Interface()); err != nil {
					return err
				}
			}
		}
	} else if v.Kind() == reflect.Struct {
		detail := v.FieldByName("Params")
		if detail.IsValid() && detail.CanInterface() {
			return validateDetail(detail.Interface())
		}
	}
	return nil
}
func validateDetail(detail any) error {
	t := reflect.TypeOf(detail)
	if t != nil && t.Kind() == reflect.Struct && strings.HasSuffix(t.Name(), "ParamDetail") && strings.HasSuffix(t.PkgPath(), "/pkg/param") {
		return requireActionParams(detail)
	}
	return nil
}
