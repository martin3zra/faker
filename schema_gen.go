package faker

import (
	"errors"
	"fmt"
	"io"
	"reflect"
	"strings"

	"github.com/martin3zra/faker/random"
	"github.com/martin3zra/faker/tags"
	"github.com/martin3zra/faker/unique"
	yaml "gopkg.in/yaml.v3"
)

// LoadSpec decodes a YAML fake-spec into a Schema. The YAML shape is:
//
//	entity: Customer
//	count: 100
//	fields:
//	  - name: Email   provider: email   unique: true
//	  - name: Age     provider: int     between: [18, 65]
//	  - name: Status  provider: oneof   values: [active, pending]
//
// Both struct tags and this YAML normalize to the same Schema/FieldSpec model,
// so the generation engine is agnostic to the front-end (see DESIGN.md §4).
func LoadSpec(r io.Reader) (Schema, error) {
	var doc yamlSpec
	dec := yaml.NewDecoder(r)
	if err := dec.Decode(&doc); err != nil {
		return Schema{}, fmt.Errorf("%w: %v", ErrInvalidSpec, err)
	}
	return doc.toSchema()
}

type yamlSpec struct {
	Entity string      `yaml:"entity"`
	Count  int         `yaml:"count"`
	Fields []yamlField `yaml:"fields"`
}

type yamlField struct {
	Name     string    `yaml:"name"`
	Provider string    `yaml:"provider"`
	Unique   bool      `yaml:"unique"`
	Nullable int       `yaml:"nullable"`
	Between  []float64 `yaml:"between"`
	Values   []string  `yaml:"values"` // oneof
	Len      int       `yaml:"len"`
	Default  *string   `yaml:"default"`
}

func (s yamlSpec) toSchema() (Schema, error) {
	if s.Entity == "" {
		return Schema{}, fmt.Errorf("%w: missing entity", ErrInvalidSpec)
	}
	out := Schema{Entity: s.Entity, Count: s.Count}
	for i, f := range s.Fields {
		if f.Name == "" {
			return Schema{}, fmt.Errorf("%w: field %d missing name", ErrInvalidSpec, i)
		}
		if len(f.Between) != 0 && len(f.Between) != 2 {
			return Schema{}, fmt.Errorf("%w: field %q between needs 2 values", ErrInvalidSpec, f.Name)
		}
		d := map[string]any{}
		if f.Unique {
			d["unique"] = true
		}
		if f.Nullable > 0 {
			d["nullable"] = f.Nullable
		}
		if len(f.Between) == 2 {
			d["between"] = [2]float64{f.Between[0], f.Between[1]}
		}
		if len(f.Values) > 0 {
			d["oneof"] = f.Values
		}
		if f.Len > 0 {
			d["len"] = f.Len
		}
		if f.Default != nil {
			d["default"] = *f.Default
		}
		out.Fields = append(out.Fields, FieldSpec{Name: f.Name, Provider: f.Provider, Directives: d})
	}
	return out, nil
}

// Generate produces s.Count rows from the schema, collecting them in memory.
func (g *Generator) Generate(s Schema) (Rows, error) {
	var rows Rows
	if err := g.GenerateInto(s, MemorySink(&rows)); err != nil {
		return nil, err
	}
	return rows, nil
}

// GenerateInto generates s.Count rows and writes each to dst. The sink is
// opened once, written per row, and closed exactly once (even on error).
func (g *Generator) GenerateInto(s Schema, dst Sink) error {
	if err := dst.Open(s); err != nil {
		return err
	}
	var genErr error
	for range s.Count {
		row, err := g.row(s)
		if err != nil {
			genErr = err
			break
		}
		if err := dst.Write(row); err != nil {
			genErr = err
			break
		}
	}
	if err := dst.Close(); err != nil && genErr == nil {
		return err
	}
	return genErr
}

