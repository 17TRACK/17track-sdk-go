package apijson

import (
	"encoding/json"
	"reflect"
	"strings"
)

// MarshalRoot encodes a request struct or slice, omitting param.Opt fields that
// are not present and honoring json tags and omitempty recursively (including
// zero-valued nested structs inside request slices).
func MarshalRoot(value any) ([]byte, error) {
	return marshal(reflect.ValueOf(value), true)
}

func marshal(val reflect.Value, isRoot bool) ([]byte, error) {
	if !val.IsValid() {
		return []byte("null"), nil
	}
	for val.Kind() == reflect.Pointer {
		if val.IsNil() {
			return []byte("null"), nil
		}
		val = val.Elem()
	}
	if val.Kind() == reflect.Slice {
		if val.IsNil() {
			return []byte("null"), nil
		}
		elems := make([]json.RawMessage, val.Len())
		for i := 0; i < val.Len(); i++ {
			raw, err := marshal(val.Index(i), false)
			if err != nil {
				return nil, err
			}
			elems[i] = raw
		}
		return json.Marshal(elems)
	}
	if val.Kind() != reflect.Struct {
		return json.Marshal(val.Interface())
	}
	if !isRoot {
		if m, ok := val.Interface().(json.Marshaler); ok {
			return m.MarshalJSON()
		}
	}

	typ := val.Type()
	fields := map[string]json.RawMessage{}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if field.PkgPath != "" {
			continue
		}
		tag := field.Tag.Get("json")
		if tag == "" || tag == "-" {
			continue
		}
		parts := strings.Split(tag, ",")
		name := parts[0]
		if name == "" {
			continue
		}
		opts := parts[1:]
		fieldValue := val.Field(i)

		if present, ok := optionalPresence(fieldValue); ok {
			if !present {
				continue
			}
			raw, err := json.Marshal(fieldValue.Interface())
			if err != nil {
				return nil, err
			}
			fields[name] = raw
			continue
		}

		if contains(opts, "omitempty") && fieldValue.IsZero() {
			continue
		}
		raw, err := marshal(fieldValue, false)
		if err != nil {
			return nil, err
		}
		fields[name] = raw
	}
	return json.Marshal(fields)
}

func optionalPresence(value reflect.Value) (present bool, ok bool) {
	method := value.MethodByName("IsPresent")
	if !method.IsValid() {
		return false, false
	}
	results := method.Call(nil)
	if len(results) != 1 || results[0].Kind() != reflect.Bool {
		return false, false
	}
	return results[0].Bool(), true
}

func contains(list []string, target string) bool {
	for _, item := range list {
		if item == target {
			return true
		}
	}
	return false
}
