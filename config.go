package faker

import "github.com/martin3zra/faker/random"

// config is the immutable configuration of a Generator. It is assembled once in
// New from the supplied Options and never mutated afterward, which keeps a
// Generator safe for concurrent use.
type config struct {
	seed   int64
	locale string
	source random.Source
}

// defaultConfig returns the baseline configuration before any Option is
// applied: English locale, seed 0.
func defaultConfig() config {
	return config{
		seed:   0,
		locale: "en",
	}
}
