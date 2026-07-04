package builder_test

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	"github.com/martin3zra/faker"
	"github.com/martin3zra/faker/builder"
)

type recExec struct {
	rows int
	err  error
}

func (r *recExec) ExecContext(context.Context, string, ...any) (sql.Result, error) {
	r.rows++
	return res{}, r.err
}

type res struct{}

func (res) LastInsertId() (int64, error) { return 0, nil }
func (res) RowsAffected() (int64, error) { return 1, nil }

type Account struct {
	ID     string `fake:"word"`
	Name   string `fake:"name"`
	Active bool
}

func TestEmitToSQLSink(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	rec := &recExec{}
	active := builder.Trait[Account](func(a *Account) { a.Active = true })

	accounts, err := builder.Emit(
		builder.New[Account](g).With(active).Count(5),
		faker.SQLSink(rec, "accounts"),
	)
	if err != nil {
		t.Fatal(err)
	}
	if len(accounts) != 5 || rec.rows != 5 {
		t.Fatalf("built=%d inserted=%d, want 5/5", len(accounts), rec.rows)
	}
	for _, a := range accounts {
		if !a.Active {
			t.Fatal("trait not applied before persistence")
		}
	}
}

func TestEmitToMemorySink(t *testing.T) {
	g := faker.New(faker.WithSeed(2))
	var rows faker.Rows
	_, err := builder.Emit(builder.New[Account](g).Count(3), faker.MemorySink(&rows))
	if err != nil {
		t.Fatal(err)
	}
	if len(rows) != 3 {
		t.Fatalf("want 3 rows, got %d", len(rows))
	}
	if _, ok := rows[0]["name"]; !ok {
		t.Fatalf("expected snake_case name column: %v", rows[0])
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

type Widget struct {
	ID   int    `fake:"-"`
	Name string `fake:"name"`
}

func TestEmitWritesBackAutoincrementID(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	exec := &idExec{}

	widgets, err := builder.Emit(builder.New[Widget](g).Count(3), faker.SQLSink(exec, "widgets"), "ID")
	if err != nil {
		t.Fatal(err)
	}
	for i, w := range widgets {
		want := i + 1
		if w.ID != want {
			t.Fatalf("widget %d: want ID=%d, got %d", i, want, w.ID)
		}
	}
}

func TestEmitPKFieldRequiresIDWriter(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	var rows faker.Rows

	_, err := builder.Emit(builder.New[Widget](g).Count(1), faker.MemorySink(&rows), "ID")
	if err == nil {
		t.Fatal("want error: MemorySink does not implement faker.IDWriter")
	}
}

func TestEmitWithoutPKFieldLeavesIDUntouched(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	exec := &idExec{}

	widgets, err := builder.Emit(builder.New[Widget](g).Count(2), faker.SQLSink(exec, "widgets"))
	if err != nil {
		t.Fatal(err)
	}
	// Widget.ID is `fake:"-"` (zero value); no pkField means Emit never
	// touches it, even though the sink could supply an id.
	for _, w := range widgets {
		if w.ID != 0 {
			t.Fatalf("want ID untouched (0), got %d", w.ID)
		}
	}
}

func TestEmitPropagatesSinkError(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	rec := &recExec{err: errors.New("boom")}
	_, err := builder.Emit(builder.New[Account](g).Count(2), faker.SQLSink(rec, "t"))
	if err == nil {
		t.Fatal("expected sink error to propagate")
	}
}
