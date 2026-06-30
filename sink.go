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
