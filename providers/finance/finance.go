// Package finance provides financial generators: currency codes, prices,
// Luhn-valid credit-card numbers, and IBAN-like account strings.
package finance

import (
	"fmt"

	"github.com/martin3zra/faker/random"
	"github.com/martin3zra/faker/registry"
)

// Provider generates financial values.
type Provider struct{}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string {
	return []string{"currency", "currency_code", "price", "credit_card", "iban"}
}

// Generate produces a value for key.
func (Provider) Generate(key string, ctx registry.Context) (any, error) {
	switch key {
	case "currency", "currency_code":
		return ctx.Pick("currency_code"), nil
	case "price":
		// 0.00 .. 9999.99, two decimals.
		cents := random.IntRange(ctx.Rand, 0, 999999)
		return float64(cents) / 100.0, nil
	case "credit_card":
		return creditCard(ctx), nil
	case "iban":
		return iban(ctx), nil
	default:
		return nil, fmt.Errorf("finance: %w: %q", registry.ErrKey, key)
	}
}

// creditCard returns a 16-digit Luhn-valid number.
func creditCard(ctx registry.Context) string {
	digits := make([]int, 16)
	for i := range 15 {
		digits[i] = random.Intn(ctx.Rand, 10)
	}
	digits[15] = luhnCheckDigit(digits[:15])
	b := make([]byte, 16)
	for i, d := range digits {
		b[i] = byte('0' + d)
	}
	return string(b)
}

// luhnCheckDigit computes the digit that makes the sequence Luhn-valid.
func luhnCheckDigit(digits []int) int {
	sum := 0
	// The check digit will be appended, so existing digits are at odd positions
	// from the right when doubling.
	double := true
	for i := len(digits) - 1; i >= 0; i-- {
		d := digits[i]
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return (10 - (sum % 10)) % 10
}

func iban(ctx registry.Context) string {
	cc := []byte{
		byte('A' + random.Intn(ctx.Rand, 26)),
		byte('A' + random.Intn(ctx.Rand, 26)),
	}
	return fmt.Sprintf("%s%s%s", cc, random.Digits(ctx.Rand, 2), random.Digits(ctx.Rand, 18))
}
