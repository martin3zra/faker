package builder_test

import (
	"testing"

	"github.com/martin3zra/faker"
	"github.com/martin3zra/faker/builder"
)

type Line struct {
	SKU     string `fake:"word"`
	OrderID string // FK target
}

type Ord struct {
	ID    string `fake:"uuid"`
	Lines []Line
}

func TestHasWithFK(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	o, err := builder.Has(
		builder.New[Ord](g), "Lines", builder.New[Line](g), 4,
		builder.FK("ID", "OrderID"),
	).One()
	if err != nil {
		t.Fatal(err)
	}
	if len(o.Lines) != 4 {
		t.Fatalf("want 4 lines, got %d", len(o.Lines))
	}
	for _, l := range o.Lines {
		if l.OrderID != o.ID {
			t.Fatalf("FK not propagated: %q != %q", l.OrderID, o.ID)
		}
	}
}

func TestHasFKUnknownParentKey(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	_, err := builder.Has(
		builder.New[Ord](g), "Lines", builder.New[Line](g), 1,
		builder.FK("Missing", "OrderID"),
	).One()
	if err == nil {
		t.Fatal("expected FK error for missing parent key")
	}
}

func TestHasFKPerParentInMany(t *testing.T) {
	g := faker.New(faker.WithSeed(2))
	orders, err := builder.Has(
		builder.New[Ord](g), "Lines", builder.New[Line](g), 2,
		builder.FK("ID", "OrderID"),
	).Count(5).Many()
	if err != nil {
		t.Fatal(err)
	}
	for _, o := range orders {
		for _, l := range o.Lines {
			if l.OrderID != o.ID {
				t.Fatalf("each child must point to its own parent: %q != %q", l.OrderID, o.ID)
			}
		}
	}
}
