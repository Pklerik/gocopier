# Proposal

## Why

Go developers need a reliable, compile-time code generator for deep-copying structs with validation. Manual deep-copy implementations are error-prone, repetitive, and hard to maintain across evolving type definitions.

## What Changes

- A Go package `copier` with a public `Generate(cfg Config)` function that scans source code for `// +copier:generate` markers and produces deep-copy + validation code
- Generated code includes:
  - `Copy(ctx context.Context) (*T, error)` method on each marked struct
  - `Validate() error` method that rejects uncopyable types (chan, func, unsafe.Pointer, sync.Mutex)
  - Public helper functions (`CopyXxx`, `copySlice`, `copyMap`, etc.) for each nested type
- A CLI entry point (`cmd/copier`) for `go generate` integration
- Optional test generation controlled by `Config.GenerateTests`
- Support for anonymous embedded structs
- Nil-preserving semantics: nil pointers, slices, and maps remain nil in the copy

## Capabilities

### New Capabilities

- `struct-copier`: Deep-copy generation for Go structs with compile-time validation of uncopyable types

### Modified Capabilities

<!-- None — this is a new capability -->

## Impact

- New package: `copier` (generator logic)
- New CLI: `cmd/copier` (invoked via `go generate`)
- Generated output: `_copier.go` files in the same package as source structs
- No runtime dependency for generated code — only `context` and `errors` from stdlib
