# Design

## Context

See proposal.md - Why. The analyzer currently records field types as strings, and emission copies pointers by dereferencing once and slices/maps by copying only their immediate elements. Generated code is split across public `CopyXxx` functions and shared type helpers.

## Goals / Non-Goals

**Goals:**
- Discover nested struct types reachable through supported fields and generate private copy routines for them.
- Make public copy functions and collection helpers delegate to those routines where elements contain nested mutable data.
- Preserve existing value-copy behavior for scalar-only fields and preserve nil references.
- Validate generated code and runtime independence with nested mutation tests.

**Non-Goals:**
- Detecting or preserving cycles in input object graphs.
- Changing the public `CopyXxx(ctx, src)` API.
- Deep-copying external types whose internal fields are not available to the analyzer.

## Decisions

### Discover and emit a reachable type graph

Extend analysis to retain enough field-type structure to follow named struct types recursively from each marked struct. Emit one private copier per discovered struct type and reuse it from public entry points and nested field handling. This avoids duplicating recursive field logic in every slice, pointer, or map helper and allows unmarked nested structs to be copied without exporting additional API.

Alternatives considered:
- Keep generic shallow helpers: this preserves the current aliasing defect.
- Generate recursive statements inline at each field: this duplicates logic and complicates nested collections.
- Require every nested struct to carry the marker: this makes output incomplete for ordinary nested domain types.

### Copy mutable collections element by element

For slices, arrays, and map values whose elements contain nested mutable data, allocate a destination and recursively copy each element. Keep a direct copy path for scalar-only elements. Pointer fields should recursively copy their pointee when it is a discovered struct; otherwise retain the current value-copy behavior.

Alternatives considered:
- Always use Go's `copy` or assignment: efficient, but aliases nested references.
- Always recursively copy every value: unnecessary work for scalar-only types.

### Limit recursion to acyclic values

Do not add a runtime visited-object table in this change. Generated routines recurse through nested values, with the recursive isolation guarantee limited to acyclic inputs as stated in the spec.

Alternatives considered:
- Track object identity to preserve cycles: more complete, but adds state management and changes generated function internals beyond the current requirement.

## Risks / Trade-offs

- [Cyclic input may recurse indefinitely] → Keep cycle support explicitly out of scope and cover acyclic nested graphs in tests.
- [Type strings may not preserve enough syntax for recursive discovery] → Retain or derive structured AST type information during analysis rather than relying on string-prefix heuristics.
- [Private copier naming can collide with user or generated identifiers] → Use a consistent generator-specific private naming convention and test multiple related nested types.
