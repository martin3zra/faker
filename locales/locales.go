// Package locales loads embedded JSON locale assets. A locale is a set of named
// string lists (first_name, city, ...). Lookups that miss in the requested
// locale fall back to English, so a partially populated locale still works.
package locales

import (
	"embed"
	"encoding/json"
	"fmt"
	"sync"
)

//go:embed data/*.json
var assets embed.FS

// Fallback is the locale tag every other locale falls back to.
const Fallback = "en"

// Data is an immutable, parsed locale. It is safe for concurrent reads.
type Data struct {
	tag      string
	lists    map[string][]string
	fallback *Data // nil for the English base
}

// Tag reports the locale tag this Data was loaded for.
func (d *Data) Tag() string { return d.tag }

// List returns the named string list for this locale. If the key is absent or
// empty it falls back to English; an unknown key returns nil.
func (d *Data) List(key string) []string {
	if v := d.lists[key]; len(v) > 0 {
		return v
	}
	if d.fallback != nil {
		return d.fallback.List(key)
	}
	return nil
}

var (
	mu     sync.Mutex
	cache  = map[string]*Data{}
	enBase *Data
)

// Load returns the Data for tag, parsing and caching it on first use. Unknown
// tags resolve to English rather than erroring, matching the fallback policy.
func Load(tag string) (*Data, error) {
	mu.Lock()
	defer mu.Unlock()

	if tag == "" {
		tag = Fallback
	}
	if d, ok := cache[tag]; ok {
		return d, nil
	}

	// English base is the root of every fallback chain; load it first.
	if enBase == nil {
		base, err := parse(Fallback)
		if err != nil {
			return nil, err
		}
		base.tag = Fallback
		enBase = base
		cache[Fallback] = base
	}
	if tag == Fallback {
		return enBase, nil
	}

	d, err := parse(tag)
	if err != nil {
		// Unknown locale: serve English instead of failing.
		cache[tag] = enBase
		return enBase, nil
	}
	d.tag = tag
	d.fallback = enBase
	cache[tag] = d
	return d, nil
}

func parse(tag string) (*Data, error) {
	raw, err := assets.ReadFile("data/" + tag + ".json")
	if err != nil {
		return nil, fmt.Errorf("locales: load %q: %w", tag, err)
	}
	var lists map[string][]string
	if err := json.Unmarshal(raw, &lists); err != nil {
		return nil, fmt.Errorf("locales: parse %q: %w", tag, err)
	}
	return &Data{lists: lists}, nil
}
