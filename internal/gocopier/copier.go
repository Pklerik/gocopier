// Package copier provides a compile-time code generator for deep-copying
// Go structs with validation of uncopyable types.
//
// Usage:
//
//	// +copier:generate
//	type User struct {
//	    Name  string
//	    Tags  []string
//	    Addr  *Address
//	}
//
// Run:
//
//	go generate ./...
package gocopier

import (
	"fmt"
	"go/ast"
	"strings"
)

// GeneratedFile represents a single file produced by Generate.

// GeneratedFile represents a single file produced by Generate.
type GeneratedFile struct {
	// Name is the filename (e.g. "user_copier.go").
	Name string
	// Content is the file content.
	Content []byte
}

// Config controls the behavior of Generate.
type Config struct {
	// GenerateTests controls whether test files (_copier_test.go) are produced.
	GenerateTests bool

	// OutputDir is the directory where generated files are written.
	// If empty, files are written to ./clone.
	OutputDir string

	// OutputPackage is the package name for generated files. If empty, it defaults to "clone".
	OutputPackage string

	// ExcludeFields is a list of field names to skip during generation.
	ExcludeFields []string
}

// StructInfo holds the analyzed information about a marked struct.
type StructInfo struct {
	// Name is the struct name (e.g. "User").
	Name string
	// PackageName is the Go package name.
	PackageName string
	// Fields is the list of fields to process.
	Fields []*FieldInfo
	// Imports maps package names to their import paths for types
	// referenced by this struct's fields (e.g. {"time": "time", "net/http": "net/http"}).
	// It also contains the source package's own import path, keyed by its package name.
	Imports map[string]string
	// NestedStructs contains local structs reachable through this struct's fields.
	NestedStructs []*StructInfo
}

func (cfg Config) outputPackage() string {
	if cfg.OutputPackage != "" {
		return cfg.OutputPackage
	}
	return "clone"
}

// FieldInfo holds information about a single struct field.
type FieldInfo struct {
	// Name is the field name (e.g. "Name"). Empty for anonymous embedded fields.
	Name string
	// TypeName is the full type string (e.g. "string", "*Address", "[]string").
	TypeName string
	// IsPointer is true if the field type is a pointer.
	IsPointer bool
	// IsSlice is true if the field type is a slice.
	IsSlice bool
	// IsMap is true if the field type is a map.
	IsMap bool
	// IsArray is true if the field type is an array.
	IsArray bool
	// IsEmbedded is true if this is an anonymous embedded field.
	IsEmbedded bool
	// IsUncopyable is true if the field type cannot be copied.
	IsUncopyable bool
	// UncopyableReason describes why the field cannot be copied.
	UncopyableReason string
	// UnderlyingTypeName is the base type name for pointer/slice/map types
	// (e.g. "Address" for "*Address", "string" for "[]string").
	UnderlyingTypeName string
	typeExpr           ast.Expr
}

// copyFunc generates a deep copy of a value of the given type.
// It returns the Go expression that performs the copy.
type copyFunc func(ctxVar, srcVar string) string

// classifyField determines the copy strategy for a field and returns its FieldInfo.
func classifyField(fieldName, typeName string, isEmbedded bool, excludeFields []string) *FieldInfo {
	// Check if field should be excluded
	for _, exc := range excludeFields {
		if exc == fieldName {
			return nil
		}
	}

	fi := &FieldInfo{
		Name:               fieldName,
		TypeName:           typeName,
		IsEmbedded:         isEmbedded,
		UnderlyingTypeName: typeName,
	}

	// Strip pointer prefix
	if len(typeName) > 0 && typeName[0] == '*' {
		fi.IsPointer = true
		fi.UnderlyingTypeName = typeName[1:]
		typeName = fi.UnderlyingTypeName
	}

	// Check for unsafe.Pointer
	if typeName == "unsafe.Pointer" {
		fi.IsUncopyable = true
		fi.UncopyableReason = fmt.Sprintf("%s: unsafe.Pointer cannot be copied", fieldName)
		return fi
	}

	// Check for chan (starts with "chan" or "<-")
	if strings.HasPrefix(typeName, "chan") || strings.HasPrefix(typeName, "<-") {
		fi.IsUncopyable = true
		fi.UncopyableReason = fmt.Sprintf("%s: channel type cannot be copied", fieldName)
		return fi
	}

	// Check for func (starts with "func")
	if strings.HasPrefix(typeName, "func") {
		fi.IsUncopyable = true
		fi.UncopyableReason = fmt.Sprintf("%s: function type cannot be copied", fieldName)
		return fi
	}

	// Check for sync primitives (simple heuristic: type name contains Mutex, RWMutex, WaitGroup, Cond, Once, SingleFlight)
	for _, syncType := range []string{"Mutex", "RWMutex", "WaitGroup", "Cond", "Once", "SingleFlight"} {
		if typeName == "sync."+syncType || typeName == syncType {
			fi.IsUncopyable = true
			fi.UncopyableReason = fmt.Sprintf("%s: sync.%s cannot be copied", fieldName, syncType)
			return fi
		}
	}

	// Check for slice: starts with []
	if len(typeName) >= 2 && typeName[:2] == "[]" {
		fi.IsSlice = true
		fi.UnderlyingTypeName = typeName[2:]
		return fi
	}

	// Check for map: starts with map[
	if len(typeName) >= 4 && typeName[:4] == "map[" {
		fi.IsMap = true
		// Extract value type: map[K]V -> V
		closeBrace := -1
		for i := 4; i < len(typeName); i++ {
			if typeName[i] == ']' {
				closeBrace = i
				break
			}
		}
		if closeBrace > 0 && closeBrace+1 < len(typeName) {
			fi.UnderlyingTypeName = typeName[closeBrace+1:]
		}
		return fi
	}

	// Check for array: starts with [ and contains ]
	if len(typeName) >= 2 && typeName[0] == '[' {
		fi.IsArray = true
		// Array type is like [4]string or [N]T
		// Underlying is the element type after ]
		closeBrace := -1
		for i := 1; i < len(typeName); i++ {
			if typeName[i] == ']' {
				closeBrace = i
				break
			}
		}
		if closeBrace > 0 {
			fi.UnderlyingTypeName = typeName[closeBrace+1:]
		}
		return fi
	}

	// Scalar or struct type
	return fi
}
