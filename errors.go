package faker

import (
	"errors"
	"fmt"
)

// Sentinel errors. Wrap these; compare with errors.Is.
var (
	// ErrUnknownProvider is returned when a spec references a provider key that
	// is not present in the registry.
	ErrUnknownProvider = errors.New("faker: unknown provider")
	// ErrUnknownDirective is returned when a tag uses a directive that has not
	// been registered.
	ErrUnknownDirective = errors.New("faker: unknown directive")
	// ErrUniqueExhausted is returned when a unique field could not produce a
	// fresh value within the retry budget.
	ErrUniqueExhausted = errors.New("faker: unique retries exhausted")
	// ErrInvalidSpec is returned when a Schema or YAML spec is malformed.
	ErrInvalidSpec = errors.New("faker: invalid spec")
	// ErrUnsupportedType is returned when a target type cannot be generated.
	ErrUnsupportedType = errors.New("faker: unsupported type")
)

// FieldError attaches a field name to an underlying error so callers can tell
// which field of a struct or schema failed. It unwraps to the cause.
type FieldError struct {
	Field string
	Err   error
}

func (e *FieldError) Error() string {
	return fmt.Sprintf("faker: field %q: %v", e.Field, e.Err)
}

// Unwrap returns the underlying cause for errors.Is / errors.As.
func (e *FieldError) Unwrap() error { return e.Err }
