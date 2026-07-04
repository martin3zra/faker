package main

import (
	"go/parser"
	"go/token"
	"strings"
	"testing"

	"github.com/martin3zra/faker"
)

func TestExportName(t *testing.T) {
	cases := map[string]string{
		"credit_limit": "CreditLimit",
		"id":           "ID",
		"user_id":      "UserID",
		"api_url":      "APIURL",
		"name":         "Name",
		"first-name":   "FirstName",
	}
	for in, want := range cases {
		if got := exportName(in); got != want {
			t.Errorf("exportName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestGoTypeAndTagBody(t *testing.T) {
	f := faker.FieldSpec{Provider: "int", Directives: map[string]any{"between": [2]float64{1, 9}}}
	if typ, _ := goType(f); typ != "int" {
		t.Errorf("goType int = %q", typ)
	}
	// type-name provider is dropped from the tag; directive kept.
	if body := tagBody(f); body != "between=1,9" {
		t.Errorf("tagBody = %q, want between=1,9", body)
	}
	d := faker.FieldSpec{Provider: "datetime"}
	if typ, isTime := goType(d); typ != "time.Time" || !isTime {
		t.Errorf("goType datetime = %q,%v", typ, isTime)
	}
	u := faker.FieldSpec{Provider: "uuid"}
	if body := tagBody(u); body != "uuid" {
		t.Errorf("tagBody uuid = %q", body)
	}
}

func mustSchema(t *testing.T, yaml string) faker.Schema {
	t.Helper()
	s, err := faker.LoadCamel(strings.NewReader(yaml))
	if err != nil {
		t.Fatal(err)
	}
	return s
}

const genSpec = `
model: invoice
props:
  - id: uuid
  - amount: int between:100,500
  - status: oneof:draft
state:
  - void
  - paid
`

func TestGenerateStructParses(t *testing.T) {
	src, err := GenerateStruct("models", mustSchema(t, genSpec))
	if err != nil {
		t.Fatal(err)
	}
	assertParses(t, src)
	if !strings.Contains(string(src), "type Invoice struct") {
		t.Fatal("struct missing")
	}
}

func TestGenerateBuilderParsesAndHasMethods(t *testing.T) {
	src, err := GenerateBuilder("models", mustSchema(t, genSpec))
	if err != nil {
		t.Fatal(err)
	}
	assertParses(t, src)
	s := string(src)
	for _, want := range []string{
		"func NewInvoice(g *faker.Generator) *InvoiceBuilder",
		"func (b *InvoiceBuilder) Void() *InvoiceBuilder",
		"func (b *InvoiceBuilder) Paid() *InvoiceBuilder",
		"func (b *InvoiceBuilder) Amount(v int) *InvoiceBuilder",
		"func (b *InvoiceBuilder) Build() Invoice",
	} {
		if !strings.Contains(s, want) {
			t.Errorf("generated builder missing: %s", want)
		}
	}
}

func TestBuilderAddsStatusFieldWhenStatesButNoStatusProp(t *testing.T) {
	// spec has states but no status prop -> a Status field must be synthesized,
	// otherwise the state methods would not compile.
	src, err := GenerateBuilder("models", mustSchema(t, `
model: order
props:
  - total: int
state:
  - shipped
`))
	if err != nil {
		t.Fatal(err)
	}
	assertParses(t, src)
	if !strings.Contains(string(src), "Status string") {
		t.Fatal("Status field not synthesized")
	}
}

func assertParses(t *testing.T, src []byte) {
	t.Helper()
	if _, err := parser.ParseFile(token.NewFileSet(), "gen.go", src, parser.AllErrors); err != nil {
		t.Fatalf("generated code does not parse: %v\n%s", err, src)
	}
}
