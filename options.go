package faker

import "github.com/martin3zra/faker/random"

// Option configures a Generator at construction time. Options are applied once
// in New; configuration is immutable thereafter.
type Option func(*config)

// WithSeed sets the seed for the default random source, making output
// deterministic: the same seed yields the same stream. Ignored if WithRand is
// also supplied.
func WithSeed(seed int64) Option {
	return func(c *config) { c.seed = seed }
}

// WithLocale selects the locale used by locale-aware providers (for example
// "en", "es", "fr"). Unknown or unpopulated locales fall back to English.
func WithLocale(tag string) Option {
	return func(c *config) {
		if tag != "" {
			c.locale = tag
		}
	}
}

// WithRand injects a custom random.Source, overriding the seeded default. Useful
// for tests (recording sources) or crypto-backed entropy.
func WithRand(src random.Source) Option {
	return func(c *config) { c.source = src }
}
