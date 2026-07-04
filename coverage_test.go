package faker_test

import (
	"strings"
	"testing"

	"github.com/martin3zra/faker"
	"github.com/martin3zra/faker/random"
	"github.com/martin3zra/faker/registry"
)

func TestWithRand(t *testing.T) {
	a := faker.New(faker.WithRand(random.NewSource(9)))
	b := faker.New(faker.WithRand(random.NewSource(9)))
	if a.Int() != b.Int() {
		t.Fatal("WithRand not deterministic for equal sources")
	}
}

func TestFieldErrorMessage(t *testing.T) {
	// oneof with a non-numeric value on an int field -> setFromString error,
	// wrapped in a FieldError naming the field.
	type T struct {
		N int `fake:"oneof=abc"`
	}
	g := faker.New(faker.WithSeed(1))
	_, err := faker.Struct[T](g)
	if err == nil || !strings.Contains(err.Error(), "N") {
		t.Fatalf("expected FieldError naming N, got %v", err)
	}
}

func TestSetFromStringTypes(t *testing.T) {
	type T struct {
		B  bool    `fake:"oneof=true"`
		U  uint16  `fake:"oneof=7"`
		F  float64 `fake:"oneof=1.5"`
		I8 int8    `fake:"oneof=3"`
	}
	g := faker.New(faker.WithSeed(1))
	v, err := faker.Struct[T](g)
	if err != nil {
		t.Fatal(err)
	}
	if !v.B || v.U != 7 || v.F != 1.5 || v.I8 != 3 {
		t.Fatalf("setFromString conversions wrong: %+v", v)
	}
}

func TestSetFromStringErrors(t *testing.T) {
	type Bad struct {
		B bool    `fake:"oneof=notbool"`
		U uint8   `fake:"oneof=-1"`
		F float64 `fake:"oneof=nope"`
	}
	g := faker.New(faker.WithSeed(1))
	if _, err := faker.Struct[Bad](g); err == nil {
		t.Fatal("expected conversion error")
	}
}

// listProvider returns a non-string, non-convertible value to hit setAny's
// failure path when assigned to a string field.
type listProvider struct{}

func (listProvider) Keys() []string { return []string{"list"} }
func (listProvider) Generate(string, registry.Context) (any, error) {
	return []int{1, 2}, nil
}

func TestSetAnyIncompatible(t *testing.T) {
	r := registry.New()
	r.Register(listProvider{})
	g := faker.New(faker.WithRegistry(r))
	type T struct {
		S string `fake:"list"`
	}
	if _, err := faker.Struct[T](g); err == nil {
		t.Fatal("expected setAny incompatible error")
	}
}

func TestSliceLenTagAndTruncate(t *testing.T) {
	type T struct {
		Tags []string `fake:"len=4"`
		Ab   string   `fake:"word,len=2"`
	}
	g := faker.New(faker.WithSeed(1))
	v, err := faker.Struct[T](g)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Tags) != 4 {
		t.Fatalf("slice len=4 not honored: %d", len(v.Tags))
	}
	if len([]rune(v.Ab)) != 2 {
		t.Fatalf("word truncate to 2 failed: %q", v.Ab)
	}
}
