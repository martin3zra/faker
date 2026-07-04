// Command demo shows the faker API as it exists after Phase 3: struct
// generation with tags, in-place Fill, and YAML-driven schema generation.
package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/martin3zra/faker"
)

type Address struct {
	City    string `fake:"city"`
	Country string `fake:"country"`
	Zip     string `fake:"zip"`
}

type Customer struct {
	ID      int     `fake:"-"` // skipped
	Name    string  `fake:"name"`
	Email   string  `fake:"email"`
	Age     int     `fake:"between=18,65"`
	Status  string  `fake:"oneof=active,pending,closed"`
	Address Address // nested struct, filled recursively
	Middle  *string `fake:"name,nullable=50"` // 50% nil
}

func main() {
	g := faker.New(faker.WithSeed(42)) // deterministic

	fmt.Println("== primitives ==")
	fmt.Println("Name:    ", g.Name())
	fmt.Println("Email:   ", g.Email())
	fmt.Println("City:    ", g.City())
	fmt.Println("Sentence:", g.Sentence())

	fmt.Println("\n== Struct[Customer] ==")
	c, _ := faker.Struct[Customer](g)
	fmt.Printf("%+v\n", c)
	if c.Middle != nil {
		fmt.Println("Middle:", *c.Middle)
	} else {
		fmt.Println("Middle: <nil>")
	}

	fmt.Println("\n== Slice[Customer](3) ==")
	cs, _ := faker.Slice[Customer](g, 3)
	for i, x := range cs {
		fmt.Printf("%d: %s <%s> age=%d status=%s\n", i, x.Name, x.Email, x.Age, x.Status)
	}

	fmt.Println("\n== locale es ==")
	es := faker.New(faker.WithSeed(42), faker.WithLocale("es"))
	fmt.Println("Name:", es.Name(), "| City:", es.City())

	fmt.Println("\n== YAML fake-spec -> JSON ==")
	const spec = `
entity: Customer
count: 3
fields:
  - name: Name
    provider: name
  - name: Email
    provider: email
  - name: Age
    provider: int
    between: [18, 65]
  - name: Status
    provider: oneof
    values: [active, pending]
`
	schema, err := faker.LoadSpec(strings.NewReader(spec))
	if err != nil {
		panic(err)
	}
	if err := g.GenerateInto(schema, faker.JSONSink(os.Stdout)); err != nil {
		panic(err)
	}
	fmt.Println()
}
