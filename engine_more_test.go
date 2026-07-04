package faker_test

import (
	"testing"

	"github.com/martin3zra/faker"
)

type Numbers struct {
	U8    uint8
	U     uint
	I32   int32
	F32   float32 `fake:"between=1,2"`
	Arr   [3]int  `fake:""`
	Ratio float64 `fake:"between=0,10"`
	Level string  `fake:"default=basic"`
	Kind  int     `fake:"oneof=1,2,3"`
	Ptr   *int    `fake:"nullable=0"` // never nil -> exercises kept-pointer path
}

func TestNumericAndPointerBranches(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	n, err := faker.Struct[Numbers](g)
	if err != nil {
		t.Fatal(err)
	}
	if n.F32 < 1 || n.F32 > 2 {
		t.Errorf("F32 out of range: %v", n.F32)
	}
	if n.Ratio < 0 || n.Ratio > 10 {
		t.Errorf("Ratio out of range: %v", n.Ratio)
	}
	if n.Level != "basic" {
		t.Errorf("default not applied: %q", n.Level)
	}
	if n.Kind < 1 || n.Kind > 3 {
		t.Errorf("oneof int failed: %d", n.Kind)
	}
	if n.Ptr == nil {
		t.Error("nullable=0 pointer should never be nil")
	}
	var zero [3]int
	if n.Arr == zero {
		t.Error("array not filled")
	}
}

func TestSliceMapNegativeCount(t *testing.T) {
	g := faker.New()
	if _, err := faker.Slice[Numbers](g, -1); err == nil {
		t.Error("Slice(-1) should error")
	}
	if _, err := faker.Map[int, int](g, -1); err == nil {
		t.Error("Map(-1) should error")
	}
}

func TestSchemaNativeIntFloat(t *testing.T) {
	g := faker.New(faker.WithSeed(2))
	s := faker.Schema{Entity: "T", Count: 20, Fields: []faker.FieldSpec{
		{Name: "i", Provider: "int", Directives: map[string]any{"between": [2]float64{5, 9}}},
		{Name: "f", Provider: "float", Directives: map[string]any{"between": [2]float64{0, 1}}},
		{Name: "raw", Provider: "int", Directives: map[string]any{}},
		{Name: "rawf", Provider: "float", Directives: map[string]any{}},
	}}
	rows, err := g.Generate(s)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if v := r["i"].(int); v < 5 || v > 9 {
			t.Errorf("int between failed: %d", v)
		}
		if v := r["f"].(float64); v < 0 || v > 1 {
			t.Errorf("float between failed: %v", v)
		}
		if _, ok := r["raw"].(int); !ok {
			t.Error("raw int wrong type")
		}
		if _, ok := r["rawf"].(float64); !ok {
			t.Error("raw float wrong type")
		}
	}
}

// TopStringT exercises Struct[T] where T is a non-struct type.
func TestStructNonStructType(t *testing.T) {
	g := faker.New(faker.WithSeed(3))
	s, err := faker.Struct[string](g)
	if err != nil || s == "" {
		t.Fatalf("Struct[string] = %q err=%v", s, err)
	}
	n, err := faker.Struct[int](g)
	if err != nil {
		t.Fatal(err)
	}
	_ = n
}

// badTag has an unparseable tag; Describe must surface the error through fill.
type badTag struct {
	X int `fake:"between=oops"`
}

func TestFillPropagatesTagError(t *testing.T) {
	g := faker.New()
	var b badTag
	if err := g.Fill(&b); err == nil {
		t.Fatal("expected tag parse error")
	}
}
