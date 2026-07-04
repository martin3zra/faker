# faker — target package design

A modern fake-data library for Go 1.25+. Not a port of PHP Faker — this is
what Faker would look like if designed today for idiomatic, generic-first,
concurrency-safe Go.

This document is the **target**. It is written before the code so the public
API, the data model, and the extension points are agreed up front. Code lands
phase by phase (see [Phases](#phases)); each phase leaves the repo releasable.

---

## 1. Goals (non-negotiable)

| Property            | How it is achieved                                            |
| ------------------- | ------------------------------------------------------------ |
| Generic-first       | `Struct[T]`, `Slice[T]`, `Map[K,V]` — reflection only inside |
| Idiomatic           | Std-lib naming, functional options, small packages           |
| Fast                | Cached metadata, reusable buffers, `sync.Pool`, no pkg `rand`  |
| Thread-safe         | Immutable config; each `Generator` owns its random source    |
| Extensible          | Provider registry + tag-directive registry, both pluggable   |
| Deterministic       | Seeded per-generator source; same seed → same stream         |
| Framework-independent | Core has zero deps on DB/web frameworks                     |
| Zero codegen        | No `go:generate`; locale data is embedded JSON               |
| Minimal reflection  | Reflected struct metadata cached once per type               |

Zero global **mutable** state. Package-level helpers proxy a single default
generator created lazily; that generator is the only package-level value and is
itself concurrency-safe.

---

## 2. Module layout

```
faker/
  go.mod
  faker.go            // Generator, New, package-level proxies
  options.go          // functional options (immutable config)
  config.go           // internal immutable Config
  sink.go             // Sink interface + memory/json sinks (see §7)
  errors.go           // error hierarchy (see §8)
  schema.go           // Schema model + Generate(schema) -> rows (see §6)

  random/             // Source abstraction; no package-level rand
  registry/           // Provider + directive registries (thread-safe)
  providers/          // primitive + domain providers (person, internet, ...)
  locales/            // embedded JSON locale assets + loader, en fallback
  tags/               // struct-tag parser + directive contracts
  fill/               // recursive Fill engine (pointers/slices/maps/embeds)
  generator/          // struct-generation engine over cached metadata
  unique/             // uniqueness tracker (collision detect + retry)

  internal/           // metadata cache, buffer pools — not public API
  examples/           // runnable Example* functions
  cmd/faker/          // optional CLI (Phase 6): yaml -> json/csv/sql
  docs/  benchmark/  tests/
```

Every package compiles independently. No import cycles: dependency direction is
`faker → {generator, fill, tags, registry, random, unique, sink, schema}`,
and `generator/fill → {registry, tags, random, internal}`. Providers depend
only on `random` + `locales`. Nothing depends back on the root package.

---

## 3. Core type & construction

```go
type Generator struct { /* unexported; holds immutable config + own rand */ }

func New(opts ...Option) *Generator
```

Config is **immutable after construction**. Options are applied once in `New`;
the resulting `Generator` never mutates its config. Concurrency-safe for use by
many goroutines (the random source is internally synchronized or vended
per-call; see §5).

```go
g := faker.New()
g := faker.New(
    faker.WithSeed(42),
    faker.WithLocale("en"),
)
```

### Functional options

```go
WithSeed(seed int64)            // deterministic stream
WithLocale(tag string)          // "en","es","fr","pt","de","it","ja","zh"
WithRand(src random.Source)     // inject custom source (testing, crypto)
WithRegistry(r *registry.Registry) // swap provider/directive registry
WithUnique(u *unique.Tracker)   // share a uniqueness scope across calls
```

### Package-level proxies

```go
faker.Name()          // proxies a lazily-created default *Generator
faker.Seed(42)        // reseeds the default generator
```

The default generator is the **only** package-level value, guarded for safe
concurrent first-use. Library code under test should prefer an explicit
`New(...)`.

---

## 4. Two ways to describe data (the camel-mirror)

This is the headline feature. A user describes the shape of fake data either as
a **Go struct** or as **YAML**, and both flow through one internal model.

### 4a. Go struct + tags

```go
type Customer struct {
    ID        int     `fake:"-"`                 // skip
    Name      string  `fake:"name"`
    Email     string  `fake:"email,unique"`
    Age       int     `fake:"between=18,65"`
    Status    string  `fake:"oneof=active,pending"`
    Password  string  `fake:"password,len=32"`
    Country   string  `fake:"country"`
    Middle    *string `fake:"name,nullable=30"`  // 30% nil
}

c  := faker.Struct[Customer](g)      // one
cs := faker.Slice[Customer](g, 100)  // many
m  := faker.Map[int, Order](g, 100)  // keyed
var existing Customer; g.Fill(&existing)   // fill in place, recursive
```

> **Go constraint:** methods cannot have type parameters, so the ideal
> `g.Struct[Customer]()` does not compile. `Struct`/`Slice`/`Map` are therefore
> package-level generic functions that take the Generator. `Fill` needs no type
> parameter and stays a method. This is the only forced deviation from the
> original API sketch.

### 4b. YAML fake-spec (standalone)

```yaml
# customers.fake.yaml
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
  - name: Country
    provider: country
  - name: Middle
    provider: name
    nullable: 30
```

### 4c. camel compact spec (`LoadCamel`)

A terser, camel-flavored YAML. The entity name is a flexible top-level key
(`model`/`record`/`resource`/`type`/`builder`/`entity`); each prop is
`field: <type-or-provider> <directives>`, space-separated, directives using a
colon (`between:18,25`, `nullable:30`, `oneof:a,b`, `len:32`, bare `unique`):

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

Types (`string`/`int`/`float`/`bool`) and providers (`email`/`name`/`city`/…)
share the first-token slot. Internally this reuses the exact tag directive
grammar (space→comma, colon→equals) and produces the same `FieldSpec`, so it is
just another normalizer — no new engine code.

### Shared parser — the key design

```
Go struct  ─┐
YAML spec  ─┼─► []FieldSpec ──► Schema ──► generator.Engine ──► rows ──► Sink
camel YAML ─┘   (one model)
```

All three front-ends normalize to a single `[]FieldSpec`. The tag parser
(`tags/`) and the YAML decoder produce the **same** `FieldSpec` values, so the
generation engine never knows or cares where the spec came from. Adding a new
front-end = writing one normalizer; the engine and providers are untouched.

```go
// schema.go (shape sketch — finalized in Phase 3/4)
type FieldSpec struct {
    Name       string
    Provider   string            // registry key, e.g. "email"
    Directives map[string]any    // between, len, oneof, nullable, unique, ...
}
type Schema struct {
    Entity string
    Count  int
    Fields []FieldSpec
}
```

---

## 5. Random engine (`random/`)

No package-level `rand`. Each `Generator` owns a `random.Source`.

```go
type Source interface {
    Uint64() uint64
    // helpers (Intn, Float64, Shuffle, Pick) built on top, in random pkg
}
```

Default impl wraps `math/rand/v2` seeded from `WithSeed`. `WithRand` injects a
custom source (e.g. crypto, or a recording source for tests). Same seed →
identical stream, enabling deterministic snapshots. Concurrency: source access
is synchronized (mutex or per-goroutine vend) so a shared `Generator` is safe.

---

## 6. Schema-driven generation (`schema.go`)

```go
func (g *Generator) Generate(s Schema) (Rows, error)   // []map[string]any
func (g *Generator) GenerateInto(s Schema, dst Sink) error
func LoadSpec(r io.Reader) (Schema, error)             // YAML fake-spec
func LoadCamel(r io.Reader) (Schema, error)            // camel migration YAML
```

Generation is driven by cached metadata: a `Schema` (or a `T`) is analyzed once;
subsequent rows reuse the compiled plan (resolved providers + directive
closures), so the per-row hot path does no reflection and no map lookups.

---

## 7. Pluggable Sink (the "link with data later" answer)

Generation is decoupled from destination. Ship in-memory + JSON now; DB/CSV/SQL
adapters land later **without touching the core**.

```go
// sink.go
type Sink interface {
    Open(schema Schema) error
    Write(row Row) error      // Row = map[string]any (or typed, see note)
    Close() error
}

// shipped now
func MemorySink(dst *Rows) Sink
func JSONSink(w io.Writer) Sink

// later (Phase 6 / external adapters)
//   CSVSink, SQLSink (INSERT statements), PlaySQLSink (insert via your ORM)
```

`SQLSink` (Phase 5c) depends only on stdlib `database/sql` via a tiny `Execer`
interface, so the core imports no driver or ORM. A dedicated `PlaySQLSink` (using
playsql's model insert) can live in its own nested module later without changing
the core. Flow:

```go
rows := faker.Rows{}
g.GenerateInto(schema, faker.MemorySink(&rows))   // in memory
g.GenerateInto(schema, faker.JSONSink(os.Stdout)) // streamed JSON

db, _ := sql.Open("sqlite", ":memory:")
builder.Emit(userFactory.Count(100), faker.SQLSink(db, "users")) // real DB
```

---

## 8. Errors (`errors.go`)

Small hierarchy, sentinel-based, `errors.Is/As` friendly. No panics except for
programmer mistakes (e.g. `Struct[T]` where T is not a struct).

```go
var (
    ErrUnknownProvider  = errors.New("faker: unknown provider")
    ErrUnknownDirective = errors.New("faker: unknown directive")
    ErrUniqueExhausted  = errors.New("faker: unique retries exhausted")
    ErrInvalidSpec      = errors.New("faker: invalid spec")
    ErrUnsupportedType  = errors.New("faker: unsupported type")
)
type FieldError struct { Field string; Err error } // wraps, unwraps
```

---

## 9. Providers & registry (`registry/`, `providers/`)

```go
type Provider interface {
    Keys() []string                 // e.g. "name","first_name","last_name"
    Generate(key string, ctx Context) (any, error)
}
faker.RegisterProvider(person.Provider{})  // default registry
```

`Context` carries the `random.Source` and resolved locale data, plus `Pick`/
`Intn` helpers. Uniqueness is enforced one level up (in the engine, keyed by
field name) rather than inside providers, so providers stay stateless. Registry
is thread-safe (`sync.RWMutex`) and `Clone`d per Generator for immutability.

Directive parser is equally pluggable: new `fake:` directives register a
`Directive` without breaking existing tags.

---

## 10. Locales (`locales/`)

Embedded JSON (`//go:embed`), not hardcoded Go. Missing key → fall back to
`en`. Locales: en, es, fr, pt, de, it, ja, zh. Loader caches parsed locale data
per tag.

---

## 11. Unique (`unique/`)

```go
type Tracker struct{ /* per-key seen set, max retries */ }
```

Detect collision → retry generation → after N attempts return
`ErrUniqueExhausted`. Never loops forever. Scope is per-`Generator` by default;
`WithUnique` shares a scope across generators/fields.

---

## 12. Phases

> Iterative. Each phase: design → implement → test → benchmark → document →
> commit. Do not start a phase until the previous is complete & releasable.

- **Phase 1** ✅ — skeleton, config, `Generator`, random engine, options, sinks, tests, README.
- **Phase 2** ✅ — provider registry, primitive providers, locale loader, tests.
- **Phase 3** ✅ — struct generation, metadata cache, reflection engine, tags, recursive `Fill`, shared-parser `Schema` + YAML fake-spec, benchmarks.
- **Phase 4** ✅ — unique engine, constraint enforcement (`len`), custom providers/types, compact camel loader (`LoadCamel`), tests.
- **Phase 5** ✅ — domain providers (finance, commerce, company, content, datetime, identifier), builder package (traits/states/relations/persistence), tests.
- **Phase 6** ✅ — CLI `cmd/faker`: `gen` (json/csv/sql), `struct`, `builder` (typed codegen). `PlaySQLSink` adapter remains a future nested module.

---

## 13. Open questions (track here)

- `Row` typed vs `map[string]any` — start with map, add typed fast-path later.
- ~~camel migration YAML exact schema~~ — resolved: `LoadCamel` reads the compact
  camel spec (§4c), a first-class faker format, not a DB-migration file.
- `regexp` directive — parsed but not yet enforced (needs a regex-driven string
  generator); Phase 5 candidate.
- Locale data sourcing — curate per provider; en first, others fall back until populated.
- Provider hot-path plan (§6 "compiled plan") — currently resolved per call;
  pre-resolution/caching is a Phase 5+ perf optimization.
