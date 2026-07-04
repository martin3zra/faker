// Package builder provides fluent, type-safe test-data factories on top of a
// faker Generator. A Factory generates a base value, then applies ordered
// mutations — ad-hoc traits, named states, and per-field overrides — before
// producing one or many values.
//
//	customer := builder.New[Customer](g).
//		With(Active, CreditLimit(1000)).
//		Build()
//
// States can also be declared in a camel spec and applied by name:
//
//	invoices := builder.FromSchema[Invoice](g, schema).
//		State("paid").
//		Count(5).
//		Many()
//
// This is the runtime core (no code generation). A future CLI can emit typed
// method sugar (e.g. .Active().CreditLimit(1000)) that calls into this package.
package builder

import (
	"fmt"
	"reflect"

	"github.com/martin3zra/faker"
)

// Trait mutates a generated value in place. Traits are the building blocks of
// states and overrides.
type Trait[T any] func(*T)

// Factory builds values of type T. It is not safe for concurrent use; create
// one per goroutine (the underlying Generator may be shared).
type Factory[T any] struct {
	g      *faker.Generator
	states map[string]Trait[T]
	stack  []Trait[T]
	n      int
	err    error
}

// New returns a Factory that draws base values from g.
func New[T any](g *faker.Generator) *Factory[T] {
	return &Factory[T]{g: g, states: make(map[string]Trait[T]), n: 1}
}

// DefineState registers a named state so it can later be applied with State.
// Defining the same name twice replaces the earlier definition.
func (f *Factory[T]) DefineState(name string, t Trait[T]) *Factory[T] {
	f.states[name] = t
	return f
}

// State queues one or more previously-defined named states. An unknown name is
// recorded as an error surfaced by One/Many/Build.
func (f *Factory[T]) State(names ...string) *Factory[T] {
	for _, name := range names {
		t, ok := f.states[name]
		if !ok {
			f.setErr(fmt.Errorf("builder: unknown state %q", name))
			continue
		}
		f.stack = append(f.stack, t)
	}
	return f
}

// With queues ad-hoc traits, applied in order after the base value is generated.
func (f *Factory[T]) With(traits ...Trait[T]) *Factory[T] {
	f.stack = append(f.stack, traits...)
	return f
}

// Set queues a single field override expressed as a trait. It is sugar for
// With(one trait) that reads well inline.
func (f *Factory[T]) Set(t Trait[T]) *Factory[T] {
	f.stack = append(f.stack, t)
	return f
}

// Count sets how many values Many produces. Values < 1 are treated as 1.
func (f *Factory[T]) Count(n int) *Factory[T] {
	if n < 1 {
		n = 1
	}
	f.n = n
	return f
}

// One generates a single value with all queued traits applied in order.
func (f *Factory[T]) One() (T, error) {
	var zero T
	if f.err != nil {
		return zero, f.err
	}
	v, err := faker.Struct[T](f.g)
	if err != nil {
		return zero, err
	}
	for _, t := range f.stack {
		t(&v)
	}
	return v, nil
}

// Many generates Count values, each independently generated then mutated by the
// same queued traits.
func (f *Factory[T]) Many() ([]T, error) {
	if f.err != nil {
		return nil, f.err
	}
	out := make([]T, f.n)
	for i := range out {
		v, err := f.One()
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// Build is One without the error, for tests that treat generation failure as
// fatal. It panics if generation errors (e.g. an unknown state or bad tag).
func (f *Factory[T]) Build() T {
	v, err := f.One()
	if err != nil {
		panic(err)
	}
	return v
}

func (f *Factory[T]) setErr(err error) {
	if f.err == nil {
		f.err = err
	}
}

// FromSchema builds a Factory whose named states come from schema.States. Each
// state name is turned into a trait that sets the model's status field (named
// "Status" by default; override with statusField) to the state name. This is
// the convention wiring for camel `state:` declarations.
func FromSchema[T any](g *faker.Generator, schema faker.Schema, statusField ...string) *Factory[T] {
	field := "Status"
	if len(statusField) > 0 && statusField[0] != "" {
		field = statusField[0]
	}
	f := New[T](g)
	for _, name := range schema.States {
		state := name // capture
		f.DefineState(state, func(v *T) { setStringField(v, field, state) })
	}
	return f
}

func setStringField[T any](v *T, field, val string) {
	rv := reflect.ValueOf(v).Elem()
	fv := rv.FieldByName(field)
	if fv.IsValid() && fv.CanSet() && fv.Kind() == reflect.String {
		fv.SetString(val)
	}
}
