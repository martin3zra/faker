package faker_test

import (
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/martin3zra/faker"
)

// txStub backs the WithTx begin-error path (a real *sql.Tx needs a driver).
type txStub struct{ beginErr error }

func (s *txStub) Begin() (*sql.Tx, error) { return nil, s.beginErr }

func TestWithTxBeginError(t *testing.T) {
	s := &txStub{beginErr: errors.New("no conn")}
	err := faker.WithTx(s, func(faker.Execer) error { return nil })
	if err == nil || !strings.Contains(err.Error(), "no conn") {
		t.Fatalf("begin error not surfaced: %v", err)
	}
}

func TestAttachPivotRows(t *testing.T) {
	rec := &recExec{}
	err := faker.Attach(rec, "company_user",
		"company_id", "c1",
		"user_id", []any{"u1", "u2", "u3"},
		faker.Row{"role": "supervisor"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(rec.queries) != 3 {
		t.Fatalf("want 3 pivot inserts, got %d", len(rec.queries))
	}
	// columns sorted: company_id, role, user_id
	if !strings.Contains(rec.queries[0], "INSERT INTO company_user (company_id, role, user_id)") {
		t.Fatalf("unexpected pivot sql: %q", rec.queries[0])
	}
	// first row's args in sorted-column order
	got := rec.args[0]
	if got[0] != "c1" || got[1] != "supervisor" || got[2] != "u1" {
		t.Fatalf("pivot args wrong: %v", got)
	}
}

func TestAttachPropagatesError(t *testing.T) {
	rec := &recExec{err: errors.New("boom")}
	err := faker.Attach(rec, "t", "a", 1, "b", []any{2}, nil)
	if err == nil {
		t.Fatal("expected attach error")
	}
}

func TestAttachEmptyRights(t *testing.T) {
	rec := &recExec{}
	if err := faker.Attach(rec, "t", "a", 1, "b", nil, nil); err != nil {
		t.Fatal(err)
	}
	if len(rec.queries) != 0 {
		t.Fatal("no rights -> no statements")
	}
}
