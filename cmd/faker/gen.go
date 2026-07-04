package main

import (
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/martin3zra/faker"
)

func runGen(args []string) error {
	fs := flag.NewFlagSet("gen", flag.ContinueOnError)
	specPath := fs.String("f", "", "spec YAML file")
	n := fs.Int("n", 0, "number of rows (overrides spec count)")
	format := fs.String("format", "json", "output format: json, csv, sql")
	table := fs.String("table", "", "table name (csv/sql; defaults to entity)")
	out := fs.String("o", "", "output file (default stdout)")
	seed := fs.Int64("seed", 0, "random seed")
	if err := fs.Parse(args); err != nil {
		return err
	}

	schema, err := loadSpec(*specPath)
	if err != nil {
		return err
	}
	if *n > 0 {
		schema.Count = *n
	}
	if schema.Count <= 0 {
		schema.Count = 10
	}

	w := io.Writer(os.Stdout)
	if *out != "" {
		fh, err := os.Create(*out)
		if err != nil {
			return err
		}
		defer fh.Close()
		w = fh
	}

	tbl := *table
	if tbl == "" {
		tbl = schema.Entity
	}

	var sink faker.Sink
	switch *format {
	case "json":
		sink = faker.JSONSink(w)
	case "csv":
		sink = faker.CSVSink(w)
	case "sql":
		sink = faker.SQLDumpSink(w, tbl)
	default:
		return fmt.Errorf("unknown format %q (want json, csv, sql)", *format)
	}

	g := faker.New(faker.WithSeed(*seed))
	return g.GenerateInto(schema, sink)
}
