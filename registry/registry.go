// Package registry holds the thread-safe provider registry. Providers register
// the keys they can generate; the generation engine resolves a key to its
// provider once and reuses the result on the hot path.
package registry

import (
	"errors"
	"maps"
	"sync"

	"github.com/martin3zra/faker/locales"
	"github.com/martin3zra/faker/random"
)

// ErrKey is returned by a provider asked for a key it does not serve. It should
// not occur in normal use because the registry only routes known keys.
var ErrKey = errors.New("registry: unsupported key")

// Context is passed to a provider on each generation. It carries the random
// source and the resolved locale data. It is read-only from the provider's
// point of view. Future fields (e.g. a unique tracker) are added here without
// changing the Provider contract.
type Context struct {
	Rand   random.Source
	Locale *locales.Data
}

// Pick returns a random element of the named locale list (with English
// fallback). It panics only if the list is empty in every locale, which is a
// data error rather than a runtime condition.
func (c Context) Pick(listKey string) string {
	return random.Pick(c.Rand, c.Locale.List(listKey))
}

// Intn returns a random int in [0,n).
func (c Context) Intn(n int) int { return random.Intn(c.Rand, n) }

// Provider produces values for one or more string keys (e.g. "name", "email").
// A provider owns its generators and any locale data it needs. Implementations
// must be safe for concurrent use; all mutable state belongs in Context.
type Provider interface {
	// Keys lists every key this provider can generate.
	Keys() []string
	// Generate produces a value for key using ctx. It returns an error only for
	// genuinely unproducible input, not for normal generation.
	Generate(key string, ctx Context) (any, error)
}

// Registry maps generation keys to providers. It is safe for concurrent use.
type Registry struct {
	mu        sync.RWMutex
	providers map[string]Provider
}

// New returns an empty Registry.
func New() *Registry {
	return &Registry{providers: make(map[string]Provider)}
}

// Register adds p under every key it reports. Later registrations override
// earlier ones for the same key, allowing callers to replace built-ins.
func (r *Registry) Register(p Provider) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, k := range p.Keys() {
		r.providers[k] = p
	}
}

// Resolve returns the provider registered for key.
func (r *Registry) Resolve(key string) (Provider, bool) {
	r.mu.RLock()
	p, ok := r.providers[key]
	r.mu.RUnlock()
	return p, ok
}

// Keys returns every registered key. Order is unspecified.
func (r *Registry) Keys() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.providers))
	for k := range r.providers {
		out = append(out, k)
	}
	return out
}

// Clone returns an independent copy sharing the same Provider values. Mutating
// the clone (Register) does not affect the original, which keeps a Generator's
// configured registry immutable from the outside.
func (r *Registry) Clone() *Registry {
	r.mu.RLock()
	defer r.mu.RUnlock()
	cp := make(map[string]Provider, len(r.providers))
	maps.Copy(cp, r.providers)
	return &Registry{providers: cp}
}
