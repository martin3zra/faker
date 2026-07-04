// Package internet provides internet-related generators: email, username, URL,
// domain, and IPv4. Values are assembled from locale word lists plus the
// Context random source.
package internet

import (
	"fmt"
	"strings"

	"github.com/martin3zra/faker/random"
	"github.com/martin3zra/faker/registry"
)

// Provider generates internet-related values.
type Provider struct{}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string {
	return []string{"email", "username", "url", "domain", "ipv4", "ipv6", "mac", "password", "user_agent"}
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
	case "ipv6":
		g := make([]string, 8)
		for i := range g {
			g[i] = fmt.Sprintf("%04x", ctx.Intn(0x10000))
		}
		return strings.Join(g, ":"), nil
	case "mac":
		b := random.Bytes(ctx.Rand, 6)
		return fmt.Sprintf("%02x:%02x:%02x:%02x:%02x:%02x", b[0], b[1], b[2], b[3], b[4], b[5]), nil
	case "password":
		return password(ctx, 12), nil
	case "user_agent":
		return userAgent(ctx), nil
	default:
		return nil, fmt.Errorf("internet: %w: %q", registry.ErrKey, key)
	}
}

const passwordAlphabet = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789!@#$%"

func password(ctx registry.Context, n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = passwordAlphabet[ctx.Intn(len(passwordAlphabet))]
	}
	return string(b)
}

func userAgent(ctx registry.Context) string {
	browsers := []string{"Chrome", "Firefox", "Safari", "Edge"}
	return fmt.Sprintf("Mozilla/5.0 (%s/%d.%d)",
		random.Pick(ctx.Rand, browsers), ctx.Intn(120)+1, ctx.Intn(10))
}

func (Provider) username(ctx registry.Context) string {
	first := strings.ToLower(ctx.Pick("first_name"))
	last := strings.ToLower(ctx.Pick("last_name"))
	return fmt.Sprintf("%s.%s%d", first, last, ctx.Intn(100))
}
