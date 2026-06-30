package faker_test

import (
	"bytes"
	"sync"
	"testing"

	"github.com/martin3zra/faker"
)

func TestSeedIsDeterministic(t *testing.T) {
	a := faker.New(faker.WithSeed(42))
	b := faker.New(faker.WithSeed(42))
	for i := range 100 {
		if got, want := a.Int(), b.Int(); got != want {
			t.Fatalf("seed not deterministic at %d: %d != %d", i, got, want)
		}
	}
}

func TestDifferentSeedsDiffer(t *testing.T) {
	a := faker.New(faker.WithSeed(1))
	b := faker.New(faker.WithSeed(2))
	same := true
	for range 100 {
		if a.Int() != b.Int() {
			same = false
			break
		}
	}
	if same {
		t.Fatal("distinct seeds produced identical streams")
	}
}

func TestIntRangeBounds(t *testing.T) {
	g := faker.New(faker.WithSeed(7))
	for range 1000 {
		v := g.IntRange(18, 65)
		if v < 18 || v > 65 {
			t.Fatalf("IntRange out of bounds: %d", v)
		}
	}
}

func TestLocaleDefaultAndOption(t *testing.T) {
	if g := faker.New(); g.Locale() != "en" {
		t.Fatalf("default locale = %q, want en", g.Locale())
	}
	if g := faker.New(faker.WithLocale("es")); g.Locale() != "es" {
		t.Fatalf("locale = %q, want es", g.Locale())
	}
}

func TestConcurrentUseIsSafe(t *testing.T) {
	g := faker.New(faker.WithSeed(99))
	var wg sync.WaitGroup
	for range 50 {
		wg.Add(1)
		go func() { defer wg.Done(); _ = g.Int() }()
	}
	wg.Wait()
}

func TestSinks(t *testing.T) {
	g := faker.New(faker.WithSeed(3))
	var rows faker.Rows
	mem := faker.MemorySink(&rows)
	_ = mem.Open(faker.Schema{Entity: "T"})
	_ = mem.Write(faker.Row{"n": g.Int()})
	_ = mem.Write(faker.Row{"n": g.Int()})
	_ = mem.Close()
	if len(rows) != 2 {
		t.Fatalf("MemorySink rows = %d, want 2", len(rows))
	}

	var buf bytes.Buffer
	js := faker.JSONSink(&buf)
	_ = js.Open(faker.Schema{})
	_ = js.Write(faker.Row{"a": 1})
	_ = js.Write(faker.Row{"a": 2})
	_ = js.Close()
	if got := buf.String(); got[0] != '[' || got[len(got)-1] != ']' {
		t.Fatalf("JSONSink not array-wrapped: %q", got)
	}
}
