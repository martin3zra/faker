package faker_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/martin3zra/faker"
	"github.com/martin3zra/faker/registry"
	"github.com/martin3zra/faker/unique"
)

// --- unique directive, struct path ---

type UniqUser struct {
	ID    int    `fake:"between=1,1000000,unique"`
	Email string `fake:"email,unique"`
}

func TestStructUniqueDirective(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	users, err := faker.Slice[UniqUser](g, 200)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[int]bool{}
	emails := map[string]bool{}
	for _, u := range users {
		if ids[u.ID] {
			t.Fatalf("duplicate ID %d", u.ID)
		}
		if emails[u.Email] {
			t.Fatalf("duplicate email %q", u.Email)
		}
		ids[u.ID] = true
		emails[u.Email] = true
	}
}

func TestUniqueExhaustionReturnsError(t *testing.T) {
	// Small oneof set + unique -> exhaust quickly.
	type T struct {
		V string `fake:"oneof=a,b,unique"`
	}
	g := faker.New(faker.WithSeed(1))
	_, err := faker.Slice[T](g, 10)
	if !errors.Is(err, faker.ErrUniqueExhausted) {
		t.Fatalf("want ErrUniqueExhausted, got %v", err)
	}
}

func TestSharedUniqueAcrossGenerators(t *testing.T) {
	tr := unique.New(0)
	g1 := faker.New(faker.WithSeed(1), faker.WithUnique(tr))
	g2 := faker.New(faker.WithSeed(2), faker.WithUnique(tr))
	type T struct {
		N int `fake:"between=1,50,unique"`
	}
	seen := map[int]bool{}
	for _, g := range []*faker.Generator{g1, g2} {
		for range 25 {
			v, err := faker.Struct[T](g)
			if err != nil {
				t.Fatal(err)
			}
			if seen[v.N] {
				t.Fatalf("shared tracker allowed duplicate %d", v.N)
			}
			seen[v.N] = true
		}
	}
}

// --- len constraint ---

func TestLenConstraint(t *testing.T) {
	type T struct {
		Code string `fake:"len=8"`
		Name string `fake:"name,len=5"`
	}
	g := faker.New(faker.WithSeed(1))
	v, err := faker.Struct[T](g)
	if err != nil {
		t.Fatal(err)
	}
	if len([]rune(v.Code)) != 8 {
		t.Fatalf("Code len = %d, want 8: %q", len(v.Code), v.Code)
	}
	if len([]rune(v.Name)) != 5 {
		t.Fatalf("Name len = %d, want 5: %q", len(v.Name), v.Name)
	}
}

// --- compact camel loader ---

const camelYAML = `
model: customer
count: 4
props:
  - id: int between:1,1000 unique
  - name: string unique
  - email: email unique
  - age: int between:18,25
  - status: oneof:active,pending
  - middle: name nullable:100
`

func TestLoadCamel(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	s, err := faker.LoadCamel(strings.NewReader(camelYAML))
	if err != nil {
		t.Fatal(err)
	}
	if s.Entity != "customer" || s.Count != 4 || len(s.Fields) != 6 {
		t.Fatalf("bad schema: %+v", s)
	}
	rows, err := g.Generate(s)
	if err != nil {
		t.Fatal(err)
	}
	ids := map[int]bool{}
	for _, r := range rows {
		id := r["id"].(int)
		if id < 1 || id > 1000 || ids[id] {
			t.Fatalf("bad/duplicate id: %v", id)
		}
		ids[id] = true
		if a := r["age"].(int); a < 18 || a > 25 {
			t.Fatalf("age out of range: %d", a)
		}
		if st := r["status"]; st != "active" && st != "pending" {
			t.Fatalf("status not oneof: %v", st)
		}
		if r["middle"] != nil {
			t.Fatalf("nullable:100 should be nil: %v", r["middle"])
		}
	}
}

func TestLoadCamelErrors(t *testing.T) {
	cases := []string{
		"props:\n  - a: string",                  // missing entity
		"model: x",                               // no props
		"model: x\nprops: not-a-list",            // props not list
		"model: x\ncount: abc\nprops:\n  - a: s", // bad count
		"model: x\nprops:\n  - {a: s, b: t}",     // prop not single mapping
	}
	for _, in := range cases {
		if _, err := faker.LoadCamel(strings.NewReader(in)); err == nil {
			t.Errorf("expected error for %q", in)
		}
	}
}

// --- custom type via custom provider on a named field ---

func TestCustomProviderField(t *testing.T) {
	faker.RegisterProvider(greetProvider{})
	g := faker.New(faker.WithSeed(1))
	type T struct {
		Hi string `fake:"greeting"`
	}
	v, err := faker.Struct[T](g)
	if err != nil || v.Hi != "hello" {
		t.Fatalf("custom provider field: %q err=%v", v.Hi, err)
	}
}

type greetProvider struct{}

func (greetProvider) Keys() []string { return []string{"greeting"} }
func (greetProvider) Generate(string, registry.Context) (any, error) {
	return "hello", nil
}
