// Command faker generates fake data and code from a compact camel spec.
//
// Usage:
//
//	faker gen     -f spec.yaml [-n N] [-format json|csv|sql] [-table T] [-o out]
//	faker struct  -f spec.yaml [-pkg P] [-o out]
//	faker builder -f spec.yaml [-pkg P] [-o out]
//
// The spec is the compact camel format (see faker.LoadCamel):
//
//	model: invoice
//	count: 100
//	props:
//	  - amount: int between:100,500
//	  - status: oneof:draft,sent
//	state:
//	  - void
//	  - paid
package main

import (
	"fmt"
	"os"

	"github.com/martin3zra/faker"
)

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "gen":
		err = runGen(os.Args[2:])
	case "struct":
		err = runCodegen(os.Args[2:], false)
	case "builder":
		err = runCodegen(os.Args[2:], true)
	case "-h", "--help", "help":
		usage()
		return
	default:
		fmt.Fprintf(os.Stderr, "faker: unknown command %q\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "faker:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `faker - fake data & code generator

Commands:
  gen      generate rows as json, csv, or sql
  struct   generate a Go struct from a spec
  builder  generate a typed fluent builder (+ struct) from a spec

Run "faker <command> -h" for command flags.
`)
}

// loadSpec reads and decodes the spec file into a Schema.
func loadSpec(path string) (faker.Schema, error) {
	if path == "" {
		return faker.Schema{}, fmt.Errorf("missing -f spec.yaml")
	}
	fh, err := os.Open(path)
	if err != nil {
		return faker.Schema{}, err
	}
	defer fh.Close()
	return faker.LoadCamel(fh)
}
