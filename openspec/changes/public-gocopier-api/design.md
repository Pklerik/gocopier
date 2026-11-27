# Design

## Context

See proposal.md for motivation. The current generator implementation and its public types live together in `copier/`; `cmd/copier` and `bootstrap` consume that package, and callers use the `github.com/user/copier` module path.

## Goals / Non-Goals

**Goals:**
- Keep the public library surface small while retaining current generator behavior and CLI reporting.
- Make the module and package identity match the repository.

**Non-Goals:**
- Change generated copier semantics, configuration options, or output layout.
- Preserve compatibility with the placeholder module path or expose generated-file details to library callers.

## Decisions

### Put the public facade at the module root

The root package is named `gocopier` and defines the public `Config` and `Generate(dir string, cfg Config) error`. This gives downstream users the repository's canonical import path without an extra `/copier` segment. A separate public `gocopier/` directory was considered, but rejected because the requested API belongs at the module root.

### Keep the generator engine under `internal/gocopier`

Move analysis, emission, generation, and implementation-only result types into `internal/gocopier`. The root facade translates its public configuration into the internal representation, invokes the engine, and returns only its error. The internal package does not import the root package, avoiding an import cycle.

`cmd/gocopier` and `bootstrap` may import the internal engine directly to preserve their current file-list reporting without adding `GeneratedFile` to the public API. External modules cannot import this internal package under Go's `internal` import rules.

### Treat the module and CLI rename as a breaking migration

Use `github.com/Pklerik/gocopier` in `go.mod`, imports, generation directives, and user-facing instructions. Rename `cmd/copier` and the executable/usage name to `gocopier`; keep the bootstrap entry point, updating its module path and documentation. No compatibility package is retained at the old import path.

## Risks / Trade-offs

- [Existing consumers use the placeholder module path or depend on `GeneratedFile`] → Document the new import path and error-only API as a breaking migration; compile an external-package API test against the root package.
- [Internal package moves disrupt generator tests or command reporting] → Move implementation tests with the engine and retain CLI integration tests for generated-file listing and no-marked-struct behavior.
- [Old module paths remain in fixtures or generation instructions] → Search all tracked Go sources and project documentation for the placeholder module and command names as part of validation.

## Migration Plan

1. Move the generator implementation and its tests under `internal/gocopier`.
2. Add the root `gocopier` facade and update module/import paths.
3. Rename the CLI package path and executable to `cmd/gocopier`; update bootstrap and generation directives.
4. Run repository tests and build checks; verify the public API from an external-package test.

Rollback is a source-level revert before release. After release, consumers that adopted the new import path must migrate back explicitly; the old placeholder path will not be maintained.
