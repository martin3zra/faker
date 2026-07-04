# faker

A modern fake-data library for Go 1.25+ — generic-first, concurrency-safe,
deterministic, and extensible. Not a port of PHP Faker: this is what Faker would
look like if designed today for idiomatic Go.

> **Status: Phase 3.** Struct generation (`Struct`/`Slice`/`Map`/`Fill`),
> cached reflection metadata, the `fake:` tag parser, and YAML-driven generation
> are in place on top of the Phase 1–2 core. Uniqueness and the full constraint
> set land in Phase 4. See [DESIGN.md](DESIGN.md) for the full plan.

## Install

```bash
go get github.com/martin3zra/faker
```

## Quick start

```go
g := faker.New(faker.WithSeed(42))

g.Name()          // "Olivia Martinez"
g.Email()         // "olivia.martinez42@example.com"
g.City()          // "Riverside"
g.Sentence()      // "Lorem ipsum dolor sit amet consectetur."

g.Int()           // deterministic under the seed
g.IntRange(18, 65)
g.Bool()
g.Float64()
```

Locale-aware (English fallback per missing key):

```go
es := faker.New(faker.WithLocale("es"))
es.Name()         // "Lucía García"
```

Register your own provider:

```go
faker.RegisterProvider(myProvider{})   // adds keys to the default registry
g.Value("my_key")                      // dynamic, returns (any, error)
```

## Two ways to describe data

faker mirrors a migration tool's dual front-end: describe fake data as a **Go
struct** or as **YAML**, both normalized to one internal `Schema`.

```go
type Customer struct {
    ID     int     `fake:"-"`               // skipped
    Name   string  `fake:"name"`
    Email  string  `fake:"email"`
    Age    int     `fake:"between=18,65"`
    Status string  `fake:"oneof=active,pending"`
    Middle *string `fake:"name,nullable=30"` // 30% nil
}

c  := faker.Struct[Customer](g)       // one (methods can't take type params)
cs := faker.Slice[Customer](g, 100)   // many
m  := faker.Map[int, Customer](g, 100)

var existing Customer
g.Fill(&existing)                     // fill in place, recursive
```

```go
schema, _ := faker.LoadSpec(file)     // YAML fake-spec -> Schema
rows, _   := g.Generate(schema)       // []map[string]any
g.GenerateInto(schema, faker.JSONSink(os.Stdout))
```

```yaml
entity: Customer
count: 100
fields:
  - name: Name
    provider: name
  - name: Email
    provider: email
    unique: true
  - name: Age
    provider: int
    between: [18, 65]
  - name: Status
    provider: oneof
    values: [active, pending]
```

Both the struct tags and the YAML normalize to the same internal `Schema`, so
the generation engine never knows which front-end produced it.

## Pluggable sinks

Generation is decoupled from destination. In-memory and JSON ship now; DB / CSV
/ SQL adapters come later without touching the core.

```go
var rows faker.Rows
g.GenerateInto(schema, faker.MemorySink(&rows))   // (Phase 4)
g.GenerateInto(schema, faker.JSONSink(os.Stdout))
```

## Determinism

Each `Generator` owns its own random source — no package-level `rand`. Same seed
→ same stream, so output is snapshot-testable and reproducible.

## License

MIT © Alfredo Martínez
