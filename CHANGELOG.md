# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/) and the project adheres to
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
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
