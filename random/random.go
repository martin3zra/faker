// Package random defines the random source abstraction used by every
// Generator. There is no package-level rand: each Generator owns its own
// Source so output is deterministic per seed and safe under concurrency.
package random

import (
	"math/rand/v2"
	"sync"
)

// Source is the minimal entropy primitive. Higher-level helpers (Intn,
// Float64, Pick, Shuffle) are built on top of it in this package.
type Source interface {
	// Uint64 returns a uniformly distributed random 64-bit value.
	Uint64() uint64
}

// NewSource returns the default Source, a math/rand/v2 generator seeded
// deterministically from seed. The returned Source is safe for concurrent use.
func NewSource(seed int64) Source {
	return &lockedSource{
		r: rand.New(rand.NewPCG(uint64(seed), 0x9e3779b97f4a7c15)),
	}
}

type lockedSource struct {
	mu sync.Mutex
	r  *rand.Rand
}

func (s *lockedSource) Uint64() uint64 {
	s.mu.Lock()
	v := s.r.Uint64()
	s.mu.Unlock()
	return v
}

// Intn returns a uniform value in [0,n). It panics if n <= 0, matching the
// convention of the standard library.
func Intn(s Source, n int) int {
	if n <= 0 {
		panic("random: Intn requires n > 0")
	}
	return int(s.Uint64() % uint64(n))
}

// IntRange returns a uniform value in [min,max]. If min > max the bounds are
// swapped so the call never panics on caller ordering.
func IntRange(s Source, min, max int) int {
	if min > max {
		min, max = max, min
	}
	return min + Intn(s, max-min+1)
}

// Float64 returns a uniform value in [0.0,1.0).
func Float64(s Source) float64 {
	// 53-bit mantissa, matching math/rand/v2.Float64.
	return float64(s.Uint64()>>11) / (1 << 53)
}

// Bytes returns n random bytes drawn from s.
func Bytes(s Source, n int) []byte {
	b := make([]byte, n)
	for i := 0; i < n; i += 8 {
		v := s.Uint64()
		for j := 0; j < 8 && i+j < n; j++ {
			b[i+j] = byte(v >> (8 * j))
		}
	}
	return b
}

// Digits returns a string of n random decimal digits.
func Digits(s Source, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = byte('0' + Intn(s, 10))
	}
	return string(b)
}

// Pick returns a uniformly chosen element of xs. It panics if xs is empty.
func Pick[T any](s Source, xs []T) T {
	if len(xs) == 0 {
		panic("random: Pick on empty slice")
	}
	return xs[Intn(s, len(xs))]
}
