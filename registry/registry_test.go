package registry_test

import (
	"testing"

	"github.com/martin3zra/faker/locales"
	"github.com/martin3zra/faker/random"
	"github.com/martin3zra/faker/registry"
)

type fakeProvider struct{ out string }

func (p fakeProvider) Keys() []string { return []string{"k1", "k2"} }
func (p fakeProvider) Generate(string, registry.Context) (any, error) {
	return p.out, nil
}

func ctx(t *testing.T) registry.Context {
	t.Helper()
	d, err := locales.Load("en")
	if err != nil {
		t.Fatal(err)
	}
	return registry.Context{Rand: random.NewSource(1), Locale: d}
}

func TestRegisterAndResolve(t *testing.T) {
	r := registry.New()
	r.Register(fakeProvider{out: "x"})
	for _, k := range []string{"k1", "k2"} {
		p, ok := r.Resolve(k)
		if !ok {
			t.Fatalf("key %q not resolved", k)
		}
		v, _ := p.Generate(k, ctx(t))
		if v != "x" {
			t.Fatalf("got %v, want x", v)
		}
	}
}

func TestResolveMissing(t *testing.T) {
	if _, ok := registry.New().Resolve("nope"); ok {
		t.Fatal("expected miss")
	}
}

func TestLaterRegistrationOverrides(t *testing.T) {
	r := registry.New()
	r.Register(fakeProvider{out: "old"})
	r.Register(fakeProvider{out: "new"})
	p, _ := r.Resolve("k1")
	if v, _ := p.Generate("k1", ctx(t)); v != "new" {
		t.Fatalf("override failed: %v", v)
	}
}

func TestCloneIsIndependent(t *testing.T) {
	r := registry.New()
	r.Register(fakeProvider{out: "a"})
	clone := r.Clone()
	clone.Register(fakeProvider{out: "b"}) // mutate clone only

	orig, _ := r.Resolve("k1")
	if v, _ := orig.Generate("k1", ctx(t)); v != "a" {
		t.Fatalf("clone mutation leaked to original: %v", v)
	}
	if len(r.Keys()) != 2 {
		t.Fatalf("Keys = %v", r.Keys())
	}
}

func TestContextHelpers(t *testing.T) {
	c := ctx(t)
	if c.Pick("first_name") == "" {
		t.Fatal("Pick empty")
	}
	if n := c.Intn(5); n < 0 || n >= 5 {
		t.Fatalf("Intn out of range: %d", n)
	}
}
