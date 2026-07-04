package faker_test

import (
	"errors"
	"testing"

	"github.com/martin3zra/faker"
	"github.com/martin3zra/faker/registry"
)

// intProvider returns a native int, exercising setAny's convert path when
// assigned to a differently-sized int field.
type intProvider struct{}

func (intProvider) Keys() []string { return []string{"myint"} }
func (intProvider) Generate(string, registry.Context) (any, error) {
	return 7, nil
}

type Converts struct {
	Flag bool   `fake:"oneof=true,false"`
	Big  uint64 `fake:"oneof=42"`
	Num  int64  `fake:"myint"` // provider returns int -> convert to int64
	Note string `fake:"default="`
}

func TestConversionBranches(t *testing.T) {
	r := registry.New()
	r.Register(intProvider{})
	g := faker.New(faker.WithSeed(1), faker.WithRegistry(r))
	c, err := faker.Struct[Converts](g)
	if err != nil {
		t.Fatal(err)
	}
	if c.Big != 42 {
		t.Errorf("uint oneof failed: %d", c.Big)
	}
	if c.Num != 7 {
		t.Errorf("provider convert failed: %d", c.Num)
	}
	if c.Note != "" {
		t.Errorf("empty default should stay empty: %q", c.Note)
	}
}

func TestSchemaDefaultDirective(t *testing.T) {
	g := faker.New(faker.WithSeed(2))
	s := faker.Schema{Entity: "T", Count: 3, Fields: []faker.FieldSpec{
		{Name: "role", Directives: map[string]any{"default": "guest"}},
	}}
	rows, err := g.Generate(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range rows {
		if row["role"] != "guest" {
			t.Fatalf("default not applied: %v", row["role"])
		}
	}
}

type failSink struct{ err error }

func (f failSink) Open(faker.Schema) error { return f.err }
func (failSink) Write(faker.Row) error     { return nil }
func (failSink) Close() error              { return nil }

func TestGenerateIntoOpenError(t *testing.T) {
	g := faker.New()
	want := errors.New("boom")
	s := faker.Schema{Entity: "T", Count: 1}
	if err := g.GenerateInto(s, failSink{err: want}); !errors.Is(err, want) {
		t.Fatalf("expected open error, got %v", err)
	}
}

// PtrFields checks that provider, oneof, and default apply through a pointer
// when nullable keeps it non-nil (regression: previously errored on *string).
type PtrFields struct {
	Name   *string `fake:"name,nullable=0"`
	Status *string `fake:"oneof=active,pending,nullable=0"`
	Level  *string `fake:"default=basic,nullable=0"`
	Age    *int    `fake:"between=18,65,nullable=0"`
}

func TestPointerProviderOneofDefault(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	for range 50 {
		p, err := faker.Struct[PtrFields](g)
		if err != nil {
			t.Fatal(err)
		}
		if p.Name == nil || !contains(*p.Name, " ") {
			t.Fatalf("ptr provider failed: %v", p.Name)
		}
		if p.Status == nil || (*p.Status != "active" && *p.Status != "pending") {
			t.Fatalf("ptr oneof failed: %v", p.Status)
		}
		if p.Level == nil || *p.Level != "basic" {
			t.Fatalf("ptr default failed: %v", p.Level)
		}
		if p.Age == nil || *p.Age < 18 || *p.Age > 65 {
			t.Fatalf("ptr between failed: %v", p.Age)
		}
	}
}

func contains(s, sub string) bool {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return true
		}
	}
	return false
}

func TestValueUnknownProviderIsWrapped(t *testing.T) {
	g := faker.New()
	_, err := g.Value("nope")
	if !errors.Is(err, faker.ErrUnknownProvider) {
		t.Fatalf("want ErrUnknownProvider, got %v", err)
	}
}
