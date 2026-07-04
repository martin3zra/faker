package main

import (
	"flag"
	"io"
	"os"
)

func runCodegen(args []string, asBuilder bool) error {
	name := "struct"
	if asBuilder {
		name = "builder"
	}
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	specPath := fs.String("f", "", "spec YAML file")
	pkg := fs.String("pkg", "models", "package name for generated code")
	out := fs.String("o", "", "output file (default stdout)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	schema, err := loadSpec(*specPath)
	if err != nil {
		return err
	}

	var src []byte
	if asBuilder {
		src, err = GenerateBuilder(*pkg, schema)
	} else {
		src, err = GenerateStruct(*pkg, schema)
	}
	if err != nil {
		return err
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
	_, err = w.Write(src)
	return err
}
