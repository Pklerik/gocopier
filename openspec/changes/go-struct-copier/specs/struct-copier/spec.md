# Spec Delta

## Purpose

Provides a compile-time code generator that produces deep-copy and validation methods for Go structs marked with `// +copier:generate`.

## ADDED Requirements

### Requirement: Generate scans for markers and produces code

The system SHALL scan Go source files for `// +copier:generate` markers on struct declarations and produce a `_copier.go` file containing generated code for each marked struct.

#### Scenario: Marker detection on struct

- **WHEN** a Go file contains `// +copier:generate` followed by a struct declaration
- **THEN** the generator produces `Copy(ctx context.Context) (*T, error)` and `Validate() error` methods for that struct

#### Scenario: No marker means no generation

- **WHEN** a struct does not have `// +copier:generate` before it
- **THEN** the generator skips that struct and produces no code for it

### Requirement: Copy method performs deep copy

The generated `Copy(ctx context.Context) (*T, error)` method SHALL produce a new struct instance where:
- Scalar fields (int, string, bool, etc.) are copied by value
- Pointer fields are copied to a new pointer with a copied value (or nil if source is nil)
- Slice fields are copied to a new slice with the same length and elements (or nil if source is nil)
- Map fields are copied to a new map with the same keys and deep-copied values (or nil if source is nil)
- Array fields are copied to a new array with the same elements

#### Scenario: Scalar fields copied by value

- **WHEN** a struct has scalar fields (string, int, bool)
- **THEN** the copy contains identical values in those fields

#### Scenario: Nil pointer preserved

- **WHEN** a pointer field is nil in the source
- **THEN** the corresponding field in the copy is also nil

#### Scenario: Non-nil pointer deep copied

- **WHEN** a pointer field points to a value in the source
- **THEN** the copy contains a new pointer to a new value with identical content

#### Scenario: Nil slice preserved

- **WHEN** a slice field is nil in the source
- **THEN** the corresponding field in the copy is also nil

#### Scenario: Non-nil slice deep copied

- **WHEN** a slice field contains elements in the source
- **THEN** the copy contains a new slice with the same elements

### Requirement: Validate rejects uncopyable types

The generated `Validate() error` method SHALL return an error if any field has a type that cannot be safely copied. Uncopyable types include:
- `chan` (channel)
- `func` (function)
- `unsafe.Pointer`
- `sync.Mutex` and other sync primitives with internal state

#### Scenario: Function field causes validation error

- **WHEN** a struct has a field of type `func()`
- **THEN** `Validate()` returns an error containing "function type cannot be copied"

#### Scenario: Channel field causes validation error

- **WHEN** a struct has a field of type `chan int`
- **THEN** `Validate()` returns an error containing "channel type cannot be copied"

#### Scenario: All errors collected

- **WHEN** a struct has multiple uncopyable fields
- **THEN** `Validate()` returns a single error containing all individual field errors

### Requirement: Embedded struct support

The generator SHALL support anonymous embedded structs. The embedded struct's fields shall be copied via the embedded struct's own `Copy` method if available, or inline if not.

#### Scenario: Anonymous embedded struct copied

- **WHEN** a struct has an anonymous embedded field (e.g., `Base` with no field name)
- **THEN** the generated `Copy` method calls `CopyBase` or copies `Base` inline

#### Scenario: Embedded pointer struct handled

- **WHEN** an embedded field is a pointer to a struct
- **THEN** nil is preserved; non-nil is deep copied via the target's `Copy` method

### Requirement: Public helper functions generated

For each struct with `// +copier:generate`, the generator SHALL produce a public helper function `CopyXxx(ctx context.Context, src *Xxx) (*Xxx, error)` that performs the same deep copy as the method.

#### Scenario: Helper function callable independently

- **WHEN** a struct `User` is marked for generation
- **THEN** a public function `CopyUser(ctx context.Context, src *User) (*User, error)` is generated and callable from other packages

### Requirement: Config-driven test generation

The `Generate` function SHALL accept a `Config` struct with a `GenerateTests` boolean field. When `GenerateTests` is true, the generator SHALL also produce a `_copier_test.go` file with test cases for the generated code.

#### Scenario: Tests generated when enabled

- **WHEN** `Config.GenerateTests` is true
- **THEN** a `_copier_test.go` file is produced with tests for `Copy` and `Validate`

#### Scenario: Tests not generated when disabled

- **WHEN** `Config.GenerateTests` is false (default)
- **THEN** no test file is produced

### Requirement: Exclude fields configuration

The `Generate` function SHALL accept an `ExcludeFields` slice in `Config`. Fields matching any entry in `ExcludeFields` SHALL be skipped during code generation.

#### Scenario: Excluded field omitted from generated code

- **WHEN** a field name appears in `Config.ExcludeFields`
- **THEN** the generated `Copy` and `Validate` methods do not reference that field

### Requirement: go generate integration

The generator SHALL provide a CLI entry point installable via `go install` that can be invoked via `//go:generate` directives in Go source files.

#### Scenario: go generate invocation

- **WHEN** a source file contains `//go:generate go run github.com/user/copier/cmd/copier`
- **THEN** running `go generate ./...` produces the `_copier.go` files
