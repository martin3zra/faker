package faker_test

import (
	"io"
	"testing"

	"github.com/martin3zra/faker"
)

func BenchmarkName(b *testing.B) {
	g := faker.New(faker.WithSeed(1))
	b.ReportAllocs()
	for b.Loop() {
		_ = g.Name()
	}
}

func BenchmarkStruct(b *testing.B) {
	g := faker.New(faker.WithSeed(1))
	b.ReportAllocs()
	for b.Loop() {
		_, _ = faker.Struct[Customer](g)
	}
}

func BenchmarkFill(b *testing.B) {
	g := faker.New(faker.WithSeed(1))
	var c Customer
	b.ReportAllocs()
	for b.Loop() {
		_ = g.Fill(&c)
	}
}

func BenchmarkGenerateIntoJSON(b *testing.B) {
	g := faker.New(faker.WithSeed(1))
	s := faker.Schema{
		Entity: "T",
		Count:  1,
		Fields: []faker.FieldSpec{
			{Name: "Name", Provider: "name", Directives: map[string]any{}},
			{Name: "Email", Provider: "email", Directives: map[string]any{}},
		},
	}
	sink := faker.JSONSink(io.Discard)
	b.ReportAllocs()
	for b.Loop() {
		_ = g.GenerateInto(s, sink)
	}
}
