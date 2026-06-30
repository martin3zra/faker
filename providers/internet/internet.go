// Package internet provides internet-related generators: email, username, URL,
// domain, and IPv4. Values are assembled from locale word lists plus the
// Context random source.
package internet

import (
	"fmt"
	"strings"

	"github.com/martin3zra/faker/registry"
)

// Provider generates internet-related values.
type Provider struct{}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string {
	return []string{"email", "username", "url", "domain", "ipv4"}
}

// Generate produces a value for key.
func (p Provider) Generate(key string, ctx registry.Context) (any, error) {
	switch key {
	case "username":
		return p.username(ctx), nil
	case "email":
		return p.username(ctx) + "@" + ctx.Pick("email_domain"), nil
	case "domain":
		return strings.ToLower(ctx.Pick("last_name")) + "." + ctx.Pick("domain_tld"), nil
	case "url":
		return "https://" + strings.ToLower(ctx.Pick("last_name")) + "." + ctx.Pick("domain_tld"), nil
	case "ipv4":
		return fmt.Sprintf("%d.%d.%d.%d",
			ctx.Intn(256), ctx.Intn(256), ctx.Intn(256), ctx.Intn(256)), nil
	default:
		return nil, fmt.Errorf("internet: %w: %q", registry.ErrKey, key)
	}
}

func (Provider) username(ctx registry.Context) string {
	first := strings.ToLower(ctx.Pick("first_name"))
	last := strings.ToLower(ctx.Pick("last_name"))
	return fmt.Sprintf("%s.%s%d", first, last, ctx.Intn(100))
}
