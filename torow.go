package faker

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

// RowTag is the struct-tag key controlling column names in ToRow.
const RowTag = "db"

// ToRow projects a struct (or pointer to struct) into a Row using its scalar
// fields. Column names come from the `db:"col"` tag, falling back to the
// snake_cased field name; `db:"-"` skips a field.
//
// Only scalar columns are emitted: strings, numbers, bools, and time.Time.
// Slices, maps, and nested structs are treated as relations and omitted — they
// are persisted separately (see builder.Has / builder.For). Pointers to scalars
// are dereferenced; nil pointers become a nil column value.
func ToRow(v any) (Row, error) {
	rv := reflect.ValueOf(v)
	for rv.Kind() == reflect.Ptr {
		if rv.IsNil() {
			return nil, fmt.Errorf("faker: ToRow(nil pointer)")
		}
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("faker: ToRow requires a struct, got %s", rv.Kind())
	}

	t := rv.Type()
	row := make(Row, t.NumField())
	for i := range t.NumField() {
		sf := t.Field(i)
		if sf.PkgPath != "" { // unexported
			continue
		}
		col, skip := columnName(sf)
		if skip {
			continue
		}
		fv := rv.Field(i)
		val, ok := scalarValue(fv)
		if !ok {
			continue // relation / non-scalar: omitted
		}
		row[col] = val
	}
	return row, nil
}

func columnName(sf reflect.StructField) (name string, skip bool) {
	tag := sf.Tag.Get(RowTag)
	if tag == "-" {
		return "", true
	}
	if tag != "" {
		if comma := strings.IndexByte(tag, ','); comma >= 0 {
			tag = tag[:comma]
		}
		if tag != "" {
			return tag, false
		}
	}
	return snakeCase(sf.Name), false
}

// scalarValue returns the column value for a scalar field, or ok=false if the
// field is a relation/non-scalar that should be omitted.
func scalarValue(fv reflect.Value) (any, bool) {
	if fv.Kind() == reflect.Ptr {
		if fv.IsNil() {
			return nil, true // nil scalar column
		}
		fv = fv.Elem()
	}
	if fv.Type() == reflect.TypeFor[time.Time]() {
		return fv.Interface(), true
	}
	switch fv.Kind() {
	case reflect.String,
		reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return fv.Interface(), true
	default:
		return nil, false
	}
}

// snakeCase converts an exported Go field name to snake_case (ID -> id,
// CreatedAt -> created_at, HTTPStatus -> http_status).
func snakeCase(s string) string {
	var b strings.Builder
	runes := []rune(s)
	for i, r := range runes {
		if r >= 'A' && r <= 'Z' {
			if i > 0 {
				prev := runes[i-1]
				next := rune(0)
				if i+1 < len(runes) {
					next = runes[i+1]
				}
				prevLower := prev >= 'a' && prev <= 'z'
				prevDigit := prev >= '0' && prev <= '9'
				nextLower := next >= 'a' && next <= 'z'
				if prevLower || prevDigit || (isUpper(prev) && nextLower) {
					b.WriteByte('_')
				}
			}
			b.WriteRune(r - 'A' + 'a')
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

func isUpper(r rune) bool { return r >= 'A' && r <= 'Z' }
