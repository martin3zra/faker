// Package person provides personal-name generators (name, first name, last
// name). Data is locale-aware via the active Context.
package person

import (
	"fmt"

	"github.com/martin3zra/faker/registry"
)

// Provider generates personal names.
type Provider struct{}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string {
	return []string{"name", "first_name", "last_name"}
}

// Generate produces a value for key.
func (Provider) Generate(key string, ctx registry.Context) (any, error) {
	switch key {
	case "first_name":
		return ctx.Pick("first_name"), nil
	case "last_name":
		return ctx.Pick("last_name"), nil
	case "name":
		return ctx.Pick("first_name") + " " + ctx.Pick("last_name"), nil
	default:
		return nil, fmt.Errorf("person: %w: %q", registry.ErrKey, key)
	}
}
