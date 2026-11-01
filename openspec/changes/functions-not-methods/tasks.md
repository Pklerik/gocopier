# Tasks

## 1. Remove Validate() from generated code

- [x] 1.1 Remove `generateValidate()` function from `copier/emitter.go` and its call from `GenerateCopierCodeNoHelpers()` — verify the function no longer appears in generated output
- [x] 1.2 Remove `import "fmt"` from generated code when no uncopyable fields exist (fmt was only imported for Validate) — verify generated files don't import fmt unnecessarily

## 2. Convert Copy() from method to standalone function

- [x] 2.1 Rewrite `generateCopyMethod()` in `copier/emitter.go` to produce `func CopyXxx(ctx context.Context, src *Xxx) (*Xxx, error)` instead of `func (s *Xxx) Copy(ctx) (*Xxx, error)` — use `src` as parameter name, `dst` as local, verify signature matches spec
- [x] 2.2 Rewrite `generateCopyHelper()` in `copier/emitter.go` to become the main entrypoint (rename logic from `generateCopyMethod`) — the wrapper and the method merge into one function; verify `CopyXxx` handles nil input and calls validation logic inline
- [x] 2.3 Update `generateFieldCopy()` in `copier/emitter.go` to use `src` instead of `s` as the receiver variable name — verify all field assignments use `src.Field` / `dst.Field`

## 3. Remove shared helper file generation

- [x] 3.1 Remove shared helper file generation block from `copier/generate.go` (lines 32-91: the `allHelpers` collection and the `copier_helpers.go` write) — verify no `_copier_helpers.go` or similar file is produced
- [x] 3.2 Remove `generateSharedHelper()` from `copier/emitter.go` — no longer needed, helpers are inline
- [x] 3.3 Remove `CopyError` type from `copier/copier.go` — no generated code references it anymore

## 4. Inline helpers in generated files

- [x] 4.1 Keep `generateFieldHelpers()` and `generateTypeHelper()` in `copier/emitter.go` but ensure they are called within each struct's generated file content (not in a shared file) — verify helpers like `copyStringSlice` appear in the same `_copier.go` file as the struct's `CopyXxx`
- [x] 4.2 Ensure helper functions are unexported (start with lowercase) and placed before the `CopyXxx` function in each generated file — verify generated code compiles

## 5. Update test generator

- [x] 5.1 Remove `generateValidateTests()` from `copier/test_generator.go` — no Validate method exists anymore
- [x] 5.2 Update `generateCopyTests()` to call `CopyXxx(ctx, src)` directly instead of `src.Validate()` — verify tests use the new function signature

## 6. Update existing tests

- [x] 6.1 Update `copier/copier_test.go`: change assertions that check for `func (s *User) Copy(` to `func CopyUser(` — verify `TestCopyHelperNil`, `TestPublicHelperGenerated`, and all other Copy-related tests pass
- [x] 6.2 Update `copier/copier_test.go`: remove or update `TestValidateUncopyable` to test generation-time behavior instead of runtime — verify the test checks that uncopyable fields are excluded from generated code
- [x] 6.3 Update `copier/copier_test.go`: change `assert.Equal(t, 10, len(files))` in `TestGenerateEndToEnd` to the correct count (9 struct files + 1 test file = 10 when GenerateTests=true, 9 when false) — verify the count matches actual output
- [x] 6.4 Update `copier/copier_test.go`: remove references to `CopyError` type from `TestCopyError` — the type no longer exists in generated code

## 7. Clean up fixtures and integration tests

- [x] 7.1 Remove BUG/TODO comments from `testdata/fixtures.go` (lines 51-54) — verify file compiles
- [x] 6.5 Update `cmd/copier/main_test.go`: verify integration tests still pass with the new function-based output — check that generated files contain `func CopyXxx(` not `func (s *Xxx) Copy(`
- [x] 6.6 Update `cmd/copier/main_test.go` line 130: `containsLine(string(content), "copyStringSlice")` check — verify the helper is still generated inline

## 8. Verify and validate

- [x] 8.1 Run `go build ./...` to verify the library compiles — no errors
- [x] 8.2 Run `go test ./copier/...` to verify all unit tests pass — 18 tests minimum
- [x] 8.3 Run `go test ./cmd/copier/...` to verify integration tests pass — 3 tests
- [x] 8.4 Run `go generate ./testdata/...` and verify generated code compiles — `go build ./testdata/...` succeeds
