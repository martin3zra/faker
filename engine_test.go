package faker_test

import (
	"strings"
	"testing"
	"time"

	"github.com/martin3zra/faker"
)

type Address struct {
	City    string `fake:"city"`
	Country string `fake:"country"`
	Zip     string `fake:"zip"`
}

type Customer struct {
	ID       int    `fake:"-"`
	Name     string `fake:"name"`
	Email    string `fake:"email"`
	Age      int    `fake:"between=18,65"`
	Status   string `fake:"oneof=active,pending"`
	Active   bool
	Score    float64
	Address  Address
	Tags     []string
	Middle   *string `fake:"name,nullable=100"`
	Created  time.Time
	Metadata map[string]int
}

func TestStructFillsTaggedFields(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	c, err := faker.Struct[Customer](g)
	if err != nil {
		t.Fatal(err)
	}
	if c.ID != 0 {
		t.Errorf("skipped field ID should be zero, got %d", c.ID)
	}
	if c.Name == "" || !strings.Contains(c.Name, " ") {
		t.Errorf("Name not filled: %q", c.Name)
	}
	if strings.Count(c.Email, "@") != 1 {
		t.Errorf("Email malformed: %q", c.Email)
	}
	if c.Age < 18 || c.Age > 65 {
		t.Errorf("Age out of range: %d", c.Age)
	}
	if c.Status != "active" && c.Status != "pending" {
		t.Errorf("Status not oneof: %q", c.Status)
	}
	if c.Address.City == "" || c.Address.Country == "" {
		t.Errorf("nested struct not filled: %+v", c.Address)
	}
	if len(c.Tags) == 0 || c.Tags[0] == "" {
		t.Errorf("slice not filled: %v", c.Tags)
	}
	if c.Created.IsZero() {
		t.Error("time.Time not filled")
	}
	if len(c.Metadata) == 0 {
		t.Error("map not filled")
	}
	if c.Middle != nil {
		t.Errorf("nullable=100 should be nil, got %v", *c.Middle)
	}
}

func TestSlice(t *testing.T) {
	g := faker.New(faker.WithSeed(2))
	cs, err := faker.Slice[Customer](g, 50)
	if err != nil || len(cs) != 50 {
		t.Fatalf("len=%d err=%v", len(cs), err)
	}
	if cs[0].Name == cs[1].Name && cs[1].Name == cs[2].Name {
		t.Error("slice values look constant")
	}
}

func TestMap(t *testing.T) {
	g := faker.New(faker.WithSeed(3))
	m, err := faker.Map[int, Address](g, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(m) == 0 {
		t.Fatal("empty map")
	}
	for _, v := range m {
		if v.City == "" {
			t.Fatal("map value not filled")
		}
	}
}

func TestFillInPlace(t *testing.T) {
	g := faker.New(faker.WithSeed(4))
	var c Customer
	if err := g.Fill(&c); err != nil {
		t.Fatal(err)
	}
	if c.Name == "" {
		t.Fatal("Fill did not populate")
	}
}

func TestFillRejectsNonPointer(t *testing.T) {
	g := faker.New()
	if err := g.Fill(Customer{}); err == nil {
		t.Fatal("Fill should reject non-pointer")
	}
	var p *Customer
	if err := g.Fill(p); err == nil {
		t.Fatal("Fill should reject nil pointer")
	}
}

type Embedded struct {
	Address        // embedded
	Phone   string `fake:"word"`
}

func TestEmbeddedStruct(t *testing.T) {
	g := faker.New(faker.WithSeed(5))
	e, err := faker.Struct[Embedded](g)
	if err != nil {
		t.Fatal(err)
	}
	if e.City == "" || e.Phone == "" {
		t.Fatalf("embedded not filled: %+v", e)
	}
}

// Node is self-referential; recursion must terminate via the depth guard.
type Node struct {
	Val  int
	Next *Node
}

func TestRecursiveTypeTerminates(t *testing.T) {
	g := faker.New(faker.WithSeed(6))
	n, err := faker.Struct[Node](g)
	if err != nil {
		t.Fatal(err)
	}
	depth := 0
	for cur := &n; cur.Next != nil; cur = cur.Next {
		if depth++; depth > 100 {
			t.Fatal("recursion did not terminate")
		}
	}
}

func TestDeterministicStructs(t *testing.T) {
	a, _ := faker.Struct[Customer](faker.New(faker.WithSeed(42)))
	b, _ := faker.Struct[Customer](faker.New(faker.WithSeed(42)))
	if a.Name != b.Name || a.Age != b.Age || a.Email != b.Email {
		t.Fatal("same seed produced different structs")
	}
}
