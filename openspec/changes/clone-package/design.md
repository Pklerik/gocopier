# Design

## Context

The copier generates `_copier.go` files for structs marked with `// +copier:generate`. Currently generated files are placed in the same directory as source files with the same package name. This pollutes the source namespace and makes generated deep-copy functions unusable from user code without circular imports.

## Goals / Non-Goals

**Goals:**
- Place generated files in `./clone/` (or `outputDir/` if set) as a separate package
- Reference source types by simple name — no import aliases needed
- When source and output package names collide, qualify types with source import path
- Deduplicate helper functions in a shared `copier_helpers.go`

**Non-Goals:**
- Changing deep copy semantics (already implemented)
- Runtime validation or cycle detection
- Performance optimization of generated code
- Auto-discovery of nested structs (separate change)

## Decisions

### Decision 1: Default output directory and package

**Choice:** Generated files go into `./clone/` (or `outputDir/` if set) as `package clone` (or `outputPackage` if set).

**Rationale:**
- Generated deep-copy functions are a cross-cutting concern, not part of the domain
- Simple type references (`*User`) are clean and idiomatic
- No import aliases needed — the output package is separate, so Go resolves types by name
- When source and output packages share the same name (e.g. both `testdata`), qualify with source import path to avoid ambiguity

```
source/                          clone/
fixtures.go (package             User_copier.go (package clone)
         testdata)                import "github.com/user/copier/testdata"
main.go                          func CopyUser(ctx, src *testdata.User)
    imports clone                  (*testdata.User, error) {
```

**Alternatives considered:**
- Same package, same directory — current approach, pollutes namespace
- Fixed `clone/` directory with import alias — unnecessary complexity when simple names work

### Decision 2: Simple type references with collision handling

**Choice:** Reference source types by simple name. Only qualify with source import path when source and output package names are the same.

**Rationale:**
- Simple names (`*User`) are clean and readable
- When packages have different names, Go resolves types unambiguously
- When packages share the same name, qualification (`*testdata.User`) disambiguates

```go
// Different package names (most common case)
// clone/User_copier.go — package clone
import "github.com/user/copier/testdata"

func CopyUser(ctx context.Context, src *testdata.User) (*testdata.User, error) {
    dst := &testdata.User{}
    dst.Name = src.Name
    // ...
}

// Same package names (rare — collision case)
// Same import, but types are qualified to distinguish source from output
```

**Alternatives considered:**
- Always use qualified names — verbose, unnecessary in most cases
- Always use simple names — breaks when source and output packages share the same name

### Decision 3: Shared helpers

**Choice:** A single `copier_helpers.go` file contains all helper functions.

**Rationale:**
- Deduplication is critical: without a shared file, the same helper would be declared multiple times
- Simpler for consumers: one import path to call all `CopyXxx` functions

```go
// clone/copier_helpers.go — package clone
import "github.com/user/copier/testdata"

func copyAddressPtr(src *testdata.Address) *testdata.Address {
    if src == nil { return nil }
    d := *src
    return &d
}
```

### Decision 4: Output directory logic

**Choice:** Directory and package are determined by config:
- `OutputDir` not set → `./clone/`
- `OutputDir` set → `outputDir/`
- `OutputPackage` not set → `clone`
- `OutputPackage` set → `outputPackage`

**Rationale:**
- Simple and predictable
- Defaults are sensible for the common case
- Users can customize both directory and package name independently

## Risks / Trade-offs

| Risk | Mitigation |
|------|-----------|
| Source and output packages share the same name | Qualify types with source import path to disambiguate |
| Helper functions need source type references | Helpers import the source package and use qualified names |
| Test generator needs source type references | Generated tests import the source package and use qualified names |
