// Package commerce provides product and color generators: product names,
// departments, barcodes, and colors.
package commerce

import (
	"fmt"

	"github.com/martin3zra/faker/random"
	"github.com/martin3zra/faker/registry"
)

// Provider generates commerce-related values.
type Provider struct{}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string {
	return []string{"product", "department", "barcode", "color", "hex_color"}
}

// Generate produces a value for key.
func (Provider) Generate(key string, ctx registry.Context) (any, error) {
	switch key {
	case "product":
		return ctx.Pick("color_name") + " " + ctx.Pick("product"), nil
	case "department":
		return ctx.Pick("department"), nil
	case "barcode":
		return random.Digits(ctx.Rand, 13), nil // EAN-13 length
	case "color":
		return ctx.Pick("color_name"), nil
	case "hex_color":
		return fmt.Sprintf("#%02X%02X%02X",
			random.Intn(ctx.Rand, 256), random.Intn(ctx.Rand, 256), random.Intn(ctx.Rand, 256)), nil
	default:
		return nil, fmt.Errorf("commerce: %w: %q", registry.ErrKey, key)
	}
}
