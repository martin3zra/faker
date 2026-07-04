package internal

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/martin3zra/faker/tags"
)

// Field is the cached description of one struct field.
type Field struct {
	Index    int          // index into the struct
	Name     string       // Go field name
	Tag      tags.Tag     // parsed `fake:` tag
	Type     reflect.Type // field type
	Embedded bool         // anonymous embedded field
}

// StructMeta is the cached analysis of a struct type. Building it requires
// reflection; it is computed once per type and reused thereafter.
type StructMeta struct {
	Type   reflect.Type
	Fields []Field
}

var cache sync.Map // reflect.Type -> *StructMeta

// Describe analyses a struct type and returns its cached metadata. Unexported
// fields are skipped. It returns an error if t is not a struct or if any field
// carries a malformed `fake:` tag.
func Describe(t reflect.Type) (*StructMeta, error) {
	if v, ok := cache.Load(t); ok {
		return v.(*StructMeta), nil
	}
	if t.Kind() != reflect.Struct {
		return nil, fmt.Errorf("internal: Describe requires a struct, got %s", t.Kind())
	}

	m := &StructMeta{Type: t}
	for i := range t.NumField() {
		sf := t.Field(i)
		if sf.PkgPath != "" { // unexported
			continue
		}
		tag, err := tags.Parse(sf.Tag.Get(tags.Key))
		if err != nil {
			return nil, fmt.Errorf("internal: field %s.%s: %w", t.Name(), sf.Name, err)
		}
		if tag.Skip {
			continue
		}
		m.Fields = append(m.Fields, Field{
			Index:    i,
			Name:     sf.Name,
			Tag:      tag,
			Type:     sf.Type,
			Embedded: sf.Anonymous,
		})
	}

	actual, _ := cache.LoadOrStore(t, m)
	return actual.(*StructMeta), nil
}
