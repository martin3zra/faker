// Package content provides themed word generators drawn from locale lists:
// animals, food, vehicles, sports, books, and movies.
package content

import (
	"fmt"

	"github.com/martin3zra/faker/registry"
)

// Provider generates themed content words.
type Provider struct{}

// keyList maps each generation key to its backing locale list.
var keyList = map[string]string{
	"animal":  "animal",
	"food":    "food",
	"vehicle": "vehicle",
	"sport":   "sport",
	"book":    "book_title",
	"movie":   "movie_title",
}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string {
	keys := make([]string, 0, len(keyList))
	for k := range keyList {
		keys = append(keys, k)
	}
	return keys
}

// Generate produces a value for key.
func (Provider) Generate(key string, ctx registry.Context) (any, error) {
	list, ok := keyList[key]
	if !ok {
		return nil, fmt.Errorf("content: %w: %q", registry.ErrKey, key)
	}
	return ctx.Pick(list), nil
}
