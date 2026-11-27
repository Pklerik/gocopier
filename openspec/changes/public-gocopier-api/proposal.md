# Proposal

## Why

The generator is currently exposed from a `copier` subpackage under a placeholder Go module path, while the repository is `Pklerik/gocopier`. This makes the import path and package structure inconsistent with the project identity and exposes implementation details as public API.

## What Changes

- **BREAKING**: Set the module path to `github.com/Pklerik/gocopier` and expose the library from the module root as package `gocopier`.
- Expose only `Config` and `Generate(dir, cfg) error` as the public generator API; keep generation internals and generated-file details internal.
- Move implementation packages under `internal/gocopier`.
- Rename the CLI command from `copier` to `gocopier` and update bootstrap, generation directives, imports, and usage references to the canonical module path.

## Capabilities

### New Capabilities

- `generator-api`: Public import path and supported API for invoking code generation.

### Modified Capabilities

None.

## Impact

- `go.mod`, root package, `internal/gocopier`, `cmd/gocopier`, and `bootstrap`.
- Existing imports of `github.com/user/copier/copier` and callers that depend on `GeneratedFile` must migrate.
- Generation behavior and emitted copier code remain unchanged.
