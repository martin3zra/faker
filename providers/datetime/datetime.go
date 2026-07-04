// Package datetime provides temporal generators: date, datetime (time.Time),
// time (clock string), and unix (int64 seconds). Values fall within roughly the
// last ten years up to now.
package datetime

import (
	"fmt"
	"time"

	"github.com/martin3zra/faker/random"
	"github.com/martin3zra/faker/registry"
)

// Provider generates dates and times.
type Provider struct{}

// Keys reports the generation keys this provider serves.
func (Provider) Keys() []string { return []string{"date", "datetime", "time", "unix"} }

// Generate produces a value for key.
func (Provider) Generate(key string, ctx registry.Context) (any, error) {
	t := randomTime(ctx)
	switch key {
	case "date":
		return t.Truncate(24 * time.Hour), nil
	case "datetime":
		return t, nil
	case "time":
		return t.Format("15:04:05"), nil
	case "unix":
		return t.Unix(), nil
	default:
		return nil, fmt.Errorf("datetime: %w: %q", registry.ErrKey, key)
	}
}

func randomTime(ctx registry.Context) time.Time {
	const span = int64(10 * 365 * 24 * 60 * 60) // ~10 years in seconds
	delta := int64(random.Intn(ctx.Rand, int(span)))
	return time.Now().Add(-time.Duration(delta) * time.Second).UTC()
}
