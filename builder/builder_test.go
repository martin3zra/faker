package builder_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/martin3zra/faker"
	"github.com/martin3zra/faker/builder"
)

type Customer struct {
	Name        string `fake:"name"`
	Email       string `fake:"email"`
	Status      string `fake:"oneof=new"`
	CreditLimit int
}

// traits defined as Go values (the type-safe form).
var Active = builder.Trait[Customer](func(c *Customer) { c.Status = "active" })

func CreditLimit(n int) builder.Trait[Customer] {
	return func(c *Customer) { c.CreditLimit = n }
}

func TestBuildWithTraits(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	c := builder.New[Customer](g).With(Active, CreditLimit(1000)).Build()
	if c.Status != "active" {
		t.Fatalf("Active not applied: %q", c.Status)
	}
	if c.CreditLimit != 1000 {
		t.Fatalf("CreditLimit not applied: %d", c.CreditLimit)
	}
	if c.Name == "" || !strings.Contains(c.Email, "@") {
		t.Fatalf("base generation missing: %+v", c)
	}
}

func TestTraitOrderLastWins(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	c := builder.New[Customer](g).
		With(CreditLimit(10), CreditLimit(20)).
		Build()
	if c.CreditLimit != 20 {
		t.Fatalf("last trait should win: %d", c.CreditLimit)
	}
}

func TestMany(t *testing.T) {
	g := faker.New(faker.WithSeed(2))
	cs, err := builder.New[Customer](g).With(Active).Count(25).Many()
	if err != nil {
		t.Fatal(err)
	}
	if len(cs) != 25 {
		t.Fatalf("count = %d, want 25", len(cs))
	}
	distinct := map[string]bool{}
	for _, c := range cs {
		if c.Status != "active" {
			t.Fatal("trait not applied to every element")
		}
		distinct[c.Email] = true
	}
	if len(distinct) < 20 {
		t.Fatalf("expected varied emails, got %d distinct", len(distinct))
	}
}

func TestNamedState(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	c := builder.New[Customer](g).
		DefineState("vip", func(c *Customer) { c.CreditLimit = 999999 }).
		State("vip").
		Build()
	if c.CreditLimit != 999999 {
		t.Fatalf("named state not applied: %d", c.CreditLimit)
	}
}

func TestUnknownStateErrors(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	_, err := builder.New[Customer](g).State("ghost").One()
	if err == nil || !strings.Contains(err.Error(), "ghost") {
		t.Fatalf("expected unknown state error, got %v", err)
	}
}

func TestFromSchemaStates(t *testing.T) {
	const spec = `
model: invoice
count: 3
props:
  - amount: int between:100,500
state:
  - void
  - paid
  - overdue
`
	schema, err := faker.LoadCamel(strings.NewReader(spec))
	if err != nil {
		t.Fatal(err)
	}
	if len(schema.States) != 3 {
		t.Fatalf("states not parsed: %v", schema.States)
	}

	type Invoice struct {
		Amount int
		Status string
	}
	g := faker.New(faker.WithSeed(1))
	inv := builder.FromSchema[Invoice](g, schema).State("paid").Build()
	if inv.Status != "paid" {
		t.Fatalf("convention state not applied: %q", inv.Status)
	}
}

func TestBuildPanicsOnError(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("Build should panic on error")
		}
	}()
	g := faker.New(faker.WithSeed(1))
	builder.New[Customer](g).State("nope").Build()
}

func TestErrorSurfacesOnce(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	f := builder.New[Customer](g).State("a").State("b")
	_, err := f.One()
	// first unknown state recorded; ensure it is an error, deterministically.
	if err == nil || errors.Unwrap(err) != nil && !strings.Contains(err.Error(), "a") {
		t.Fatalf("expected first error retained: %v", err)
	}
}
