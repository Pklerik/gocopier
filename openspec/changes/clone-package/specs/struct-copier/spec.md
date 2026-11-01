# Spec Delta

## Purpose

Compile-time code generator for deep-copying Go structs. Generates `CopyXxx` functions in a separate output package with simple type references to the source package, enabling safe use of generated deep-copy functions from user code without circular import issues.

## ADDED Requirements

### Requirement: Generated code in default clone package

The system SHALL place all generated files in a `clone/` subdirectory (or `OutputDir` if set) as a separate `package clone` (or `OutputPackage` if set). Generated functions use simple type references to the source package.

#### Scenario: Default clone output

- **WHEN** `Generate()` is called without `OutputDir`
- **THEN** files are written to `./clone/`
- **AND** generated files declare `package clone`

#### Scenario: Custom output directory

- **WHEN** `Generate()` is called with `OutputDir` set
- **THEN** files are written to `OutputDir/`
- **AND** generated files declare `package <OutputPackage>` (defaults to `clone`)

### Requirement: Simple type references in generated code

The system SHALL generate simple type references (e.g. `*User`) for source package types. When the source package name matches the output package name, types are qualified with the source package's import path to avoid ambiguity.

#### Scenario: Simple type reference with different package names

- **WHEN** a struct `User` in package `testdata` is generated into `package clone`
- **THEN** the generated function signature is `func CopyUser(ctx context.Context, src *testdata.User) (*testdata.User, error)`
- **AND** the import block includes `import "github.com/user/copier/testdata"`

#### Scenario: Qualified type reference with same package names

- **WHEN** a struct `User` in package `clone` is generated into `package clone`
- **THEN** the generated code qualifies the type: `*clone.User` with import alias to disambiguate

#### Scenario: Simple struct instantiation

- **WHEN** `CopyUser` creates a destination struct
- **THEN** the instantiation uses the simple or qualified name as appropriate: `dst := &testdata.User{}`

### Requirement: Shared helper file

The system SHALL generate a single `copier_helpers.go` file containing all deduplicated helper functions for complex field types (slices, maps, arrays, pointers).

#### Scenario: Helpers file in output directory

- **WHEN** `Generate()` is called with multiple structs
- **THEN** a `copier_helpers.go` file is produced containing deduplicated helper functions

#### Scenario: Helper uses source type references

- **WHEN** a helper function references a source type (e.g. `*Address`)
- **THEN** the type is referenced using the source package's import: `func copyAddressPtr(src *testdata.Address) *testdata.Address`

### Requirement: Public API surface

The system SHALL generate exactly one public function per marked struct: `CopyXxx(ctx, src)`. All other generated helpers are unexported (`copyXxx...`).

#### Scenario: Only CopyXxx is public

- **WHEN** a struct `User` is marked
- **THEN** `CopyUser` is the only exported function; `copyStringSlice`, `copyAddressPtr`, etc. are unexported

#### Scenario: CopyXxx handles nil input

- **WHEN** `CopyXxx(ctx, nil)` is called
- **THEN** the function returns `nil, nil`
