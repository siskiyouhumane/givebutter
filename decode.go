package givebutter

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Records are read by this file and not by encoding/json alone, because
// Givebutter does not spell a value one way. An id is a number in one
// answer and a string of digits in another, a flag is true, 1 or "1", a
// time comes in three formats, and an object with nothing in it comes as an
// empty list. Each of those is read as what the field's Go type says it is.
//
// What can't be read as the field's type at all (an object where a number
// belongs) is an error and not a zero: an amount that silently read as 0
// would be worse than a call that failed. The error names the field and
// the kind of value found, never the value, which may be a donor's.

// timeLayouts are the ways Givebutter writes a time. Most are RFC 3339,
// which Go reads with or without a fraction of a second. An event's and a
// plan's are a date and a time with no zone, and contact_since is a date;
// those are read as UTC.
var timeLayouts = []string{time.RFC3339, "2006-01-02 15:04:05", "2006-01-02T15:04:05", "2006-01-02"}

var (
	timeType       = reflect.TypeFor[time.Time]()
	rawMessageType = reflect.TypeFor[json.RawMessage]()
	stringsType    = reflect.TypeFor[[]string]()
)

// decodeRecord reads a JSON object into the record dst points to. Fields
// are matched by their json tags, and a field named Raw keeps the object as
// it came.
func decodeRecord(data []byte, dst any) error {
	return decodeValue(data, reflect.ValueOf(dst).Elem(), "")
}

// The kinds of JSON value, as their first byte gives them away.
const (
	kindNull   = 'n'
	kindObject = '{'
	kindList   = '['
	kindString = '"'
	kindBool   = 't'
	kindNumber = '0'
)

func kindOf(raw []byte) byte {
	if len(raw) == 0 {
		return kindNull
	}
	switch raw[0] {
	case 'n', '{', '[', '"':
		return raw[0]
	case 't', 'f':
		return kindBool
	}
	return kindNumber
}

func decodeValue(raw []byte, v reflect.Value, path string) error {
	raw = bytes.TrimSpace(raw)
	kind := kindOf(raw)

	switch v.Type() {
	case timeType:
		moment, err := decodeTime(raw, kind)
		if err != nil {
			return mismatch(path, kind, "a time")
		}
		v.Set(reflect.ValueOf(moment))
		return nil
	case rawMessageType:
		if kind == kindNull {
			v.SetZero()
		} else {
			v.SetBytes(bytes.Clone(raw))
		}
		return nil
	case stringsType:
		names, err := decodeStrings(raw, kind)
		if err != nil {
			return mismatch(path, kind, "a list of strings")
		}
		v.Set(reflect.ValueOf(names))
		return nil
	}

	if kind == kindNull {
		v.SetZero()
		return nil
	}
	switch v.Kind() {
	case reflect.String:
		text, err := decodeString(raw, kind)
		if err != nil {
			return mismatch(path, kind, "a string")
		}
		v.SetString(text)
	case reflect.Bool:
		flag, err := decodeBool(raw, kind)
		if err != nil {
			return mismatch(path, kind, "true or false")
		}
		v.SetBool(flag)
	case reflect.Int, reflect.Int64:
		number, err := decodeInt(raw, kind)
		if err != nil {
			return mismatch(path, kind, "a whole number")
		}
		v.SetInt(number)
	case reflect.Float64:
		number, err := decodeFloat(raw, kind)
		if err != nil {
			return mismatch(path, kind, "a number")
		}
		v.SetFloat(number)
	case reflect.Struct:
		return decodeStruct(raw, kind, v, path)
	case reflect.Pointer:
		if kind == kindList && isEmptyList(raw) {
			v.SetZero()
			return nil
		}
		v.Set(reflect.New(v.Type().Elem()))
		return decodeValue(raw, v.Elem(), path)
	case reflect.Slice:
		return decodeSlice(raw, kind, v, path)
	default:
		// Fields with no shape of their own (any, a map of them): an empty
		// list is how PHP writes an empty object.
		if kind == kindList && isEmptyList(raw) && v.Kind() == reflect.Map {
			v.SetZero()
			return nil
		}
		if err := json.Unmarshal(raw, v.Addr().Interface()); err != nil {
			return mismatch(path, kind, v.Type().String())
		}
	}
	return nil
}

