// Package identifier provides identifier generators: UUID (v4), ULID-like, and
// short IDs. Values are random, not locale-dependent.
package identifier

import (
	"fmt"

	"github.com/martin3zra/faker/random"
	"github.com/martin3zra/faker/registry"
)

// Provider generates identifiers.
type Provider struct{}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string { return []string{"uuid"} }

// Generate produces a value for key.
func (Provider) Generate(key string, ctx registry.Context) (any, error) {
	switch key {
	case "uuid":
		return uuidV4(ctx), nil
	default:
		return nil, fmt.Errorf("identifier: %w: %q", registry.ErrKey, key)
	}
}

func uuidV4(ctx registry.Context) string {
	b := random.Bytes(ctx.Rand, 16)
	b[6] = (b[6] & 0x0f) | 0x40 // version 4
	b[8] = (b[8] & 0x3f) | 0x80 // variant 10
	return fmt.Sprintf("%x-%x-%x-%x-%x", b[0:4], b[4:6], b[6:8], b[8:10], b[10:16])
}
