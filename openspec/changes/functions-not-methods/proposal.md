# Proposal

## Why

The generated copier code uses method receivers (`func (s *User) Copy(...)`) which creates several problems:

1. **Unidiomatic API** — Code-generated utilities in Go are typically standalone functions, not methods.
2. **Nil pointer issues** — Methods panic on nil receivers; standalone functions can handle nil inputs gracefully.
3. **Redundant wrapper** — The public `CopyUser(ctx, src)` function is a thin wrapper that just calls `src.Copy(ctx)`, adding unnecessary indirection.
4. **Unnecessary runtime validation** — `Validate()` is generated as a method, but validation of uncopyable types is already done at generation time. The generated code doesn't need runtime validation.

## What Changes

- **Remove `Validate()` method** from all generated structs. Validation of uncopyable types (chan, func, unsafe.Pointer, sync types) happens at generation time — structs with uncopyable fields are either skipped or those fields are excluded.
- **Convert `Copy()` from a method to a standalone function** — `func (s *User) Copy(ctx) (*User, error)` becomes `func CopyUser(ctx context.Context, src *User) (*User, error)`.
- **Remove the thin wrapper** — The existing `CopyUser` wrapper is replaced by the main function; no more double indirection.
- **Remove the shared `copier_helpers.go` file** — The `CopyError` type and helper functions (e.g., `copyStringSlice`, `copyNestedStruct1LevelPtr`) are no longer needed in a shared file. Helper functions for complex field types (slices, maps, arrays) remain inline in each generated `_copier.go` file.
- **BREAKING API change** — Callers using `src.Copy(ctx)` must switch to `CopyUser(ctx, src)`.

## Capabilities

### New Capabilities
- `struct-copier`: Compile-time code generator for deep-copying Go structs. Generates standalone `CopyXxx` functions with field-level deep copy semantics (scalars by value, pointers by new allocation, slices/maps/arrays with make+copy, nil preserved). Validates uncopyable types at generation time.

### Modified Capabilities
<!-- None — this is a new capability -->

## Impact

- **Affected code**: `copier/emitter.go` (remove `generateValidate`, rewrite `generateCopyMethod` and `generateCopyHelper`), `copier/generate.go` (remove shared helper file generation), `copier/copier.go` (remove `CopyError` type), `copier/test_generator.go` (remove validate tests), `copier/copier_test.go` (update all test assertions), `testdata/fixtures.go` (remove BUG/TODO comments).
- **API change**: `src.Copy(ctx)` → `CopyXxx(ctx, src)`. This is a breaking change for any generated code consumers.
- **No new dependencies**.
