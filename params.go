package givebutter

import (
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

// ListOptions asks for one page of a list that takes no filters of its own.
type ListOptions struct {
	// Page is the page to read, counting from 1, which is also the default.
	Page int `url:"page"`
	// PerPage is how many records a page holds: 20 unless set, 100 at most.
	PerPage int `url:"per_page"`
	// Extra is sent in the query as well, for a filter this library has no
	// field for. It wins over a field of the same name.
	Extra url.Values `url:"-"`
}

// target is the path of an endpoint, or the reason it could not be built.
type target struct {
	path string
	err  error
}

// at builds a path from a format in which every %s stands for an id. An id
// is an int64 or a string, as the record's own ID field is. It is checked
// and made safe for a path here, so that no service has to.
func at(format string, ids ...any) target {
	segments := make([]any, len(ids))
	for i, id := range ids {
		segment, err := pathSegment(id)
		if err != nil {
			return target{err: err}
		}
		segments[i] = segment
	}
	return target{path: fmt.Sprintf(format, segments...)}
}

func pathSegment(id any) (string, error) {
	switch id := id.(type) {
	case int64:
		if id <= 0 {
			return "", fmt.Errorf("%w (got %d)", ErrBlankID, id)
		}
		return strconv.FormatInt(id, 10), nil
	case string:
		if strings.Trim(id, ". \t\r\n") == "" {
			return "", fmt.Errorf("%w (got %q)", ErrBlankID, id)
		}
		return escapeSegment(id), nil
	}
	panic(fmt.Sprintf("givebutter: an id is an int64 or a string, not %T", id))
}

// escapeSegment percent-encodes every byte outside RFC 3986's unreserved
// set, the slash included, so that an id can never reach past its own
// segment of the path. url.PathEscape lets more through.
func escapeSegment(text string) string {
	const hex = "0123456789ABCDEF"
	var escaped strings.Builder
	for i := 0; i < len(text); i++ {
		b := text[i]
		switch {
		case b >= 'A' && b <= 'Z', b >= 'a' && b <= 'z', b >= '0' && b <= '9',
			b == '-', b == '_', b == '.', b == '~':
			escaped.WriteByte(b)
		default:
			escaped.WriteByte('%')
			escaped.WriteByte(hex[b>>4])
			escaped.WriteByte(hex[b&15])
		}
	}
	return escaped.String()
}

// encodeQuery writes a struct of list options as the API's query string
// expects it. Each field goes under the name in its url tag. A field left
// zero is dropped, a time is written in ISO 8601 (in UTC), a list is joined
// with commas, and true and false are spelled out. A struct's Extra field,
// a url.Values, is added last. A nil pointer gives an empty query.
func encodeQuery(options any) url.Values {
	query := url.Values{}
	v := reflect.ValueOf(options)
	if !v.IsValid() || (v.Kind() == reflect.Pointer && v.IsNil()) {
		return query
	}
	v = reflect.Indirect(v)
	for i := range v.NumField() {
		field := v.Type().Field(i)
		if field.Name == "Extra" {
			for name, values := range v.Field(i).Interface().(url.Values) {
				query[name] = append([]string(nil), values...)
			}
			continue
		}
		name := field.Tag.Get("url")
		if name == "" || name == "-" {
			continue
		}
		if text, ok := queryValue(v.Field(i)); ok {
			query.Set(name, text)
		}
	}
	return query
}

// queryValue is one option as text, or false when it is not set.
func queryValue(v reflect.Value) (string, bool) {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return "", false
		}
		return scalarText(v.Elem()), true
	}
	if moment, ok := v.Interface().(time.Time); ok {
		return formatTime(moment), !moment.IsZero()
	}
	if v.IsZero() {
		return "", false
	}
	if v.Kind() == reflect.Slice {
		items := make([]string, 0, v.Len())
		for i := range v.Len() {
			if text := scalarText(v.Index(i)); text != "" {
				items = append(items, text)
			}
		}
		return strings.Join(items, ","), len(items) > 0
	}
	return scalarText(v), true
}

func scalarText(v reflect.Value) string {
	switch v.Kind() {
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Int, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)
	}
	return v.String()
}

// formatTime writes a time as the API reads one: ISO 8601, to the second,
// in UTC.
func formatTime(moment time.Time) string {
	return moment.UTC().Format(time.RFC3339)
}

// pageOf is the page a query asks for: 1 unless it says otherwise.
func pageOf(query url.Values) int {
	if page, err := strconv.Atoi(query.Get("page")); err == nil && page > 0 {
		return page
	}
	return 1
}

// cloneQuery copies a query so that a later page can change its own.
func cloneQuery(query url.Values) url.Values {
	clone := make(url.Values, len(query)+2)
	for name, values := range query {
		clone[name] = append([]string(nil), values...)
	}
	return clone
}
