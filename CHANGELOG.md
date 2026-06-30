# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/) and the project adheres to
[Semantic Versioning](https://semver.org/).

## [Unreleased]

### Added
- Phase 1 skeleton: `Generator`, `New` with functional options
  (`WithSeed`, `WithLocale`, `WithRand`).
- `random` package: per-generator `Source`, no package-level rand;
  deterministic, concurrency-safe.
- Pluggable `Sink` interface with `MemorySink` and `JSONSink`.
- Internal `Schema` / `FieldSpec` model and error hierarchy.
- Package skeleton for registry, providers, locales, tags, fill, generator,
  unique.
- DESIGN.md, README.md.
