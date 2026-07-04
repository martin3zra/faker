package faker

import (
	"context"
	"database/sql"
	"fmt"
	"sort"
	"strings"
)

// Execer is the subset of *sql.DB / *sql.Tx that SQLSink needs. Keeping the
// dependency to this interface means the faker core never imports a specific
// database driver or ORM: callers pass their own *sql.DB, a transaction, or a
// thin adapter (e.g. over playsql).
type Execer interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
}

// Queryer is the subset of *sql.DB / *sql.Tx needed for WithReturning.
// Optional: only required when a SQLSink is configured with WithReturning.
// Most Postgres drivers don't populate sql.Result.LastInsertId, so getting an
// inserted id back there means appending a RETURNING clause and reading the
// row it produces instead of the exec result.
type Queryer interface {
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Dialect selects placeholder syntax for generated INSERT statements.
type Dialect int

const (
	// Question uses ? placeholders (MySQL, SQLite).
	Question Dialect = iota
	// Dollar uses $1, $2, ... placeholders (PostgreSQL).
	Dollar
	// At uses @p1, @p2, ... placeholders (SQL Server).
	At
)

// SQLOption configures a SQLSink.
type SQLOption func(*sqlSink)

// WithDialect sets the placeholder dialect (default Question).
func WithDialect(d Dialect) SQLOption {
	return func(s *sqlSink) { s.dialect = d }
}

// WithContext sets the context used for each ExecContext call.
func WithContext(ctx context.Context) SQLOption {
	return func(s *sqlSink) { s.ctx = ctx }
}

// WithReturning appends `RETURNING column` to each INSERT and reads the
// resulting value back via QueryRowContext instead of
// sql.Result.LastInsertId. This is the path Postgres needs (its drivers
// generally don't populate LastInsertId); SQLite and MariaDB support
// RETURNING too. The Execer passed to SQLSink must also implement Queryer —
// *sql.DB and *sql.Tx both do — or Open fails fast.
//
//	sink := faker.SQLSink(db, "invoices", faker.WithDialect(faker.Dollar), faker.WithReturning("id"))
//	invoices, err := builder.Emit(userFactory.Count(10), sink, "ID")
func WithReturning(column string) SQLOption {
	return func(s *sqlSink) { s.returning = column }
}

// SQLSink writes each row as an INSERT into table via exec. Column order is
// stable (sorted) so statements are deterministic. It performs one INSERT per
// row; batch this behind a transaction by passing a *sql.Tx as the Execer.
func SQLSink(exec Execer, table string, opts ...SQLOption) Sink {
	s := &sqlSink{exec: exec, table: table, ctx: context.Background()}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

type sqlSink struct {
	exec      Execer
	table     string
	ctx       context.Context
	dialect   Dialect
	returning string
	lastID    int64
	lastErr   error
}

func (s *sqlSink) Open(Schema) error {
	if s.exec == nil {
		return fmt.Errorf("faker: SQLSink needs a non-nil Execer")
	}
	if s.table == "" {
		return fmt.Errorf("faker: SQLSink needs a table name")
	}
	if s.returning != "" {
		if _, ok := s.exec.(Queryer); !ok {
			return fmt.Errorf("faker: SQLSink: WithReturning(%q) requires an Execer that also implements Queryer (QueryRowContext), got %T", s.returning, s.exec)
		}
	}
	return nil
}

func (s *sqlSink) Write(row Row) error {
	if len(row) == 0 {
		return nil
	}
	cols := make([]string, 0, len(row))
	for c := range row {
		cols = append(cols, c)
	}
	sort.Strings(cols)

	args := make([]any, len(cols))
	placeholders := make([]string, len(cols))
	for i, c := range cols {
		args[i] = row[c]
		placeholders[i] = s.placeholder(i)
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		s.table, strings.Join(cols, ", "), strings.Join(placeholders, ", "))

	if s.returning != "" {
		// Open already verified s.exec implements Queryer.
		query += " RETURNING " + s.returning
		if err := s.exec.(Queryer).QueryRowContext(s.ctx, query, args...).Scan(&s.lastID); err != nil {
			return err
		}
		s.lastErr = nil
		return nil
	}

	result, err := s.exec.ExecContext(s.ctx, query, args...)
	if err != nil {
		return err
	}
	s.lastID, s.lastErr = result.LastInsertId()
	return nil
}

// LastInsertID reports the id assigned by the most recent Write. See
// IDWriter for which drivers populate it.
func (s *sqlSink) LastInsertID() (int64, error) { return s.lastID, s.lastErr }

func (s *sqlSink) Close() error { return nil }

func (s *sqlSink) placeholder(i int) string {
	switch s.dialect {
	case Dollar:
		return fmt.Sprintf("$%d", i+1)
	case At:
		return fmt.Sprintf("@p%d", i+1)
	default:
		return "?"
	}
}
