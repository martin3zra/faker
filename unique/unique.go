// Package unique enforces value uniqueness within a scope. A Tracker records
// the values already produced per scope (typically a field name) and retries
// generation on collision, failing with ErrExhausted rather than looping
// forever. A Tracker is safe for concurrent use.
package unique

import (
	"errors"
	"sync"
)

// ErrExhausted is returned when a fresh value could not be produced within the
// retry budget.
var ErrExhausted = errors.New("unique: retries exhausted")

// DefaultRetries is the retry budget used by New when maxRetries <= 0.
const DefaultRetries = 100

// Tracker remembers produced values per scope and enforces uniqueness.
type Tracker struct {
	mu      sync.Mutex
	seen    map[string]map[any]struct{}
	retries int
}

// New returns a Tracker with the given retry budget. A non-positive budget
// falls back to DefaultRetries.
func New(maxRetries int) *Tracker {
	if maxRetries <= 0 {
		maxRetries = DefaultRetries
	}
	return &Tracker{seen: make(map[string]map[any]struct{}), retries: maxRetries}
}

// Retry calls gen until it yields a value not seen before in scope, records it,
// and returns it. It returns ErrExhausted if every attempt collided, or gen's
// error if generation itself fails. The generated value must be comparable
// (usable as a map key); scalars and strings always are.
func (t *Tracker) Retry(scope string, gen func() (any, error)) (any, error) {
	for range t.retries {
		v, err := gen()
		if err != nil {
			return nil, err
		}
		if t.add(scope, v) {
			return v, nil
		}
	}
	return nil, ErrExhausted
}

func (t *Tracker) add(scope string, v any) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	m := t.seen[scope]
	if m == nil {
		m = make(map[any]struct{})
		t.seen[scope] = m
	}
	if _, ok := m[v]; ok {
		return false
	}
	m[v] = struct{}{}
	return true
}

// Reset clears all recorded values, allowing the tracker to be reused.
func (t *Tracker) Reset() {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.seen = make(map[string]map[any]struct{})
}
