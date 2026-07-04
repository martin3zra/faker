// Package faker generates fake data for Go 1.25+. It is generic-first,
// concurrency-safe, deterministic under a seed, and extensible through a
// provider registry. The central type is Generator; create one with New.
//
//	g := faker.New(faker.WithSeed(42))
//	name := g.Name()
//
// Data shapes can be described either as Go structs (with `fake:` tags) or as
// YAML, both normalized to a single internal Schema and emitted through a
// pluggable Sink. See DESIGN.md for the full architecture.
package faker

import (
	"fmt"
	"sync"

	"github.com/martin3zra/faker/locales"
	"github.com/martin3zra/faker/providers/address"
	"github.com/martin3zra/faker/providers/internet"
	"github.com/martin3zra/faker/providers/lorem"
	"github.com/martin3zra/faker/providers/person"
	"github.com/martin3zra/faker/random"
	"github.com/martin3zra/faker/registry"
	"github.com/martin3zra/faker/unique"
)

// Generator produces fake data. It holds an immutable configuration, its own
// random source, a provider registry snapshot, and resolved locale data, so a
// single Generator is safe for concurrent use and shares no mutable state with
// other generators.
type Generator struct {
	cfg  config
	src  random.Source
	reg  *registry.Registry
	loc  *locales.Data
	uniq *unique.Tracker
}

// New constructs a Generator from the supplied Options. Configuration is
// immutable after construction. It panics only if the embedded English locale
// base is corrupt, which is a build-time invariant rather than a runtime error.
func New(opts ...Option) *Generator {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}

	src := cfg.source
	if src == nil {
		src = random.NewSource(cfg.seed)
	}

	reg := cfg.registry
	if reg == nil {
		reg = defaultRegistry().Clone()
	}

	loc, err := locales.Load(cfg.locale)
	if err != nil {
		panic(fmt.Sprintf("faker: new: %v", err))
	}

	uniq := cfg.unique
	if uniq == nil {
		uniq = unique.New(unique.DefaultRetries)
	}

	return &Generator{cfg: cfg, src: src, reg: reg, loc: loc, uniq: uniq}
}

// Locale reports the locale this Generator was configured with.
func (g *Generator) Locale() string { return g.cfg.locale }

// Value generates a value for the given provider key (e.g. "email"). It returns
// ErrUnknownProvider if no provider is registered for the key. This is the safe,
// dynamic form; the typed convenience methods below wrap it.
func (g *Generator) Value(key string) (any, error) {
	p, ok := g.reg.Resolve(key)
	if !ok {
		return nil, fmt.Errorf("%w: %q", ErrUnknownProvider, key)
	}
	return p.Generate(key, registry.Context{Rand: g.src, Locale: g.loc})
}

// str is the convenience-method helper. A missing built-in provider or a
// non-string result is a programmer error (wiring bug), so it panics rather
// than complicating every accessor's signature.
func (g *Generator) str(key string) string {
	v, err := g.Value(key)
	if err != nil {
		panic(err)
	}
	s, ok := v.(string)
	if !ok {
		panic(fmt.Sprintf("faker: provider %q returned %T, want string", key, v))
	}
	return s
}

// Personal names.
func (g *Generator) Name() string      { return g.str("name") }
func (g *Generator) FirstName() string { return g.str("first_name") }
func (g *Generator) LastName() string  { return g.str("last_name") }

// Internet.
func (g *Generator) Email() string    { return g.str("email") }
func (g *Generator) Username() string { return g.str("username") }
func (g *Generator) URL() string      { return g.str("url") }
func (g *Generator) Domain() string   { return g.str("domain") }
func (g *Generator) IPv4() string     { return g.str("ipv4") }

// Address.
func (g *Generator) City() string    { return g.str("city") }
func (g *Generator) Country() string { return g.str("country") }
func (g *Generator) Street() string  { return g.str("street") }
func (g *Generator) Zip() string     { return g.str("zip") }

// Text.
func (g *Generator) Word() string      { return g.str("word") }
func (g *Generator) Sentence() string  { return g.str("sentence") }
func (g *Generator) Paragraph() string { return g.str("paragraph") }

// Numeric primitives draw directly from the random source; they need no locale
// data and stay outside the provider system.

// Int returns a non-negative pseudo-random int.
func (g *Generator) Int() int { return int(g.src.Uint64() >> 1) }

// IntRange returns a pseudo-random int in [min,max].
func (g *Generator) IntRange(min, max int) int { return random.IntRange(g.src, min, max) }

// Float64 returns a pseudo-random float in [0.0,1.0).
func (g *Generator) Float64() float64 { return random.Float64(g.src) }

// Bool returns a pseudo-random boolean.
func (g *Generator) Bool() bool { return g.src.Uint64()&1 == 1 }

// Default provider registry, built once and cloned per Generator.

var (
	defaultRegOnce sync.Once
	defaultReg     *registry.Registry
)

func defaultRegistry() *registry.Registry {
	defaultRegOnce.Do(func() {
		defaultReg = registry.New()
		defaultReg.Register(person.Provider{})
		defaultReg.Register(internet.Provider{})
		defaultReg.Register(address.Provider{})
		defaultReg.Register(lorem.Provider{})
	})
	return defaultReg
}

// RegisterProvider adds p to the default registry. Generators created afterward
// (without WithRegistry) include it; existing generators are unaffected, since
// each takes an immutable snapshot at construction.
func RegisterProvider(p registry.Provider) {
	defaultRegistry().Register(p)
}
