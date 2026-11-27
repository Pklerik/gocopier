# Spec Delta

## Purpose

Defines the supported Go library entry point for invoking gocopier generation from downstream modules.

## ADDED Requirements

### Requirement: Public generator package
The system SHALL provide the generator library at `github.com/Pklerik/gocopier` as package `gocopier`.

#### Scenario: Downstream package imports the library
- **WHEN** a Go package imports `github.com/Pklerik/gocopier`
- **THEN** it can refer to the public `gocopier` package

### Requirement: Error-only generation API
The system SHALL expose `Config` and `Generate(dir string, cfg Config) error` as the supported generation API without exposing generated-file result types.

#### Scenario: Caller invokes generation
- **WHEN** a caller invokes `gocopier.Generate` with a source directory and configuration
- **THEN** generation writes its output as configured and returns nil on success

#### Scenario: Generation fails
- **WHEN** scanning, generation, or writing output fails
- **THEN** `Generate` returns the encountered error to the caller
