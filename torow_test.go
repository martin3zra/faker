package faker_test

import (
	"testing"
	"time"

	"github.com/martin3zra/faker"
)

func TestToRowScalarsAndNaming(t *testing.T) {
	type Model struct {
		ID        int
		FirstName string
		CreatedAt time.Time
		HTTPCode  int
		Renamed   string `db:"custom_col"`
		Ignored   string `db:"-"`
		//lint:ignore U1000 present to verify unexported fields are skipped
		private string
		Items   []int // relation -> omitted
		Nested  struct{ X int }
	}
	m := Model{ID: 5, FirstName: "Ann", HTTPCode: 200, Renamed: "r", Ignored: "no"}
	row, err := faker.ToRow(m)
	if err != nil {
		t.Fatal(err)
	}
	want := map[string]any{
		"id":         5,
		"first_name": "Ann",
		"http_code":  200,
		"custom_col": "r",
	}
	for k, v := range want {
		if row[k] != v {
			t.Errorf("row[%q] = %v, want %v", k, row[k], v)
		}
	}
	if _, ok := row["created_at"]; !ok {
		t.Error("created_at missing")
	}
	for _, bad := range []string{"ignored", "items", "nested", "private", "renamed"} {
		if _, ok := row[bad]; ok {
			t.Errorf("column %q should be absent", bad)
		}
	}
}

func TestToRowPointerDeref(t *testing.T) {
	type M struct {
		A *int
		B *string
	}
	n := 7
	row, err := faker.ToRow(&M{A: &n, B: nil})
	if err != nil {
		t.Fatal(err)
	}
	if row["a"] != 7 {
		t.Errorf("deref failed: %v", row["a"])
	}
	if v, ok := row["b"]; !ok || v != nil {
		t.Errorf("nil pointer should be nil column, got %v ok=%v", v, ok)
	}
}

func TestToRowErrors(t *testing.T) {
	if _, err := faker.ToRow(42); err == nil {
		t.Error("non-struct should error")
	}
	var p *struct{ X int }
	if _, err := faker.ToRow(p); err == nil {
		t.Error("nil pointer should error")
	}
}
