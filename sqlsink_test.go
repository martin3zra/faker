package faker_test

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"

	"github.com/martin3zra/faker"
)

// recExec records the statements and args passed to ExecContext.
type recExec struct {
	queries []string
	args    [][]any
	err     error
}

func (r *recExec) ExecContext(_ context.Context, q string, a ...any) (sql.Result, error) {
	r.queries = append(r.queries, q)
	r.args = append(r.args, a)
	return driverResult{}, r.err
}

type driverResult struct{}

func (driverResult) LastInsertId() (int64, error) { return 0, nil }
func (driverResult) RowsAffected() (int64, error) { return 1, nil }

func TestSQLSinkInsert(t *testing.T) {
	rec := &recExec{}
	s := faker.SQLSink(rec, "users")
	if err := s.Open(faker.Schema{}); err != nil {
		t.Fatal(err)
	}
	if err := s.Write(faker.Row{"id": 1, "name": "Ann"}); err != nil {
		t.Fatal(err)
	}
	_ = s.Close()

	if len(rec.queries) != 1 {
		t.Fatalf("want 1 query, got %d", len(rec.queries))
	}
	q := rec.queries[0]
	// columns are sorted -> id before name, ? placeholders
	if q != "INSERT INTO users (id, name) VALUES (?, ?)" {
		t.Fatalf("unexpected query: %q", q)
	}
	if rec.args[0][0] != 1 || rec.args[0][1] != "Ann" {
		t.Fatalf("args wrong: %v", rec.args[0])
	}
}

func TestSQLSinkDialects(t *testing.T) {
	cases := map[faker.Dialect]string{
		faker.Question: "INSERT INTO t (a, b) VALUES (?, ?)",
		faker.Dollar:   "INSERT INTO t (a, b) VALUES ($1, $2)",
		faker.At:       "INSERT INTO t (a, b) VALUES (@p1, @p2)",
	}
	for d, want := range cases {
		rec := &recExec{}
		s := faker.SQLSink(rec, "t", faker.WithDialect(d), faker.WithContext(context.Background()))
		_ = s.Open(faker.Schema{})
		_ = s.Write(faker.Row{"a": 1, "b": 2})
		if rec.queries[0] != want {
			t.Errorf("dialect %d: got %q want %q", d, rec.queries[0], want)
		}
	}
}

func TestSQLSinkOpenValidation(t *testing.T) {
	if err := faker.SQLSink(nil, "t").Open(faker.Schema{}); err == nil {
		t.Error("nil execer should fail Open")
	}
	if err := faker.SQLSink(&recExec{}, "").Open(faker.Schema{}); err == nil {
		t.Error("empty table should fail Open")
	}
}

func TestSQLSinkExecError(t *testing.T) {
	rec := &recExec{err: errors.New("db down")}
	s := faker.SQLSink(rec, "t")
	_ = s.Open(faker.Schema{})
	if err := s.Write(faker.Row{"a": 1}); err == nil || !strings.Contains(err.Error(), "db down") {
		t.Fatalf("exec error not propagated: %v", err)
	}
}

// idExec returns an incrementing LastInsertId per call, standing in for an
// autoincrement driver (SQLite, MySQL).
type idExec struct{ next int64 }

func (e *idExec) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	e.next++
	return idResult{id: e.next}, nil
}

type idResult struct{ id int64 }

func (r idResult) LastInsertId() (int64, error) { return r.id, nil }
func (r idResult) RowsAffected() (int64, error) { return 1, nil }

func TestSQLSinkImplementsIDWriter(t *testing.T) {
	exec := &idExec{}
	sink := faker.SQLSink(exec, "t")

	iw, ok := sink.(faker.IDWriter)
	if !ok {
		t.Fatal("SQLSink should implement faker.IDWriter")
	}
	if err := sink.Open(faker.Schema{}); err != nil {
		t.Fatal(err)
	}

	if err := sink.Write(faker.Row{"a": 1}); err != nil {
		t.Fatal(err)
	}
	if id, err := iw.LastInsertID(); err != nil || id != 1 {
		t.Fatalf("want id=1, got id=%d err=%v", id, err)
	}

	if err := sink.Write(faker.Row{"a": 2}); err != nil {
		t.Fatal(err)
	}
	if id, err := iw.LastInsertID(); err != nil || id != 2 {
		t.Fatalf("want id=2 after second write, got id=%d err=%v", id, err)
	}
}

func TestSQLSinkReturningRequiresQueryer(t *testing.T) {
	// recExec only implements ExecContext, not QueryRowContext — the shape a
	// Postgres driver's *sql.DB/*sql.Tx would satisfy for WithReturning.
	rec := &recExec{}
	s := faker.SQLSink(rec, "t", faker.WithReturning("id"))
	if err := s.Open(faker.Schema{}); err == nil {
		t.Fatal("want Open to fail fast: exec does not implement faker.Queryer")
	}
}

func TestSQLSinkEmptyRowSkipped(t *testing.T) {
	rec := &recExec{}
	s := faker.SQLSink(rec, "t")
	_ = s.Open(faker.Schema{})
	if err := s.Write(faker.Row{}); err != nil {
		t.Fatal(err)
	}
	if len(rec.queries) != 0 {
		t.Fatal("empty row should not emit a statement")
	}
}
