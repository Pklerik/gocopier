# Tasks

## 1. Project Setup

- [x] 1.1 Initialize Go module and create package structure (copier/, cmd/copier/) and verify `go mod init` succeeds
- [x] 1.2 Define `Config` and `GeneratedFile` types in `copier.go` and verify package compiles

## 2. AST Analyzer

- [x] 2.1 Implement AST scanning to find `// +copier:generate` markers on struct declarations and verify with a test on a sample Go file
- [x] 2.2 Implement field type classification (scalar, pointer, slice, map, array, embedded struct, uncopyable) and verify classification of all types
- [x] 2.3 Implement anonymous embedded struct detection (field with `Names == nil` in AST) and verify with a test containing embedded structs
- [x] 2.4 Implement `ExcludeFields` filtering and verify excluded fields are omitted from analysis

## 3. Code Emitter

- [x] 3.1 Generate `Copy(ctx context.Context) (*T, error)` method for a marked struct with scalar fields and verify output contains correct value copies
- [x] 3.2 Generate pointer field copy logic (nil check + deep copy) and verify nil is preserved, non-nil is deep copied
- [x] 3.3 Generate slice field copy logic (nil check + make with cap + copy) and verify nil is preserved, non-nil is deep copied
- [x] 3.4 Generate map field copy logic (nil check + make + loop copy) and verify nil is preserved, non-nil is deep copied
- [x] 3.5 Generate array field copy logic (loop copy) and verify elements are copied
- [x] 3.6 Generate embedded struct copy logic (call Copy or inline) and verify anonymous embedded structs are handled
- [x] 3.7 Generate `Validate() error` method that checks for chan, func, unsafe.Pointer, sync.Mutex and returns combined errors
- [x] 3.8 Generate public helper functions `CopyXxx(ctx, src) (*Xxx, error)` for each struct and verify they are exported

## 4. Generate Function & CLI

- [x] 4.1 Implement `Generate(cfg Config) ([]GeneratedFile, error)` that orchestrates analyzer + emitter and verify it returns correct files
- [x] 4.2 Implement CLI entry point in `cmd/copier/main.go` that reads from stdin or file paths and verify `go run` invocation works
- [x] 4.3 Implement `go generate` bootstrap file (`copier.go` with `//go:build ignore`) and verify `go generate ./...` works on a test package

## 5. Test Generation

- [x] 5.1 Generate `_copier_test.go` with test cases for `Copy` (scalar, pointer, slice, map, embedded) when `Config.GenerateTests` is true and verify tests compile and pass
- [x] 5.2 Generate `_copier_test.go` with test cases for `Validate` (uncopyable types) and verify validation tests pass
- [x] 5.3 Ensure no test file is generated when `Config.GenerateTests` is false and verify test file is absent

## 6. Integration & Documentation

- [x] 6.1 Create end-to-end test: mark structs in a test package, run Generate, verify generated code compiles and runs correctly
- [x] 6.2 Add godoc comments to public API (`Generate`, `Config`, `GeneratedFile`) and verify `go doc` renders them
- [x] 6.3 Add `//go:generate` example comment in a test fixture and verify `go generate` produces correct output

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
