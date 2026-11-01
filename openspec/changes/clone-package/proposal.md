# Proposal

## Why

Generated copier files are currently placed in the same directory as the source structs, polluting the source namespace and making it impossible to use the generated deep-copy functions from user code without circular import issues. Generated `CopyXxx` functions are a cross-cutting concern, not part of the domain model.

## What Changes

- **Default clone output** — When `OutputDir` is not set, generated files go into `./clone/` as `package clone`. When `OutputDir` is set, files go into `outputDir/` as `package <outputPackage>` (defaults to `clone`).
- **Simple type references** — Generated code references source types by their simple name (e.g. `*User` instead of `*testdata.User`). No import aliases needed unless source and output packages share the same name.
- **Shared helpers** — A single `copier_helpers.go` file contains all deduplicated helper functions.
- **New `OutputPackage` config field** — Optional, defaults to `clone`. Controls the package name of generated code.
- **New `OutputDir` default** — When not set, defaults to `./clone` instead of the current directory.

## Capabilities

### New Capabilities
- `struct-copier`: Compile-time code generator for deep-copying Go structs. Generates `CopyXxx` functions in a separate output package with simple type references to the source package.

### Modified Capabilities
<!-- None — this is a new capability, not a modification of an existing one -->

## Impact

- **Affected code**: `copier/copier.go` (add `OutputPackage` to Config), `copier/analyzer.go` (simplified import path resolution), `copier/emitter.go` (generate `package <outputPackage>`, simple type refs), `copier/generate.go` (write to output dir, create dir if needed), `copier/test_generator.go` (simple refs in tests), `cmd/copier/main.go` (use OutputPackage from config), `bootstrap/main.go` (pass output package), `.gitignore` (exclude `clone/`)
- **API change**: `Config` gains `OutputPackage` field (optional, defaults to `clone`)
- **No new dependencies**
