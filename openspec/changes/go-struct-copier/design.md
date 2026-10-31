# Design

## Context

The project is a fresh Go module at `/Users/pavelbudkov/dev/copier` with no existing code. The goal is to build a compile-time code generator for deep-copying Go structs.

## Goals / Non-Goals

**Goals:**
- Generate `Copy(ctx)` and `Validate()` methods for structs marked with `// +copier:generate`
- Support scalar, pointer, slice, map, array, and embedded struct fields
- Reject uncopyable types (chan, func, unsafe.Pointer, sync primitives) in `Validate()`
- Provide public helper functions for each generated struct
- Support `go generate` integration via CLI
- Optional test generation via `Config.GenerateTests`
- Nil-preserving semantics for pointers, slices, and maps

**Non-Goals:**
- Cycle detection and cycle-preserving copy (deferred to later)
- Reflection-based generic copier (this is AST-based, compile-time)
- Shallow copy mode (only deep copy)
- Copying interfaces with concrete type resolution at runtime
- Parallel/concurrent copy operations

## Decisions

### D1: AST-based code generation (not reflection)

**Decision:** Use `go/parser` and `go/ast` to scan source files and emit Go code. Not `reflect`.

**Rationale:**
- Compile-time code generation produces zero runtime overhead
- Generated code is type-safe and IDE-friendly (autocomplete, go-to-definition work)
- Reflection-based approaches require runtime type introspection and are slower

**Alternatives considered:**
- Reflection-based generic `Copy[T any]` — rejected: cannot generate methods on types, only functions; no compile-time validation
- Source transformation (modify AST in-place) — rejected: riskier, harder to test, harder to regenerate

### D2: Marker syntax `// +copier:generate`

**Decision:** Use a comment marker on the struct declaration line.

**Rationale:**
- Standard Go convention (matches `//go:generate`, `// +build`)
- No import or tag overhead
- Clear intent visible in source

**Alternatives considered:**
- Struct tag `copier:"generate"` — rejected: requires parsing tag strings, less visible
- Separate configuration file — rejected: scattered across repo, harder to maintain

### D3: Generated file naming `_copier.go`

**Decision:** Output files use the `_copier.go` suffix convention.

**Rationale:**
- Matches Go's `_test.go` convention for generated/auxiliary files
- `go build` includes them; they don't pollute package imports
- Easy to identify and regenerate

**Alternatives considered:**
- `*_generated.go` — rejected: less idiomatic
- Same filename as source — rejected: would overwrite user code

### D4: Public helper functions

**Decision:** Generate exported functions `CopyXxx(ctx, src) (*Xxx, error)` for each struct.

**Rationale:**
- Users can call `CopyUser(ctx, user)` without needing a method on the struct
- Enables copying from non-pointer sources or in contexts where the method receiver is unavailable
- Aligns with user's requirement: "helpers should be Public if possible"

**Alternatives considered:**
- Unexported helpers — rejected: user explicitly requested public
- Interface-based `Copier` — rejected: adds abstraction layer, not idiomatic for this use case

### D5: Nil-preserving semantics

**Decision:** nil pointers, slices, and maps remain nil in the copy.

**Rationale:**
- Matches Go's nil semantics; callers often check nil to distinguish "not set" from "empty"
- Avoids unnecessary allocations for unset fields
- Consistent with `json.Marshal`/`json.Unmarshal` behavior

**Alternatives considered:**
- Always allocate new zero-valued — rejected: breaks nil checks, wastes memory

### D6: Cycle handling — reject in Validate

**Decision:** `Validate()` returns an error if cyclical references are detected. Copy is not attempted.

**Rationale:**
- Simplest correct behavior for v1
- Users can handle cycles manually or wait for v2 with visited-map support
- Prevents infinite recursion at runtime

**Alternatives considered:**
- Break cycles in copy — rejected: silently changes graph structure, surprising
- Preserve cycles via visited map — rejected: requires ctx-passed state, more complex, deferred

### D7: Error collection in Validate

**Decision:** `Validate()` collects all errors and returns a combined error (e.g., `&CopyError{[]error{...}}`).

**Rationale:**
- Users see all problems at once, not one at a time
- Enables fixing multiple issues in a single edit cycle

## Risks / Trade-offs

| Risk | Mitigation |
|------|-----------|
| Generated code bloat for large packages | `_copier.go` is separate; users can selectively mark structs |
| Stale generated code if source changes | `go generate` is explicit; users run it when needed; CI can enforce it |
| Anonymous embedded structs have no field name in AST | Use type name as struct literal key; test with `go/parser` |
| Performance of AST scanning on large repos | Scanning is only done at generate time, not runtime; acceptable for v1 |
| Generated code conflicts with user code | Use `_copier.go` suffix; document that users should not edit generated files |

## Migration Plan

1. Install CLI: `go install github.com/user/copier/cmd/copier@latest`
2. Add `// +copier:generate` before structs to mark
3. Run `go generate ./...`
4. Commit generated `_copier.go` files alongside source
5. Re-run `go generate` after any struct changes

No migration path needed — this is a new tool, not a replacement.

## Open Questions

None — all design decisions from the exploration have been resolved.
