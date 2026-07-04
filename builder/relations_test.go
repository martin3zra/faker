package builder_test

import (
	"strings"
	"testing"

	"github.com/martin3zra/faker"
	"github.com/martin3zra/faker/builder"
)

// --- schema -> struct bridge ---

func TestFromSchemaOverlaysFieldDirectives(t *testing.T) {
	const spec = `
model: invoice
props:
  - amount: int between:100,500
  - status: oneof:draft
state:
  - paid
`
	schema, err := faker.LoadCamel(strings.NewReader(spec))
	if err != nil {
		t.Fatal(err)
	}
	type Invoice struct {
		Number string `fake:"len=8"` // struct tag, not in schema -> preserved
		Amount int    // no tag; schema drives it
		Status string
	}
	g := faker.New(faker.WithSeed(1))
	for range 50 {
		// no state -> status from schema oneof=draft
		inv := builder.FromSchema[Invoice](g, schema).Build()
		if inv.Amount < 100 || inv.Amount > 500 {
			t.Fatalf("schema between not applied: %d", inv.Amount)
		}
		if inv.Status != "draft" {
			t.Fatalf("schema oneof not applied: %q", inv.Status)
		}
		if len([]rune(inv.Number)) != 8 {
			t.Fatalf("struct tag len lost: %q", inv.Number)
		}
	}
}

func TestStateOverridesSchemaField(t *testing.T) {
	const spec = `
model: invoice
props:
  - status: oneof:draft
state:
  - paid
`
	schema, _ := faker.LoadCamel(strings.NewReader(spec))
	type Invoice struct{ Status string }
	g := faker.New(faker.WithSeed(1))
	// state applied after schema overlay -> "paid" wins over "draft"
	inv := builder.FromSchema[Invoice](g, schema).State("paid").Build()
	if inv.Status != "paid" {
		t.Fatalf("state should override schema field: %q", inv.Status)
	}
}

func TestFillSchemaRejectsNonStructPointer(t *testing.T) {
	g := faker.New()
	x := 3
	if err := g.FillSchema(&x, faker.Schema{}); err == nil {
		t.Fatal("expected error for non-struct pointer")
	}
	if err := g.FillSchema(faker.Schema{}, faker.Schema{}); err == nil {
		t.Fatal("expected error for non-pointer")
	}
}

// --- relations: Has (has-many) ---

type Item struct {
	SKU   string `fake:"word"`
	Price int    `fake:"between=1,100"`
}

type Order struct {
	ID    string `fake:"word"`
	Total int
	Items []Item
}

func TestHasAttachesChildren(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	items := builder.New[Item](g)
	order := builder.Has(builder.New[Order](g), "Items", items, 5)
	o, err := order.One()
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Items) != 5 {
		t.Fatalf("want 5 items, got %d", len(o.Items))
	}
	for _, it := range o.Items {
		if it.SKU == "" || it.Price < 1 || it.Price > 100 {
			t.Fatalf("child not properly generated: %+v", it)
		}
	}
}

func TestHasPerParentInMany(t *testing.T) {
	g := faker.New(faker.WithSeed(2))
	orders, err := builder.Has(builder.New[Order](g), "Items", builder.New[Item](g), 3).
		Count(4).Many()
	if err != nil {
		t.Fatal(err)
	}
	if len(orders) != 4 {
		t.Fatalf("want 4 orders, got %d", len(orders))
	}
	for _, o := range orders {
		if len(o.Items) != 3 {
			t.Fatalf("each order needs 3 items, got %d", len(o.Items))
		}
	}
}

func TestHasUnknownFieldErrors(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	_, err := builder.Has(builder.New[Order](g), "Nope", builder.New[Item](g), 1).One()
	if err == nil || !strings.Contains(err.Error(), "Nope") {
		t.Fatalf("expected unknown field error, got %v", err)
	}
}

// --- relations: For (belongs-to / recycle) ---

type Company struct {
	ID   string `fake:"word"`
	Name string `fake:"name"`
}

type Seller struct {
	ID      string `fake:"word"`
	Company Company
}

func TestForReusesParent(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	company := builder.New[Company](g).Build()
	sellers, err := builder.For(builder.New[Seller](g), "Company", company).
		Count(3).Many()
	if err != nil {
		t.Fatal(err)
	}
	for _, s := range sellers {
		if s.Company.ID != company.ID {
			t.Fatalf("recycle failed: %q != %q", s.Company.ID, company.ID)
		}
	}
}

func TestCompanyFactoryStyleComposition(t *testing.T) {
	// Mirrors the Laravel CompanyFactory shape: a company with recycled
	// association reused across several has-many children.
	g := faker.New(faker.WithSeed(7))
	company := builder.New[Company](g).Build()

	orders, err := builder.Has(
		builder.For(builder.New[Order](g), "ID", company.ID), // recycle company id onto order id slot
		"Items", builder.New[Item](g), 3,
	).Count(2).Many()
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range orders {
		if o.ID != company.ID {
			t.Fatalf("For override lost: %q", o.ID)
		}
		if len(o.Items) != 3 {
			t.Fatalf("Has count lost: %d", len(o.Items))
		}
	}
}
