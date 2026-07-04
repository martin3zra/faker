# faker

[![CI](https://github.com/martin3zra/faker/actions/workflows/ci.yml/badge.svg)](https://github.com/martin3zra/faker/actions/workflows/ci.yml)

A modern fake-data library for Go 1.25+ — generic-first, concurrency-safe,
deterministic, and extensible. Not a port of PHP Faker: this is what Faker would
look like if designed today for idiomatic Go.

> **Status: feature-complete (Phases 1–6).** Struct + YAML generation, cached
> reflection, the `fake:` tag parser, three front-ends, a uniqueness engine,
> constraints, 44 provider keys, test-data builders (traits/states/relations/
> persistence), and a codegen CLI are all in place. See [DESIGN.md](DESIGN.md)
> for the architecture.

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
g.UUID()          // "3f2504e0-4f89-41d3-9a0c-0305e82c3301"
g.CreditCard()    // "4539...": 16 digits, Luhn-valid
g.Company()       // "Globex LLC"
g.Price()         // 42.99
g.Date()          // time.Time within the last decade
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

Or the compact **camel** form (`LoadCamel`) — `field: <type/provider> <directives>`:

```yaml
model: customer
count: 100
props:
  - id: int between:1,1000000 unique
  - name: string unique
  - email: email unique
  - age: int between:18,25
  - status: oneof:active,pending
  - middle: name nullable:30
```

All three front-ends (struct tags, verbose YAML, compact camel) normalize to the
same internal `Schema`, so the generation engine never knows which produced it.

### Uniqueness

`unique` retries generation until the value is fresh, per field, failing with
`ErrUniqueExhausted` rather than looping forever:

```go
type User struct {
    ID    int    `fake:"between=1,1000000,unique"`
    Email string `fake:"email,unique"`
}
users, err := faker.Slice[User](g, 10_000) // all IDs and emails distinct
```

Share one scope across generators with `faker.WithUnique(tracker)`.

### Test-data builders

Fluent, type-safe factories with states and overrides (runtime, no codegen):

```go
var Active = builder.Trait[Customer](func(c *Customer) { c.Status = "active" })
func CreditLimit(n int) builder.Trait[Customer] {
    return func(c *Customer) { c.CreditLimit = n }
}

customer := builder.New[Customer](g).
    With(Active, CreditLimit(1000)).
    Build()

customers, _ := builder.New[Customer](g).With(Active).Count(100).Many()
```

Named states from a camel spec's `state:` list:

```yaml
model: invoice
state:
  - void
  - paid
  - overdue
```

```go
schema, _ := faker.LoadCamel(f)
inv := builder.FromSchema[Invoice](g, schema).State("paid").Build()
```

Relations — has-many (`Has`) and belongs-to / recycle (`For`), free functions
because Go methods cannot add type parameters:

```go
company := builder.New[Company](g).Build()

orders, _ := builder.Has(
    builder.For(builder.New[Order](g), "Company", company), // recycle one company
    "Items", builder.New[Item](g), 3,                       // 3 items each
).Count(10).Many()
```

`FromSchema` also overlays the spec's field directives onto the struct (YAML
wins over struct-tag defaults; states win over both).

Full relational seeding — auto-FK, pivot attach, and one atomic transaction:

```go
company := builder.New[Company](g).Build()

err := faker.WithTx(db, func(tx faker.Execer) error {
    users, err := builder.Emit(
        builder.For(builder.New[User](g), "CompanyID", company.ID).Count(3),
        faker.SQLSink(tx, "users"),
    )
    if err != nil {
        return err
    }
    ids := []any{users[0].ID, users[1].ID, users[2].ID}
    return faker.Attach(tx, "company_user",
        "company_id", company.ID, "user_id", ids, faker.Row{"role": "supervisor"})
})
```

`builder.Has(order, "Items", items, 3, builder.FK("ID", "OrderID"))` sets each
child's foreign key to the parent's key automatically.

Persist to a real database — `Emit` builds then writes rows to any `Sink`. The
`SQLSink` uses only stdlib `database/sql`, so it works with any driver (and the
core never imports an ORM):

```go
db, _ := sql.Open("sqlite", ":memory:")
accounts, _ := builder.Emit(
    builder.New[Account](g).With(Active).Count(1000),
    faker.SQLSink(db, "accounts"),           // or WithDialect(faker.Dollar) for Postgres
)
```

`ToRow` maps a struct to columns (`db:"col"` tag or snake_case; scalars only —
relations are persisted separately).

### Autoincrement primary keys

When a table assigns its own id (`INTEGER PRIMARY KEY AUTOINCREMENT`, MySQL
`AUTO_INCREMENT`), the real value doesn't exist until the row is inserted.
Skip the column with `db:"-"` and pass the field name to `Emit`; it reads the
id back through `IDWriter` (which `SQLSink` implements for drivers that
populate `sql.Result.LastInsertId` — SQLite, MySQL) and writes it onto the
built value before any dependent relation uses it:

```go
type LineItem struct {
    ID        int `fake:"-" db:"-"` // DB-assigned; kept out of the INSERT
    InvoiceID int `fake:"-" db:"invoice_id"`
}

items, err := builder.Emit(
    builder.For(builder.New[LineItem](g), "InvoiceID", invoice.ID).Count(3),
    faker.SQLSink(db, "line_items"),
    "ID", // write the real autoincrement id back onto this field
)
```

Omit the field name and `Emit` behaves exactly as before — the struct's own
value is left untouched.

Most Postgres drivers don't populate `LastInsertId` at all, so that path
doesn't work there. Use `WithReturning` instead: it appends `RETURNING
column` to the `INSERT` and reads the value back via `QueryRowContext`
(needs an Execer that also implements `Queryer` — `*sql.DB`/`*sql.Tx` both
do; `SQLSink`'s `Open` fails fast if not):

```go
sink := faker.SQLSink(db, "line_items",
    faker.WithDialect(faker.Dollar), // $1, $2, ... placeholders
    faker.WithReturning("id"),
)
items, err := builder.Emit(
    builder.For(builder.New[LineItem](g), "InvoiceID", invoice.ID).Count(3),
    sink,
    "ID",
)
```

`WithReturning` also works against SQLite (3.35+) and MariaDB, if you'd
rather standardize on one code path than branch on `LastInsertId` support.

## Use cases

Two runnable example modules cover realistic scenarios end to end:

- [`examples/invoice`](examples/invoice) — 36 table-driven fixture scenarios
  (single/multi line, taxes, discounts, currency, numbering, relations,
  validation-failure cases) built purely with `builder`, no database.
- [`examples/persist`](examples/persist) — the full DB story against a real
  in-memory SQLite database: `ToRow`, `Emit` + `MemorySink`, `Emit` +
  `SQLSink`, FK wiring via `For`, autoincrement PK write-back via both
  `LastInsertId` and `WithReturning`, and an atomic `WithTx` + `Attach` pivot
  seed (including rollback on error). It's its own Go module (own `go.mod`)
  so the SQLite driver never becomes a dependency of the core `faker` module.

Run either with `go test ./...` from inside the example directory.

## CLI

`cmd/faker` generates data and code from a compact camel spec:

```bash
faker gen     -f spec.yaml -n 100 -format json|csv|sql -table invoices
faker struct  -f spec.yaml -pkg models      # emit a Go struct
faker builder -f spec.yaml -pkg models      # emit a typed fluent builder + struct
```

The `builder` command produces the exact typed-method syntax — codegen sugar
over the runtime `builder` package:

```go
inv := models.NewInvoice(g).Paid().Amount(300).Build()
many, _ := models.NewInvoice(g).Overdue().Count(3).Many()
```

## Pluggable sinks

Generation is decoupled from destination via the `Sink` interface. Five ship in
the core; add your own (e.g. a playsql adapter) without touching it.

```go
var rows faker.Rows
g.GenerateInto(schema, faker.MemorySink(&rows))         // collect in memory
g.GenerateInto(schema, faker.JSONSink(os.Stdout))       // streamed JSON array
g.GenerateInto(schema, faker.CSVSink(os.Stdout))        // CSV with header
g.GenerateInto(schema, faker.SQLDumpSink(w, "users"))   // INSERT statements
g.GenerateInto(schema, faker.SQLSink(db, "users"))      // execute against a DB
```

## Determinism

Each `Generator` owns its own random source — no package-level `rand`. Same seed
→ same stream, so output is snapshot-testable and reproducible.

## License

MIT © Alfredo Martínez