// fieldsOf says where each JSON name goes in a struct type, and which
// field, if any, keeps the raw object. It is worked out once per type.
type fieldMap struct {
	byName map[string]int
	raw    int
}

var fieldMaps sync.Map

func fieldsOf(t reflect.Type) *fieldMap {
	if cached, ok := fieldMaps.Load(t); ok {
		return cached.(*fieldMap)
	}
	fields := &fieldMap{byName: map[string]int{}, raw: -1}
	for i := range t.NumField() {
		field := t.Field(i)
		if field.Name == "Raw" && field.Type == rawMessageType {
			fields.raw = i
			continue
		}
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name != "" && name != "-" {
			fields.byName[name] = i
		}
	}
	fieldMaps.Store(t, fields)
	return fields
}

func decodeStruct(raw []byte, kind byte, v reflect.Value, path string) error {
	v.SetZero()
	if kind == kindList && isEmptyList(raw) {
		return nil
	}
	var object map[string]json.RawMessage
	if kind != kindObject || json.Unmarshal(raw, &object) != nil {
		return mismatch(path, kind, "an object")
	}
	fields := fieldsOf(v.Type())
	for name, value := range object {
		index, known := fields.byName[name]
		if !known {
			continue
		}
		if err := decodeValue(value, v.Field(index), join(path, name)); err != nil {
			return err
		}
	}
	if fields.raw >= 0 {
		v.Field(fields.raw).SetBytes(bytes.Clone(raw))
	}
	return nil
}

// decodeSlice reads a list. In a list of records, an item that is not an
// object is passed over. A list PHP wrote as an object, which it does when
// the keys are not 0, 1, 2 and so on, is read as its values in order.
func decodeSlice(raw []byte, kind byte, v reflect.Value, path string) error {
	var items []json.RawMessage
	switch kind {
	case kindList:
		if json.Unmarshal(raw, &items) != nil {
			return mismatch(path, kind, "a list")
		}
	case kindObject:
		var err error
		if items, err = objectValues(raw); err != nil {
			return mismatch(path, kind, "a list")
		}
	default:
		return mismatch(path, kind, "a list")
	}

	element := v.Type().Elem()
	records := element.Kind() == reflect.Struct && element != timeType
	list := reflect.MakeSlice(v.Type(), 0, len(items))
	for i, item := range items {
		if records && kindOf(bytes.TrimSpace(item)) != kindObject {
			continue
		}
		value := reflect.New(element).Elem()
		if err := decodeValue(item, value, fmt.Sprintf("%s[%d]", path, i)); err != nil {
			return err
		}
		list = reflect.Append(list, value)
	}
	v.Set(list)
	return nil
}

// objectValues is the values of a JSON object in the order they were written.
func objectValues(raw []byte) ([]json.RawMessage, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if _, err := decoder.Token(); err != nil {
		return nil, err
	}
	var values []json.RawMessage
	for decoder.More() {
		if _, err := decoder.Token(); err != nil {
			return nil, err
		}
		var value json.RawMessage
		if err := decoder.Decode(&value); err != nil {
			return nil, err
		}
		values = append(values, value)
	}
	return values, nil
}

func isEmptyList(raw []byte) bool {
	return len(raw) >= 2 && len(bytes.TrimSpace(raw[1:len(raw)-1])) == 0
}

func decodeString(raw []byte, kind byte) (string, error) {
	switch kind {
	case kindString:
		var text string
		err := json.Unmarshal(raw, &text)
		return text, err
	case kindNumber, kindBool:
		return string(raw), nil
	}
	return "", errUnreadable
}

// decodeBool reads a flag from true, 1, "1" or "true", and their opposites.
func decodeBool(raw []byte, kind byte) (bool, error) {
	text := string(raw)
	if kind == kindString {
		if json.Unmarshal(raw, &text) != nil {
			return false, errUnreadable
		}
		text = strings.ToLower(strings.TrimSpace(text))
	}
	switch text {
	case "true", "1":
		return true, nil
	case "false", "0", "":
		return false, nil
	}
	return false, errUnreadable
}

