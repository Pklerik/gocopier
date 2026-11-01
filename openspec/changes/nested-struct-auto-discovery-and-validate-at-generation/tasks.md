# Tasks

## 1. Nested type analysis

- [x] 1.1 Preserve structured field type information during analysis and discover reachable nested struct types through supported pointers, slices, arrays, and map values; add analyzer tests that assert each nested type is discovered once.
- [x] 1.2 Verify nested type discovery handles self-referential type declarations without duplicating generated copier routines; add analyzer and generation tests.

## 2. Recursive copy generation

- [x] 2.1 Generate private copy routines for discovered nested structs and delegate nested pointer fields to them; add runtime tests proving copied nested pointers do not share mutable child data and nil pointers stay nil.
- [x] 2.2 Update slice, array, and map-value copying to recursively copy nested struct elements; add a runtime regression test that mutates `NestedStruct2LevelSlice` through a copied `LargeStruct.NestedStruct1LevelSlice` and confirms the source is unchanged.

## 3. Generated package verification

- [x] 3.1 Verify generated code for marked and discovered unmarked nested structs compiles and exposes only the marked public `CopyXxx` functions; run the focused copier generation tests.
- [x] 3.2 Run `go test ./copier/...` and `go test ./cmd/copier/...` to verify recursive generation and CLI integration.
