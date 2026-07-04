package faker

import (
	"fmt"
	"io"
	"sort"
	"strconv"
	"strings"
	"time"
)

// SQLDumpSink writes rows as textual INSERT statements to w (one per line),
// with values rendered as SQL literals. Use it to produce a .sql seed file;
// use SQLSink to execute against a live database instead. Column order follows
// the schema's fields.
func SQLDumpSink(w io.Writer, table string) Sink {
	return &sqlDumpSink{w: w, table: table}
}

type sqlDumpSink struct {
	w     io.Writer
	table string
	cols  []string
}

func (s *sqlDumpSink) Open(schema Schema) error {
	if s.table == "" {
		return fmt.Errorf("faker: SQLDumpSink needs a table name")
	}
	s.cols = make([]string, len(schema.Fields))
	for i, f := range schema.Fields {
		s.cols[i] = f.Name
	}
	return nil
}

func (s *sqlDumpSink) Write(row Row) error {
	cols := s.cols
	if len(cols) == 0 {
		cols = sortedKeys(row)
	}
	vals := make([]string, len(cols))
	for i, c := range cols {
		vals[i] = sqlLiteral(row[c])
	}
	_, err := fmt.Fprintf(s.w, "INSERT INTO %s (%s) VALUES (%s);\n",
		s.table, strings.Join(cols, ", "), strings.Join(vals, ", "))
	return err
}

func (s *sqlDumpSink) Close() error { return nil }

// sqlLiteral renders v as a SQL literal.
func sqlLiteral(v any) string {
	switch x := v.(type) {
	case nil:
		return "NULL"
	case string:
		return "'" + strings.ReplaceAll(x, "'", "''") + "'"
	case bool:
		if x {
			return "TRUE"
		}
		return "FALSE"
	case time.Time:
		return "'" + x.Format(time.RFC3339) + "'"
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64:
		return fmt.Sprintf("%d", x)
	case float32, float64:
		return strconv.FormatFloat(toFloat(x), 'f', -1, 64)
	default:
		return "'" + strings.ReplaceAll(fmt.Sprint(x), "'", "''") + "'"
	}
}

func toFloat(v any) float64 {
	switch x := v.(type) {
	case float32:
		return float64(x)
	case float64:
		return x
	default:
		return 0
	}
}

func sortedKeys(row Row) []string {
	keys := make([]string, 0, len(row))
	for k := range row {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