// decodeFloat reads a number, or a string holding one. An empty string is
// zero, as null is.
func decodeFloat(raw []byte, kind byte) (float64, error) {
	text, err := numberText(raw, kind)
	if err != nil || text == "" {
		return 0, err
	}
	// ParseFloat alone would take "NaN", "Infinity" and hexadecimal.
	if strings.Trim(text, "0123456789+-.eE") != "" {
		return 0, errUnreadable
	}
	return strconv.ParseFloat(text, 64)
}

// numberText is the digits of a number, whether it came bare or in quotes.
func numberText(raw []byte, kind byte) (string, error) {
	switch kind {
	case kindNumber:
		return string(raw), nil
	case kindString:
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return "", errUnreadable
		}
		return strings.TrimSpace(text), nil
	}
	return "", errUnreadable
}

// decodeInt reads a whole number, which may be written as 25, 25.0 or "25".
func decodeInt(raw []byte, kind byte) (int64, error) {
	text, err := numberText(raw, kind)
	if err != nil || text == "" {
		return 0, err
	}
	if number, err := strconv.ParseInt(text, 10, 64); err == nil {
		return number, nil
	}
	number, err := decodeFloat(raw, kind)
	if err != nil || number != math.Trunc(number) || math.Abs(number) > 1<<53 {
		return 0, errUnreadable
	}
	return int64(number), nil
}

func decodeTime(raw []byte, kind byte) (time.Time, error) {
	if kind == kindNull {
		return time.Time{}, nil
	}
	var text string
	if kind != kindString || json.Unmarshal(raw, &text) != nil {
		return time.Time{}, errUnreadable
	}
	if text = strings.TrimSpace(text); text == "" {
		return time.Time{}, nil
	}
	for _, layout := range timeLayouts {
		if moment, err := time.Parse(layout, text); err == nil {
			return moment, nil
		}
	}
	return time.Time{}, errUnreadable
}

// decodeStrings reads a list of names. Givebutter's schema calls a
// contact's tags a string while the API sends a list, so both are read: a
// list of strings, a list of objects each with a "name", or one string with
// commas between the names. Blank names are dropped. A list PHP wrote as an
// object is read as decodeSlice reads one.
func decodeStrings(raw []byte, kind byte) ([]string, error) {
	var names []string
	add := func(name string) {
		if name = strings.TrimSpace(name); name != "" {
			names = append(names, name)
		}
	}
	switch kind {
	case kindNull:
	case kindString:
		var text string
		if json.Unmarshal(raw, &text) != nil {
			return nil, errUnreadable
		}
		for name := range strings.SplitSeq(text, ",") {
			add(name)
		}
	case kindList, kindObject:
		var items []json.RawMessage
		var err error
		if kind == kindObject {
			items, err = objectValues(raw)
		} else {
			err = json.Unmarshal(raw, &items)
		}
		if err != nil {
			return nil, errUnreadable
		}
		for _, item := range items {
			item = bytes.TrimSpace(item)
			if kindOf(item) == kindObject {
				var named struct {
					Name json.RawMessage `json:"name"`
				}
				if json.Unmarshal(item, &named) != nil {
					return nil, errUnreadable
				}
				item = bytes.TrimSpace(named.Name)
			}
			if kindOf(item) == kindNull {
				continue
			}
			name, err := decodeString(item, kindOf(item))
			if err != nil {
				return nil, err
			}
			add(name)
		}
	default:
		return nil, errUnreadable
	}
	return names, nil
}

var errUnreadable = errors.New("unreadable")

// mismatch is the error for a value that is not what its field holds. It
// says what kind of value came, and never the value.
func mismatch(path string, kind byte, want string) error {
	found := map[byte]string{
		kindNull: "null", kindObject: "an object", kindList: "a list", kindString: "a string",
		kindBool: "true or false", kindNumber: "a number",
	}[kind]
	if path == "" {
		return fmt.Errorf("cannot read %s as %s", found, want)
	}
	return fmt.Errorf("field %s: cannot read %s as %s", path, found, want)
}

func join(path, name string) string {
	if path == "" {
		return name
	}
	return path + "." + name
}
