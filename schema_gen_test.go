package faker_test

import (
	"strings"
	"testing"

	"github.com/martin3zra/faker"
)

const specYAML = `
entity: Customer
count: 5
fields:
  - name: Name
    provider: name
  - name: Email
    provider: email
  - name: Age
    provider: int
    between: [18, 65]
  - name: Status
    provider: oneof
    values: [active, pending]
  - name: Middle
    provider: name
    nullable: 100
`

func TestLoadSpecAndGenerate(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	s, err := faker.LoadSpec(strings.NewReader(specYAML))
	if err != nil {
		t.Fatal(err)
	}
	if s.Entity != "Customer" || s.Count != 5 || len(s.Fields) != 5 {
		t.Fatalf("schema decoded wrong: %+v", s)
	}
	rows, err := g.Generate(s)
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 5 {
		t.Fatalf("got %d rows, want 5", len(rows))
	}
	for _, r := range rows {
		if r["Name"] == "" {
			t.Error("Name empty")
		}
		age, ok := r["Age"].(int)
		if !ok || age < 18 || age > 65 {
			t.Errorf("Age wrong: %v", r["Age"])
		}
		if st := r["Status"]; st != "active" && st != "pending" {
			t.Errorf("Status not oneof: %v", st)
		}
		if r["Middle"] != nil {
			t.Errorf("nullable=100 should be nil: %v", r["Middle"])
		}
	}
}

func TestLoadSpecErrors(t *testing.T) {
	cases := []string{
		`count: 1`,                            // missing entity
		"entity: X\nfields:\n  - provider: a", // field missing name
		"entity: X\nfields:\n  - {name: a, between: [1]}", // bad between
		`: : bad yaml`,
	}
	for _, in := range cases {
		if _, err := faker.LoadSpec(strings.NewReader(in)); err == nil {
			t.Errorf("expected error for %q", in)
		}
	}
}

func TestGenerateIntoJSONSink(t *testing.T) {
	g := faker.New(faker.WithSeed(2))
	s := faker.Schema{
		Entity: "T",
		Count:  3,
		Fields: []faker.FieldSpec{{Name: "City", Provider: "city", Directives: map[string]any{}}},
	}
	var b strings.Builder
	if err := g.GenerateInto(s, faker.JSONSink(&b)); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if !strings.HasPrefix(out, "[") || !strings.HasSuffix(out, "]") {
		t.Fatalf("not a JSON array: %q", out)
	}
	if strings.Count(out, "City") != 3 {
		t.Fatalf("expected 3 rows: %q", out)
	}
}
