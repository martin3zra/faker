// Package company provides organization generators: company names, job titles,
// and catch phrases.
package company

import (
	"fmt"

	"github.com/martin3zra/faker/registry"
)

// Provider generates company-related values.
type Provider struct{}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string { return []string{"company", "job_title", "catch_phrase"} }

// Generate produces a value for key.
func (Provider) Generate(key string, ctx registry.Context) (any, error) {
	switch key {
	case "company":
		return ctx.Pick("company_name") + " " + ctx.Pick("company_suffix"), nil
	case "job_title":
		return ctx.Pick("job_title"), nil
	case "catch_phrase":
		return ctx.Pick("job_title") + " " + ctx.Pick("product"), nil
	default:
		return nil, fmt.Errorf("company: %w: %q", registry.ErrKey, key)
	}
}
