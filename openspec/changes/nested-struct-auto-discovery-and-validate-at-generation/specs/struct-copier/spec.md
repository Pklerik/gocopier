# Spec Delta

## Purpose

Generates copier functions that recursively isolate nested mutable data in acyclic struct values. The capability ensures that mutating supported nested fields in a copy does not mutate the source.

## ADDED Requirements

### Requirement: Recursively copy nested mutable fields

For acyclic values, generated copy functions SHALL recursively copy supported nested structs, pointers, slices, arrays, and map values so mutable data reachable from the copy is independent of the source.

#### Scenario: Nested slices inside a slice of structs are independent

- **WHEN** a generated copier copies a struct whose slice contains structs with nested slices
- **THEN** mutating an element of a nested slice in the copied value does not change the corresponding source element

#### Scenario: Nested mutable fields behind pointers and maps are independent

- **WHEN** a generated copier copies a struct containing pointers or maps whose values contain nested mutable fields
- **THEN** mutating those nested fields in the copied value does not change the source value

#### Scenario: Nil nested references remain nil

- **WHEN** a generated copier copies an acyclic value containing nil pointers, slices, or maps
- **THEN** the corresponding references in the copy remain nil

### Requirement: Cyclic values remain outside recursive-copy support

The system SHALL limit recursive isolation guarantees to acyclic values and SHALL NOT add cycle detection or define copying behavior for cyclic object graphs.

#### Scenario: Cyclic input is outside the guarantee

- **WHEN** a value reachable from a generated copier contains a cycle
- **THEN** the system makes no recursive-copy guarantee for that input
