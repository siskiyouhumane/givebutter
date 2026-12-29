package givebutter

import (
	"encoding/json"
	"reflect"
	"strings"
	"time"
)

// encodeBody is the JSON object a write sends: each field of params that is
// set, under the name in its json tag, and then extra, which adds to those
// or replaces them.
//
// A field left zero is not sent, so that an update changes only what the
// caller named. Where zero itself is worth sending (a flag turned off) the
// field is a pointer, and nil is what leaves it out. A time goes as ISO
// 8601 in UTC, to the second, which is the spelling the API is known to
// take. A field tagged `as:"date"` holds a day and not a moment, and goes
// as the date the time shows in its own zone: turned to UTC first, a
// midnight east of Greenwich would name the day before.
func encodeBody(params any, extra map[string]any) ([]byte, error) {
	fields, _ := bodyValue(reflect.ValueOf(params), true)
	object, _ := fields.(map[string]any)
	if object == nil {
		object = map[string]any{}
	}
	for name, value := range extra {
		object[name] = value
	}
	return json.Marshal(object)
}

// bodyValue is v as it goes into a body, and whether it goes at all. keep
// sends a zero value too: it is set for what a pointer points to and for
// the items of a list.
func bodyValue(v reflect.Value, keep bool) (any, bool) {
	if !v.IsValid() {
		return nil, false
	}
	if moment, ok := v.Interface().(time.Time); ok {
		return formatTime(moment), !moment.IsZero()
	}
	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return nil, false
		}
		return bodyValue(v.Elem(), true)
	case reflect.Interface:
		if v.IsNil() {
			return nil, false
		}
		return v.Interface(), true
	case reflect.Struct:
		object := map[string]any{}
		for i := range v.NumField() {
			field := v.Type().Field(i)
			name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
			if name == "" || name == "-" {
				continue
			}
			if day, ok := v.Field(i).Interface().(time.Time); ok && field.Tag.Get("as") == "date" {
				if !day.IsZero() {
					object[name] = day.Format(time.DateOnly)
				}
				continue
			}
			if value, ok := bodyValue(v.Field(i), false); ok {
				object[name] = value
			}
		}
		return object, keep || len(object) > 0
	case reflect.Slice:
		items := make([]any, 0, v.Len())
		for i := range v.Len() {
			if item, ok := bodyValue(v.Index(i), true); ok {
				items = append(items, item)
			}
		}
		return items, len(items) > 0
	case reflect.Map:
		return v.Interface(), v.Len() > 0
	}
	return v.Interface(), keep || !v.IsZero()
}
