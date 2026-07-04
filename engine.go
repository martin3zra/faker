package faker

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"

	"github.com/martin3zra/faker/internal"
	"github.com/martin3zra/faker/random"
	"github.com/martin3zra/faker/tags"
	"github.com/martin3zra/faker/unique"
)

// maxDepth bounds recursion so self-referential types (e.g. linked lists or
// trees) terminate instead of recursing forever. Fields deeper than this are
// left at their zero value.
const maxDepth = 12

// Struct generates a new value of struct type T with all eligible fields filled.
//
// Go does not permit type parameters on methods, so this is a package-level
// function that takes the Generator: faker.Struct[Customer](g).
func Struct[T any](g *Generator) (T, error) {
	var out T
	rv := reflect.ValueOf(&out).Elem()
	if err := g.fill(rv, tags.Tag{Nullable: -1}, 0); err != nil {
		return out, err
	}
	return out, nil
}

// Slice generates n values of type T.
func Slice[T any](g *Generator, n int) ([]T, error) {
	if n < 0 {
		return nil, fmt.Errorf("faker: Slice count %d must be >= 0", n)
	}
	out := make([]T, n)
	for i := range out {
		v, err := Struct[T](g)
		if err != nil {
			return nil, err
		}
		out[i] = v
	}
	return out, nil
}

// Map generates a map of n entries with generated keys and values. Generated
// keys may collide; the resulting map can therefore contain fewer than n
// entries.
func Map[K comparable, V any](g *Generator, n int) (map[K]V, error) {
	if n < 0 {
		return nil, fmt.Errorf("faker: Map count %d must be >= 0", n)
	}
	out := make(map[K]V, n)
	for range n {
		k, err := Struct[K](g)
		if err != nil {
			return nil, err
		}
		v, err := Struct[V](g)
		if err != nil {
			return nil, err
		}
		out[k] = v
	}
	return out, nil
}

// Fill populates the value pointed to by ptr in place, recursively. Pointers,
// slices, arrays, maps, embedded and nested structs are all handled. ptr must
// be a non-nil pointer.
func (g *Generator) Fill(ptr any) error {
	rv := reflect.ValueOf(ptr)
	if rv.Kind() != reflect.Ptr || rv.IsNil() {
		return fmt.Errorf("faker: Fill requires a non-nil pointer, got %T", ptr)
	}
	return g.fill(rv.Elem(), tags.Tag{Nullable: -1}, 0)
}

// fill is the recursive core. It populates v according to tag and v's type.
func (g *Generator) fill(v reflect.Value, tag tags.Tag, depth int) error {
	if depth > maxDepth || !v.CanSet() {
		return nil
	}

	// nullable: chance to leave a nilable field empty.
	if tag.Nullable >= 0 && isNilable(v.Kind()) {
		if random.IntRange(g.src, 1, 100) <= tag.Nullable {
			v.SetZero()
			return nil
		}
	}

	// Dereference pointers before applying directives so that provider, oneof,
	// and default all target the pointed-to element rather than the pointer.
	if v.Kind() == reflect.Ptr {
		if v.IsNil() {
			v.Set(reflect.New(v.Type().Elem()))
		}
		return g.fill(v.Elem(), clearNullable(tag), depth+1)
	}

	// oneof short-circuits type inference.
	if len(tag.OneOf) > 0 {
		return setFromString(v, random.Pick(g.src, tag.OneOf))
	}
	// explicit default literal.
	if tag.DefaultSet && tag.Provider == "" {
		return setFromString(v, tag.Default)
	}
	// explicit provider.
	if tag.Provider != "" {
		val, err := g.Value(tag.Provider)
		if err != nil {
			return err
		}
		if tag.Len > 0 {
			if s, ok := val.(string); ok {
				val = applyLen(s, tag.Len)
			}
		}
		return setAny(v, val)
	}

	return g.fillByType(v, tag, depth)
}

// fillField fills a named struct field, applying the unique directive by
// retrying generation through the tracker until the value is fresh.
func (g *Generator) fillField(v reflect.Value, tag tags.Tag, depth int, scope string) error {
	if !tag.Unique || g.uniq == nil {
		return g.fill(v, tag, depth)
	}
	base := tag
	base.Unique = false
	val, err := g.uniq.Retry(scope, func() (any, error) {
		tmp := reflect.New(v.Type()).Elem()
		if err := g.fill(tmp, base, depth); err != nil {
			return nil, err
		}
		return tmp.Interface(), nil
	})
	if err != nil {
		if errors.Is(err, unique.ErrExhausted) {
			return ErrUniqueExhausted
		}
		return err
	}
	v.Set(reflect.ValueOf(val))
	return nil
}

// applyLen coerces s to exactly n runes: truncating if longer, padding with
// filler letters if shorter. n <= 0 leaves s unchanged.
func applyLen(s string, n int) string {
	if n <= 0 {
		return s
	}
	r := []rune(s)
	if len(r) >= n {
		return string(r[:n])
	}
	var b strings.Builder
	b.WriteString(s)
	for utf8Count(b.String()) < n {
		b.WriteByte(byte('a' + (b.Len() % 26)))
	}
	return string([]rune(b.String())[:n])
}

func utf8Count(s string) int { return len([]rune(s)) }

