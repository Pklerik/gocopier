# Spec Delta

## Purpose

Compile-time code generator for deep-copying Go structs. Marks structs with `// +copier:generate`, generates standalone `CopyXxx` functions with field-level deep copy semantics. Validates uncopyable types at generation time.

## ADDED Requirements

### Requirement: Generated code uses standalone functions, not methods

The system SHALL generate `CopyXxx` as a standalone function (`func CopyXxx(ctx context.Context, src *Xxx) (*Xxx, error)`) rather than a method on the struct (`func (s *Xxx) Copy(ctx) (*Xxx, error)`).

#### Scenario: Copy function signature

- **WHEN** a struct `User` is marked with `// +copier:generate`
- **THEN** the generated file contains `func CopyUser(ctx context.Context, src *User) (*User, error)` with no receiver

#### Scenario: No Validate method in generated code

- **WHEN** a struct is marked with `// +copier:generate`
- **THEN** no `Validate()` method is generated on the struct

### Requirement: Validation at generation time

The system SHALL validate struct fields at generation time (during code generation), rejecting or excluding uncopyable types. No runtime validation is generated.

#### Scenario: Uncopyable types detected at generation

- **WHEN** a struct contains a `chan`, `func`, `unsafe.Pointer`, or `sync.Mutex` field
- **THEN** the generator excludes that field from the generated copy function or skips the struct entirely

#### Scenario: Nil pointer handling in generated function

- **WHEN** `CopyXxx(ctx, nil)` is called
- **THEN** the function returns `nil, nil` without panicking

### Requirement: Deep copy semantics per field type

The system SHALL generate copy logic that follows these rules for each field type:

#### Scenario: Scalar fields copied by value

- **WHEN** a field is a scalar type (`string`, `int`, `bool`, `float64`, etc.)
- **THEN** the generated code assigns by value: `dst.Field = src.Field`

#### Scenario: Pointer fields allocate new value

- **WHEN** a field is a pointer type (`*Address`)
- **THEN** the generated code dereferences and allocates: `valCopy := *src.Field; dst.Field = &valCopy`
- **AND** if `src.Field` is nil, `dst.Field` is nil

#### Scenario: Slice fields use make+copy

- **WHEN** a field is a slice (`[]string`)
- **THEN** the generated code creates a new slice and copies: `make([]string, len(src.Field))` + `copy()`
- **AND** if `src.Field` is nil, `dst.Field` is nil

#### Scenario: Map fields use make+range

- **WHEN** a field is a map (`map[string]string`)
- **THEN** the generated code creates a new map and copies entries via range
- **AND** if `src.Field` is nil, `dst.Field` is nil

#### Scenario: Array fields copied by value

- **WHEN** a field is an array (`[3]string`)
- **THEN** the generated code assigns by value: `dst.Field = src.Field`

### Requirement: Helper functions for complex field types

The system SHALL generate inline helper functions for complex field types (slices, maps, arrays) within each generated `_copier.go` file. No shared helper file is produced.

#### Scenario: Slice helper generated inline

- **WHEN** a struct has a slice field (`[]string`)
- **THEN** a helper `copyStringSlice(src []string) []string` is generated in the same file

#### Scenario: Map helper generated inline

- **WHEN** a struct has a map field (`map[string]string`)
- **THEN** a helper `copyStringMap(src map[string]string) map[string]string` is generated in the same file

#### Scenario: No shared copier_helpers.go file

- **WHEN** `Generate()` is called with multiple structs
- **THEN** no `copier_helpers.go` (or similar shared file) is produced; all helpers are inline

### Requirement: Public API surface

The system SHALL generate exactly one public function per marked struct: `CopyXxx(ctx, src)`. All other generated helpers are unexported (`copyXxx...`).

#### Scenario: Only CopyXxx is public

- **WHEN** a struct `User` is marked
- **THEN** `CopyUser` is the only exported function; `copyStringSlice`, `copyAddressPtr`, etc. are unexported

#### Scenario: CopyXxx handles nil input

- **WHEN** `CopyXxx(ctx, nil)` is called
- **THEN** the function returns `nil, nil`

## REMOVED Requirements

### Requirement: Method-based Copy and Validate

**Reason**: Methods on generated structs create unidiomatic APIs, panic on nil receivers, and add unnecessary indirection through a thin wrapper function.

**Migration**: Replace all calls to `src.Copy(ctx)` with `CopyXxx(ctx, src)`. Remove any calls to `src.Validate()` — validation is now a compile-time concern only.