// FillSchema overlays a Schema's field directives onto the struct pointed to by
// ptr, matching schema field names to struct field names case-insensitively.
// Fields not present in the schema are left untouched, so the common pattern is
// to generate a base value from struct tags first, then overlay YAML directives
// (which win). ptr must be a non-nil pointer to a struct.
func (g *Generator) FillSchema(ptr any, s Schema) error {
	rv := reflect.ValueOf(ptr)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return fmt.Errorf("faker: FillSchema requires a non-nil pointer, got %T", ptr)
	}
	ev := rv.Elem()
	if ev.Kind() != reflect.Struct {
		return fmt.Errorf("faker: FillSchema requires a pointer to a struct, got %s", ev.Kind())
	}
	for _, fs := range s.Fields {
		name := fs.Name
		fv := ev.FieldByNameFunc(func(n string) bool { return strings.EqualFold(n, name) })
		if !fv.IsValid() || !fv.CanSet() {
			continue
		}
		val, err := g.nativeField(specTag(fs), fs.Name)
		if err != nil {
			return &FieldError{Field: fs.Name, Err: err}
		}
		if val == nil {
			fv.SetZero()
			continue
		}
		if err := setAny(fv, val); err != nil {
			return &FieldError{Field: fs.Name, Err: err}
		}
	}
	return nil
}

func (g *Generator) row(s Schema) (Row, error) {
	row := make(Row, len(s.Fields))
	for _, f := range s.Fields {
		v, err := g.nativeField(specTag(f), f.Name)
		if err != nil {
			return nil, &FieldError{Field: f.Name, Err: err}
		}
		row[f.Name] = v
	}
	return row, nil
}

// nativeField wraps nativeValue with unique-retry keyed by the field name.
func (g *Generator) nativeField(tag tags.Tag, scope string) (any, error) {
	if !tag.Unique || g.uniq == nil {
		return g.nativeValue(tag)
	}
	base := tag
	base.Unique = false
	v, err := g.uniq.Retry(scope, func() (any, error) { return g.nativeValue(base) })
	if err != nil {
		if errors.Is(err, unique.ErrExhausted) {
			return nil, ErrUniqueExhausted
		}
		return nil, err
	}
	return v, nil
}

// nativeValue produces a value for a schema field. Unlike fill it has no Go
// target type: the value is the provider's native output. Type-name providers
// (string/int/float/bool) yield the corresponding primitive; any other provider
// name is resolved through the registry.
func (g *Generator) nativeValue(tag tags.Tag) (any, error) {
	if tag.Nullable >= 0 && random.IntRange(g.src, 1, 100) <= tag.Nullable {
		return nil, nil
	}
	if len(tag.OneOf) > 0 {
		return random.Pick(g.src, tag.OneOf), nil
	}
	if tag.DefaultSet && tag.Provider == "" {
		return tag.Default, nil
	}
	switch tag.Provider {
	case "int":
		return g.intFromTag(tag), nil
	case "float":
		if tag.Between != nil {
			return g.floatFromTag(tag), nil
		}
		return g.Float64(), nil
	case "bool":
		return g.Bool(), nil
	case "string":
		return applyLen(g.str("word"), tag.Len), nil
	case "":
		if tag.Between != nil {
			return g.intFromTag(tag), nil
		}
		return applyLen(g.str("word"), tag.Len), nil
	default:
		val, err := g.Value(tag.Provider)
		if err != nil {
			return nil, err
		}
		if tag.Len > 0 {
			if s, ok := val.(string); ok {
				val = applyLen(s, tag.Len)
			}
		}
		return val, nil
	}
}

// specTag converts a FieldSpec's directive map into a normalized tags.Tag so
// the schema path reuses the same directive semantics as struct tags.
func specTag(f FieldSpec) tags.Tag {
	t := tags.Tag{Provider: f.Provider, Nullable: -1}
	if v, ok := f.Directives["unique"].(bool); ok {
		t.Unique = v
	}
	if v, ok := f.Directives["nullable"].(int); ok {
		t.Nullable = v
	}
	if v, ok := f.Directives["between"].([2]float64); ok {
		t.Between = &tags.Range{Min: v[0], Max: v[1]}
	}
	if v, ok := f.Directives["oneof"].([]string); ok {
		t.OneOf = v
	}
	if v, ok := f.Directives["len"].(int); ok {
		t.Len = v
	}
	if v, ok := f.Directives["default"].(string); ok {
		t.Default = v
		t.DefaultSet = true
	}
	return t
}
