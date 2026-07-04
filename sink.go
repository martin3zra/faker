package faker

import (
	"encoding/json"
	"io"
)

// Sink is the destination for generated rows. Generation is decoupled from
// where data lands, so DB / CSV / SQL adapters can be added without touching
// the core (see DESIGN.md §7). A Sink is used as: Open, Write*, Close.
type Sink interface {
	// Open is called once with the schema before any rows are written.
	Open(schema Schema) error
	// Write is called once per generated row.
	Write(row Row) error
	// Close flushes and releases resources. It is called exactly once.
	Close() error
}

// IDWriter is an optional Sink capability: sinks that know the
// database-assigned identifier of the row most recently written (e.g. an
// autoincrement primary key) implement it. builder.Emit uses it, when asked,
// to write that id back onto the built value before dependent relations are
// wired — the id doesn't exist until the row is actually persisted.
//
// SQLSink implements this two ways: by default via sql.Result.LastInsertId
// (SQLite, MySQL), or via a RETURNING clause when configured with
// WithReturning (Postgres, SQLite, MariaDB) — the latter needed because most
// Postgres drivers don't populate LastInsertId at all.
type IDWriter interface {
	Sink
	// LastInsertID reports the id from the most recent Write. Its meaning is
	// only defined immediately after a successful Write.
	LastInsertID() (int64, error)
}

// MemorySink collects rows into dst. Useful for tests and in-process use.
func MemorySink(dst *Rows) Sink { return &memorySink{dst: dst} }

type memorySink struct{ dst *Rows }

func (s *memorySink) Open(Schema) error { return nil }
func (s *memorySink) Write(row Row) error {
	*s.dst = append(*s.dst, row)
	return nil
}
func (s *memorySink) Close() error { return nil }

// JSONSink streams rows to w as a JSON array.
func JSONSink(w io.Writer) Sink { return &jsonSink{w: w} }

type jsonSink struct {
	w     io.Writer
	enc   *json.Encoder
	wrote bool
}

func (s *jsonSink) Open(Schema) error {
	s.enc = json.NewEncoder(s.w)
	_, err := io.WriteString(s.w, "[")
	return err
}

func (s *jsonSink) Write(row Row) error {
	if s.wrote {
		if _, err := io.WriteString(s.w, ","); err != nil {
			return err
		}
	}
	s.wrote = true
	return s.enc.Encode(row)
}

func (s *jsonSink) Close() error {
	_, err := io.WriteString(s.w, "]")
	return err
}
