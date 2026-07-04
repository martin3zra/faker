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

func TestEmitPropagatesSinkError(t *testing.T) {
	g := faker.New(faker.WithSeed(1))
	rec := &recExec{err: errors.New("boom")}
	_, err := builder.Emit(builder.New[Account](g).Count(2), faker.SQLSink(rec, "t"))
	if err == nil {
		t.Fatal("expected sink error to propagate")
	}
}
