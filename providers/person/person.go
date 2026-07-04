// Package person provides personal-name generators (name, first name, last
// name). Data is locale-aware via the active Context.
package person

import (
	"fmt"

	"github.com/martin3zra/faker/random"
	"github.com/martin3zra/faker/registry"
)

// Provider generates personal names.
type Provider struct{}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string {
	return []string{"name", "first_name", "last_name", "phone"}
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
	case "phone":
		return fmt.Sprintf("+1-%s-%s-%s",
			random.Digits(ctx.Rand, 3), random.Digits(ctx.Rand, 3), random.Digits(ctx.Rand, 4)), nil
	default:
		return nil, fmt.Errorf("person: %w: %q", registry.ErrKey, key)
	}
}
