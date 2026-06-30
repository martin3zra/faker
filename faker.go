// Package faker generates fake data for Go 1.25+. It is generic-first,
// concurrency-safe, deterministic under a seed, and extensible through a
// provider registry. The central type is Generator; create one with New.
//
//	g := faker.New(faker.WithSeed(42))
//	n := g.Int()
//
// Data shapes can be described either as Go structs (with `fake:` tags) or as
// YAML, both normalized to a single internal Schema and emitted through a
// pluggable Sink. See DESIGN.md for the full architecture.
package faker

import "github.com/martin3zra/faker/random"

// Generator produces fake data. It holds an immutable configuration and its own
// random source, so a single Generator is safe for concurrent use and never
// shares mutable state with other generators.
type Generator struct {
	cfg config
	src random.Source
}

// New constructs a Generator from the supplied Options. Configuration is
// immutable after construction.
func New(opts ...Option) *Generator {
	cfg := defaultConfig()
	for _, opt := range opts {
		opt(&cfg)
	}
	src := cfg.source
	if src == nil {
		src = random.NewSource(cfg.seed)
	}
	return &Generator{cfg: cfg, src: src}
}

// Locale reports the locale this Generator was configured with.
func (g *Generator) Locale() string { return g.cfg.locale }

// Int returns a non-negative pseudo-random int.
//
// This is a placeholder primitive proving the random wiring; primitives move
// behind providers in Phase 2 (see DESIGN.md §9).
func (g *Generator) Int() int {
	return int(g.src.Uint64() >> 1)
}

// IntRange returns a pseudo-random int in [min,max].
func (g *Generator) IntRange(min, max int) int {
	return random.IntRange(g.src, min, max)
}

// Float64 returns a pseudo-random float in [0.0,1.0).
func (g *Generator) Float64() float64 {
	return random.Float64(g.src)
}

// Bool returns a pseudo-random boolean.
func (g *Generator) Bool() bool {
	return g.src.Uint64()&1 == 1
}
