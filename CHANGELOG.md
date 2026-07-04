# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/) and the project adheres to
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- CI: GitHub Actions workflow — gofmt, go vet, build, staticcheck, govulncheck,
  race tests with cross-package coverage, and a benchmarks job. CI badge added.
- Phase 5d relations: `builder.FK(parentKey, childField)` option for `Has`
  (children inherit the parent's key); `faker.Attach` (many-to-many pivot rows
  with attributes); `faker.WithTx` (atomic multi-table seeding over a
  transaction). Completes Laravel-CompanyFactory-style parity.
- Phase 6 CLI (`cmd/faker`): `gen` (json/csv/sql output), `struct` (emit a Go
  struct from a spec), and `builder` (emit a typed fluent builder — the exact
  `NewInvoice(g).Paid().Amount(300).Build()` syntax — plus the struct).
- `CSVSink` and `SQLDumpSink` (textual INSERT statements) added to the core.
- Phase 5 domain providers (44 keys total). New: `identifier` (uuid),
  `datetime` (date/datetime/time/unix), `finance` (currency/price/credit_card
  [Luhn-valid]/iban), `commerce` (product/department/barcode/color/hex_color),
  `company` (company/job_title/catch_phrase), `content`
  (animal/food/vehicle/sport/book/movie). `internet` gains ipv6/mac/password/
  user_agent; `person` gains phone. Typed accessors for all (`UUID`, `Price`,
  `CreditCard`, `Color`, `Company`, `Date`, ...). `random.Bytes`/`random.Digits`.
- Phase 5c: persistence. `faker.ToRow` (struct→Row: `db` tag or snake_case,
  scalars only, relations omitted), `faker.SQLSink` (INSERT via a stdlib
  `Execer` — `*sql.DB`/`*sql.Tx` — with Question/Dollar/At dialects, no driver
  dependency), and `builder.Emit` (build → rows → any Sink; returns built values).
- Phase 5b: schema→struct bridge `Generator.FillSchema` — overlays YAML field
  directives onto a typed struct (case-insensitive field match); `FromSchema`
  now honors field specs, not just states.
- builder relations: `Has(parent, field, sub, n)` (has-many) and
  `For(f, field, parent)` (belongs-to / recycle). Relations run last, per parent.

### Added
- Phase 5a: `builder` package — fluent, type-safe test-data factories.
  `Factory[T]` with `With` (Go traits), `DefineState`/`State` (named states),
  `Set` (overrides), `Count`/`One`/`Many`/`Build`. `Trait[T] = func(*T)`.
- `FromSchema[T]` wires camel `state:` declarations into convention states that
  set the model's status field.
- camel spec: `state:`/`states:` list parsed into `Schema.States`.
- Known limitation: `FromSchema` applies states only; YAML *field* directives are
  not yet overlaid onto the typed struct (base generation uses struct tags).
  Bridge planned for 5b.

### Added
- Phase 4: `unique` engine (per-scope collision detect + bounded retry +
  `ErrExhausted`), wired to the `unique` directive on both the struct and YAML
  paths; `WithUnique` to share a scope across Generators.
- `len` constraint enforcement on strings (truncate/pad to rune length).
- Compact camel spec loader `LoadCamel`: flexible entity key + inline
  `field: <type/provider> <directives>` props, reusing the tag grammar.
- Type-name providers in the schema path (`string`/`int`/`float`/`bool`).

### Fixed
- Provider/oneof/default directives on pointer fields (deref before applying).

### Added (earlier)
- Phase 3: reflection engine with `Struct[T]`, `Slice[T]`, `Map[K,V]`
  (package-level generic functions), and recursive `Fill` (pointers, slices,
  arrays, maps, embedded and nested structs, `time.Time`), with a depth guard
  for self-referential types.
- `tags` package: robust, extensible `fake:` tag parser (provider, between,
  min/max, len, nullable, oneof, default, unique, regexp; unknown keys kept in
  Extra).
- Cached per-type struct metadata in `internal` (analysis runs once).
- YAML fake-spec front-end: `LoadSpec`, `Generator.Generate`,
  `Generator.GenerateInto`, sharing one `Schema`/`FieldSpec` model with the
  struct path.
- Benchmarks for name, struct, fill, and schema generation.
- Phase 2: thread-safe provider `registry` with `Context` helpers, `Clone`,
  and override-on-reregister.
- Primitive providers: `person` (name/first/last), `internet`
  (email/username/url/domain/ipv4), `address` (city/country/street/zip),
  `lorem` (word/sentence/paragraph).
- `locales` loader: embedded JSON (en, es), per-key English fallback, caching.
- `WithRegistry` option, package-level `RegisterProvider`, and `Generator.Value`
  plus typed convenience accessors (`Name`, `Email`, `City`, ...).
- Phase 1 skeleton: `Generator`, `New` with functional options
  (`WithSeed`, `WithLocale`, `WithRand`).
- `random` package: per-generator `Source`, no package-level rand;
  deterministic, concurrency-safe.
- Pluggable `Sink` interface with `MemorySink` and `JSONSink`.
- Internal `Schema` / `FieldSpec` model and error hierarchy.
- Package skeleton for registry, providers, locales, tags, fill, generator,
  unique.
- DESIGN.md, README.md.