func (g *Generator) fillByType(v reflect.Value, tag tags.Tag, depth int) error {
	switch v.Kind() {
	case reflect.Struct:
		if v.Type() == reflect.TypeFor[time.Time]() {
			v.Set(reflect.ValueOf(g.randomTime()))
			return nil
		}
		meta, err := internal.Describe(v.Type())
		if err != nil {
			return err
		}
		for _, f := range meta.Fields {
			if err := g.fillField(v.Field(f.Index), f.Tag, depth+1, f.Name); err != nil {
				return &FieldError{Field: f.Name, Err: err}
			}
		}
		return nil

	case reflect.String:
		v.SetString(applyLen(g.str("word"), tag.Len))
		return nil

	case reflect.Bool:
		v.SetBool(g.Bool())
		return nil

	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(int64(g.intFromTag(tag)))
		return nil

	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n := g.intFromTag(tag)
		if n < 0 {
			n = -n
		}
		v.SetUint(uint64(n))
		return nil

	case reflect.Float32, reflect.Float64:
		v.SetFloat(g.floatFromTag(tag))
		return nil

	case reflect.Slice:
		n := g.collectionLen(tag)
		s := reflect.MakeSlice(v.Type(), n, n)
		for i := range n {
			if err := g.fill(s.Index(i), tags.Tag{Nullable: -1}, depth+1); err != nil {
				return err
			}
		}
		v.Set(s)
		return nil

	case reflect.Array:
		for i := range v.Len() {
			if err := g.fill(v.Index(i), tags.Tag{Nullable: -1}, depth+1); err != nil {
				return err
			}
		}
		return nil

	case reflect.Map:
		n := g.collectionLen(tag)
		m := reflect.MakeMapWithSize(v.Type(), n)
		kt, vt := v.Type().Key(), v.Type().Elem()
		for range n {
			kv := reflect.New(kt).Elem()
			vv := reflect.New(vt).Elem()
			if err := g.fill(kv, tags.Tag{Nullable: -1}, depth+1); err != nil {
				return err
			}
			if err := g.fill(vv, tags.Tag{Nullable: -1}, depth+1); err != nil {
				return err
			}
			m.SetMapIndex(kv, vv)
		}
		v.Set(m)
		return nil

	default:
		// Chan, Func, Interface, Complex, UnsafePointer: left zero.
		return nil
	}
}

func (g *Generator) intFromTag(tag tags.Tag) int {
	if tag.Between != nil {
		return random.IntRange(g.src, int(tag.Between.Min), int(tag.Between.Max))
	}
	return random.IntRange(g.src, 0, 1<<20)
}

func (g *Generator) floatFromTag(tag tags.Tag) float64 {
	if tag.Between != nil {
		return tag.Between.Min + random.Float64(g.src)*(tag.Between.Max-tag.Between.Min)
	}
	return random.Float64(g.src)
}

func (g *Generator) collectionLen(tag tags.Tag) int {
	if tag.Len > 0 {
		return tag.Len
	}
	return random.IntRange(g.src, 1, 3)
}

func (g *Generator) randomTime() time.Time {
	// Within roughly the last ~30 years.
	const span = int64(30 * 365 * 24 * time.Hour)
	delta := random.IntRange(g.src, 0, int(span/int64(time.Second)))
	return time.Now().Add(-time.Duration(delta) * time.Second).UTC()
}

func isNilable(k reflect.Kind) bool {
	switch k {
	case reflect.Ptr, reflect.Slice, reflect.Map, reflect.Interface:
		return true
	default:
		return false
	}
}

// clearNullable drops nullable so a pointer that was kept (not nilled) does not
// re-roll nullability on its element.
func clearNullable(t tags.Tag) tags.Tag {
	t.Nullable = -1
	return t
}

// setAny assigns a provider result to v, converting when needed.
func setAny(v reflect.Value, val any) error {
	rv := reflect.ValueOf(val)
	if rv.Type().AssignableTo(v.Type()) {
		v.Set(rv)
		return nil
	}
	if rv.Type().ConvertibleTo(v.Type()) {
		v.Set(rv.Convert(v.Type()))
		return nil
	}
	if s, ok := val.(string); ok {
		return setFromString(v, s)
	}
	return fmt.Errorf("faker: cannot assign %T to %s", val, v.Type())
}

// setFromString parses s into v's type (used by oneof and default).
func setFromString(v reflect.Value, s string) error {
	switch v.Kind() {
	case reflect.String:
		v.SetString(s)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		n, err := strconv.ParseInt(s, 10, 64)
		if err != nil {
			return fmt.Errorf("faker: %q is not an int: %w", s, err)
		}
		v.SetInt(n)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		n, err := strconv.ParseUint(s, 10, 64)
		if err != nil {
			return fmt.Errorf("faker: %q is not a uint: %w", s, err)
		}
		v.SetUint(n)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(s, 64)
		if err != nil {
			return fmt.Errorf("faker: %q is not a float: %w", s, err)
		}
		v.SetFloat(f)
	case reflect.Bool:
		b, err := strconv.ParseBool(s)
		if err != nil {
			return fmt.Errorf("faker: %q is not a bool: %w", s, err)
		}
		v.SetBool(b)
	default:
		return fmt.Errorf("faker: cannot set %s from string %q", v.Kind(), s)
	}
	return nil
}
