package faker

import (
	"encoding/csv"
	"fmt"
	"io"
)

// CSVSink writes rows as CSV to w. Column order follows the schema's field
// order (stable and deterministic); a header row is written on Open. Values not
// present in a row are written as empty fields.
func CSVSink(w io.Writer) Sink { return &csvSink{w: csv.NewWriter(w)} }

type csvSink struct {
	w    *csv.Writer
	cols []string
}

func (s *csvSink) Open(schema Schema) error {
	s.cols = make([]string, len(schema.Fields))
	for i, f := range schema.Fields {
		s.cols[i] = f.Name
	}
	if len(s.cols) == 0 {
		return nil
	}
	return s.w.Write(s.cols)
}

func (s *csvSink) Write(row Row) error {
	// Fall back to the row's own keys if the schema had no fields (e.g. ToRow).
	cols := s.cols
	if len(cols) == 0 {
		cols = sortedKeys(row)
		if err := s.w.Write(cols); err != nil {
			return err
		}
		s.cols = cols
	}
	rec := make([]string, len(cols))
	for i, c := range cols {
		if v, ok := row[c]; ok && v != nil {
			rec[i] = fmt.Sprint(v)
		}
	}
	return s.w.Write(rec)
}

func (s *csvSink) Close() error {
	s.w.Flush()
	return s.w.Error()
}
