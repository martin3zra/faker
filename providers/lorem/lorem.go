// Package lorem provides placeholder-text generators: word, sentence, and
// paragraph. Words are drawn from the active locale's lorem word list.
package lorem

import (
	"fmt"
	"strings"

	"github.com/martin3zra/faker/registry"
)

// Provider generates lorem-ipsum style text.
type Provider struct{}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string {
	return []string{"word", "sentence", "paragraph"}
}

// Generate produces a value for key.
func (p Provider) Generate(key string, ctx registry.Context) (any, error) {
	switch key {
	case "word":
		return ctx.Pick("lorem_word"), nil
	case "sentence":
		return p.sentence(ctx, 6+ctx.Intn(7)), nil
	case "paragraph":
		var b strings.Builder
		n := 3 + ctx.Intn(3)
		for i := range n {
			if i > 0 {
				b.WriteByte(' ')
			}
			b.WriteString(p.sentence(ctx, 6+ctx.Intn(7)))
		}
		return b.String(), nil
	default:
		return nil, fmt.Errorf("lorem: %w: %q", registry.ErrKey, key)
	}
}

func (Provider) sentence(ctx registry.Context, words int) string {
	parts := make([]string, words)
	for i := range parts {
		parts[i] = ctx.Pick("lorem_word")
	}
	s := strings.Join(parts, " ")
	return strings.ToUpper(s[:1]) + s[1:] + "."
}
