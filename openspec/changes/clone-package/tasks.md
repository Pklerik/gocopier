# Tasks

## 1. Core types and config

- [x] 1.1 Add `OutputPackage` field to `Config` struct in `copier/copier.go` — defaults to `clone`, controls the package name of generated code
- [x] 1.2 Remove `ModulePath` and `OriginalPackagePath` from Config/StructInfo — not needed for simple type references

## 2. Simplified emitter

- [x] 2.1 Update `GenerateCopierCodeNoHelpers()` in `copier/emitter.go` — emit `package <OutputPackage>`, use simple type references (no import aliases)
- [x] 2.2 Update `generateCopyXxx()` in `copier/emitter.go` — use simple type names in signatures and instantiation
- [x] 2.3 Update `generateTypeHelper()` in `copier/emitter.go` — use simple type names in helper signatures
- [x] 2.4 Update `generateFieldCopy()` in `copier/emitter.go` — use simple type references in field assignments

## 3. Simplified generation

- [x] 3.1 Update `Generate()` in `copier/generate.go` — write to `outputDir/` (default `./clone/`), create dir if needed
- [x] 3.2 Generate shared `copier_helpers.go` in the output directory with simple type references
- [x] 3.3 Generate per-struct `_copier.go` files in the output directory

## 4. Test generator

- [x] 4.1 Update `generateTestCode()` in `copier/test_generator.go` — emit `package <OutputPackage>`, use simple type refs
- [x] 4.2 Update `generateCopyTests()` in `copier/test_generator.go` — use simple struct names in test code

## 5. CLI and bootstrap

- [x] 5.1 Update `cmd/copier/main.go` — use `OutputPackage` from config, default `OutputDir` to `./clone`
- [x] 5.2 Update `bootstrap/main.go` — pass `OutputPackage` config

## 6. Gitignore and cleanup

- [x] 6.1 Update `.gitignore` to exclude `clone/` directory alongside existing patterns
- [x] 6.2 Clean up `testdata/generated/` — remove old files, update review test to use new structure

## 7. Tests

- [x] 7.1 Update `copier/copier_test.go` — use `OutputPackage` config, expect `clone/` directory output
- [x] 7.2 Update `TestWriteGeneratedFilesForReview` — expect files in `testdata/generated/clone/`
- [x] 7.3 Update integration tests in `cmd/copier/main_test.go` — verify files exist in `clone/` subdirectory
- [x] 7.4 Add unit test for default `OutputDir` behavior — when not set, defaults to `./clone`
- [x] 7.5 Add unit test for default `OutputPackage` behavior — when not set, defaults to `clone`

## 8. Verification

- [x] 8.1 Run `go build ./...` to verify the library compiles — no errors
- [x] 8.2 Run `go test ./copier/...` to verify all unit tests pass
- [x] 8.3 Run `go test ./cmd/copier/...` to verify integration tests pass
- [x] 8.4 Run copier and verify `clone/` contains generated files with simple refs
- [x] 8.5 Run copier with `-o <dir>` and verify `<dir>/` contains generated files

## Workflow follow-up

- Archive the change after the project's review requirements are satisfied.
- Verify the archived result.
