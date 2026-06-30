// Package address provides location generators: city, country, street, and ZIP
// code. City and country are locale-aware.
package address

import (
	"fmt"

	"github.com/martin3zra/faker/registry"
)

// Provider generates address-related values.
type Provider struct{}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string {
	return []string{"city", "country", "street", "zip"}
}

// Generate produces a value for key.
func (Provider) Generate(key string, ctx registry.Context) (any, error) {
	switch key {
	case "city":
		return ctx.Pick("city"), nil
	case "country":
		return ctx.Pick("country"), nil
	case "street":
		return fmt.Sprintf("%d %s %s",
			1+ctx.Intn(9999), ctx.Pick("last_name"), ctx.Pick("street_suffix")), nil
	case "zip":
		return fmt.Sprintf("%05d", ctx.Intn(100000)), nil
	default:
		return nil, fmt.Errorf("address: %w: %q", registry.ErrKey, key)
	}
}
