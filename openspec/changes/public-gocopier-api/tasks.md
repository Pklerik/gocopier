# Tasks

## 1. Move the generator implementation and module identity

- [x] 1.1 Move generator implementation and unit tests into `internal/gocopier`, update package declarations and module identity to `github.com/Pklerik/gocopier`, and verify `go test ./internal/gocopier/...` passes.

## 2. Add the public root API

- [x] 2.1 Add root package `gocopier` with the public `Config` and `Generate(dir string, cfg Config) error` facade, keeping result and analysis types internal; verify an external-package test can import the module root, call generation, and observe returned errors.

## 3. Migrate commands and consumers

- [x] 3.1 Rename `cmd/copier` to `cmd/gocopier`, preserve CLI file reporting through the internal engine, update bootstrap and generation directives to the new module path, and verify command/bootstrap integration tests and usage output.

## 4. Verify the migration

- [x] 4.1 Run `go test ./...` and `go build ./...`, validate the OpenSpec change strictly, and confirm no tracked Go source or user-facing documentation retains the placeholder module path or old CLI command name.
