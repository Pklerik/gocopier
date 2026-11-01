# Design

## Context

The copier generates `_copier.go` files for structs marked with `// +copier:generate`. Currently it produces three things per struct:

```
User_copier.go:
  func (s *User) Validate() error           // method
  func (s *User) Copy(ctx) (*User, error)   // method
  func CopyUser(ctx, src) (*User, error)    // wrapper → calls s.Copy(ctx)

copier_helpers.go (shared):
  type CopyError struct { Errors []error }
  func copyStringSlice(...) ...
  func copyAddressPtr(...) ...
```

This has problems: the method receiver is unidiomatic for code-generated utilities, `Validate()` is redundant (generation-time validation already exists), and the wrapper adds indirection.

## Goals / Non-Goals

**Goals:**
- Convert `Copy()` to a standalone function `CopyXxx(ctx, src)`
- Remove `Validate()` — validation is a compile-time concern
- Remove shared `copier_helpers.go` — inline all helpers
- Keep all deep copy semantics unchanged

**Non-Goals:**
- Auto-discovery of nested structs (separate change)
- Runtime validation or cycle detection
- Performance optimization of generated code

## Decisions

### Decision 1: Standalone function, no receiver

**Choice:** `func CopyUser(ctx context.Context, src *User) (*User, error)`

**Rationale:**
- Idiomatic for code-generated utilities (e.g., `encoding/json.Marshal`, `fmt.Sprintf`)
- Handles nil `src` gracefully without panic
- Eliminates the thin wrapper — the function *is* the entrypoint

**Alternatives considered:**
- Keep method, remove wrapper — still unidiomatic, still panics on nil receiver
- Keep both — adds API surface, confusing for users

### Decision 2: Remove Validate() entirely

**Choice:** No `Validate()` method in generated code. Validation happens at generation time.

**Rationale:**
- The analyzer (`ScanPackage` → `classifyField`) already detects uncopyable types (chan, func, unsafe.Pointer, sync types)
- Generated `Copy()` already skips uncopyable fields
- Runtime validation adds no value — the problem is caught at generation time

**Alternatives considered:**
- Keep Validate() but make it a function — still redundant, adds dead code
- Keep Validate() as method — current approach, the problem we're fixing

### Decision 3: Inline helpers, no shared file

**Choice:** Each `_copier.go` file contains its own helper functions (`copyStringSlice`, `copyAddressPtr`, etc.).

**Rationale:**
- Simpler output — one file per struct, no cross-file dependencies
- No risk of duplicate function names across files (each file is self-contained)
- The shared file was only needed because helpers were generated per-struct and deduplicated; with standalone functions, deduplication is less critical

**Alternatives considered:**
- Keep shared helper file — current approach, adds complexity with `CopyError` type management
- Generate helpers only when needed per struct — inline is simpler, no dedup logic needed

### Decision 4: Remove CopyError type

**Choice:** Delete `CopyError` from `copier/copier.go` and from the shared helper file.

**Rationale:**
- `CopyError` was only used by `Validate()` to return multiple errors
- Without `Validate()`, there is no runtime error type needed
- Generation-time errors are reported to the caller of `Generate()` as `error`, not via a custom type in generated code

## Risks / Trade-offs

| Risk | Mitigation |
|------|-----------|
| Breaking change for generated code consumers | `CopyXxx(ctx, src)` is a drop-in replacement for `src.Copy(ctx)` — same signature minus receiver |
| Tests reference `Validate()` and `CopyError` | Update all test assertions to use `CopyXxx` directly; remove validate test generation |
| Duplicate helper functions across files | Acceptable — generated files are small, and helpers are simple. No dedup needed. |
| `CopyError` type still referenced in analyzer | Remove `CopyError` from `copier/copier.go` — nothing in generated code references it anymore |

## Migration Plan

No runtime migration needed — generated code is regenerated. Users who call `src.Copy(ctx)` update to `CopyUser(ctx, src)`. This is a one-time change per generated code consumer.
