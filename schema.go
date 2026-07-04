package faker

// FieldSpec is the normalized description of a single field to generate. Both
// the struct-tag parser and the YAML decoders produce FieldSpec values, so the
// generation engine is agnostic to where a spec originated (see DESIGN.md §4).
type FieldSpec struct {
	// Name is the output key / struct field name.
	Name string
	// Provider is the registry key that produces the value, e.g. "email".
	Provider string
	// Directives carries parsed constraints (between, len, oneof, nullable,
	// unique, ...). Kept open as a map so new directives need no struct change.
	Directives map[string]any
}

// Schema is a front-end-independent description of an entity to generate. It is
// the single internal model that Go structs, YAML fake-specs, and camel
// compact specs all normalize to.
type Schema struct {
	Entity string
	Count  int
	Fields []FieldSpec
	// States lists named states declared in the spec (e.g. void, paid). The
	// builder package turns each into a state that sets the status field.
	States []string
}

// Row is one generated record. A typed fast-path may be added later; the map
// form keeps sinks and front-ends decoupled for now.
type Row = map[string]any

// Rows is an ordered collection of generated records.
type Rows = []Row
