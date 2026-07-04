package faker_test

import (
	"strings"
	"testing"
	"time"

	"github.com/martin3zra/faker"
)

func schema2() faker.Schema {
	return faker.Schema{Entity: "t", Count: 2, Fields: []faker.FieldSpec{
		{Name: "id", Provider: "int", Directives: map[string]any{"between": [2]float64{1, 5}}},
		{Name: "name", Provider: "name", Directives: map[string]any{}},
	}}
}

func TestCSVSink(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	var b strings.Builder
	if err := g.GenerateInto(schema2(), faker.CSVSink(&b)); err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.TrimSpace(b.String()), "\n")
	if lines[0] != "id,name" {
		t.Fatalf("header wrong: %q", lines[0])
	}
	if len(lines) != 3 { // header + 2 rows
		t.Fatalf("want 3 lines, got %d: %q", len(lines), b.String())
	}
}

func TestSQLDumpSink(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	var b strings.Builder
	if err := g.GenerateInto(schema2(), faker.SQLDumpSink(&b, "things")); err != nil {
		t.Fatal(err)
	}
	out := b.String()
	if strings.Count(out, "INSERT INTO things (id, name) VALUES") != 2 {
		t.Fatalf("unexpected sql: %q", out)
	}
}

func TestSQLDumpSinkNeedsTable(t *testing.T) {
	if err := faker.SQLDumpSink(&strings.Builder{}, "").Open(faker.Schema{}); err == nil {
		t.Fatal("empty table should error")
	}
}

func TestSQLLiteralQuoting(t *testing.T) {
	// Route values through the dump sink to exercise literal rendering.
	var b strings.Builder
	s := faker.SQLDumpSink(&b, "t")
	_ = s.Open(faker.Schema{Fields: []faker.FieldSpec{
		{Name: "s"}, {Name: "b"}, {Name: "n"}, {Name: "f"}, {Name: "t"}, {Name: "z"},
	}})
	_ = s.Write(faker.Row{
		"s": "O'Brien",
		"b": true,
		"n": 42,
		"f": 3.5,
		"t": time.Date(2020, 1, 2, 3, 4, 5, 0, time.UTC),
		"z": nil,
	})
	out := b.String()
	for _, want := range []string{"'O''Brien'", "TRUE", "42", "3.5", "2020-01-02T03:04:05Z", "NULL"} {
		if !strings.Contains(out, want) {
			t.Errorf("missing literal %q in %q", want, out)
		}
	}
}
