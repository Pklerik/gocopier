# Proposal

## Why

Generated `CopyXxx` functions can still share nested mutable data with the source: slice helpers copy struct elements by value, while slices and pointers inside those structs retain their original backing data. This violates the generator's deep-copy contract and means mutating a copy can unexpectedly mutate the original.

## What Changes

- Recursively copy supported nested structs and their mutable fields for acyclic values, so mutations to copied slices, maps, and pointers do not affect the source.
- Add regression tests that exercise nested reference data through generated `CopyXxx` functions, including a slice of structs containing another slice.
- Discover and generate required copies for nested structs that are reachable from marked structs.
- Leave cyclic object graphs unsupported; cycle detection and topology preservation are out of scope.

## Capabilities

### New Capabilities

- `struct-copier`: Generate deep-copy functions that recursively isolate supported nested mutable data.

### Modified Capabilities

## Impact

- Affects type analysis and generated copy/helper code in `copier`.
- Adds generated-code behavior tests using nested fixture structs.
- No new dependencies or public API changes are expected.
