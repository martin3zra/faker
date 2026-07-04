package faker

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/martin3zra/faker/tags"
	yaml "gopkg.in/yaml.v3"
)

// LoadCamel decodes a compact, camel-flavored spec into a Schema. The entity
// name is given by a flexible top-level key (model, record, resource, type,
// builder, or entity), and each prop is "field: <type-or-provider> <directives>"
// where directives are space-separated and use a colon separator:
//
//	model: customer
//	count: 100
//	props:
//	  - name: string unique
//	  - age: int between:18,25
//	  - email: email unique
//	  - status: oneof:active,pending
//
// Types (string/int/float/bool) and providers (email/name/city/...) share the
// same first-token slot. This is the same directive set as struct tags, just in
// a terser inline form, and it produces the same Schema (see DESIGN.md §4).
func LoadCamel(r io.Reader) (Schema, error) {
	var root yaml.Node
	if err := yaml.NewDecoder(r).Decode(&root); err != nil {
		return Schema{}, fmt.Errorf("%w: %v", ErrInvalidSpec, err)
	}
	if root.Kind != yaml.DocumentNode || len(root.Content) == 0 {
		return Schema{}, fmt.Errorf("%w: empty document", ErrInvalidSpec)
	}
	doc := root.Content[0]
	if doc.Kind != yaml.MappingNode {
		return Schema{}, fmt.Errorf("%w: top level must be a mapping", ErrInvalidSpec)
	}

	var out Schema
	for i := 0; i+1 < len(doc.Content); i += 2 {
		key := doc.Content[i].Value
		val := doc.Content[i+1]
		switch key {
		case "props", "fields":
			fields, err := parseProps(val)
			if err != nil {
				return Schema{}, err
			}
			out.Fields = fields
		case "count":
			n, err := strconv.Atoi(val.Value)
			if err != nil {
				return Schema{}, fmt.Errorf("%w: count %q: %v", ErrInvalidSpec, val.Value, err)
			}
			out.Count = n
		case "state", "states":
			names, err := parseStates(val)
			if err != nil {
				return Schema{}, err
			}
			out.States = names
		default:
			if out.Entity == "" {
				out.Entity = val.Value
			}
		}
	}

	if out.Entity == "" {
		return Schema{}, fmt.Errorf("%w: missing entity name (model/record/...)", ErrInvalidSpec)
	}
	if len(out.Fields) == 0 {
		return Schema{}, fmt.Errorf("%w: no props", ErrInvalidSpec)
	}
	return out, nil
}

func parseStates(seq *yaml.Node) ([]string, error) {
	if seq.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("%w: state must be a list", ErrInvalidSpec)
	}
	names := make([]string, 0, len(seq.Content))
	for _, item := range seq.Content {
		if item.Value == "" {
			return nil, fmt.Errorf("%w: empty state name", ErrInvalidSpec)
		}
		names = append(names, item.Value)
	}
	return names, nil
}

func parseProps(seq *yaml.Node) ([]FieldSpec, error) {
	if seq.Kind != yaml.SequenceNode {
		return nil, fmt.Errorf("%w: props must be a list", ErrInvalidSpec)
	}
	fields := make([]FieldSpec, 0, len(seq.Content))
	for _, item := range seq.Content {
		if item.Kind != yaml.MappingNode || len(item.Content) != 2 {
			return nil, fmt.Errorf("%w: each prop must be a single 'field: spec' mapping", ErrInvalidSpec)
		}
		name := item.Content[0].Value
		spec := item.Content[1].Value
		fs, err := parseCompactSpec(name, spec)
		if err != nil {
			return nil, err
		}
		fields = append(fields, fs)
	}
	return fields, nil
}

// parseCompactSpec turns "int between:18,25" into a FieldSpec by normalizing the
// inline form into the struct-tag grammar and reusing the tag parser.
func parseCompactSpec(name, spec string) (FieldSpec, error) {
	toks := strings.Fields(spec)
	normalized := make([]string, len(toks))
	for i, tok := range toks {
		normalized[i] = strings.Replace(tok, ":", "=", 1)
	}
	tag, err := tags.Parse(strings.Join(normalized, ","))
	if err != nil {
		return FieldSpec{}, fmt.Errorf("%w: field %q: %v", ErrInvalidSpec, name, err)
	}
	return tagToFieldSpec(name, tag), nil
}

// tagToFieldSpec projects a parsed Tag into a FieldSpec directive map, the
// inverse of specTag, so both YAML front-ends share the same Schema model.
func tagToFieldSpec(name string, t tags.Tag) FieldSpec {
	d := map[string]any{}
	if t.Unique {
		d["unique"] = true
	}
	if t.Nullable >= 0 {
		d["nullable"] = t.Nullable
	}
	if t.Between != nil {
		d["between"] = [2]float64{t.Between.Min, t.Between.Max}
	}
	if len(t.OneOf) > 0 {
		d["oneof"] = t.OneOf
	}
	if t.Len > 0 {
		d["len"] = t.Len
	}
	if t.DefaultSet {
		d["default"] = t.Default
	}
	return FieldSpec{Name: name, Provider: t.Provider, Directives: d}
}
