package copier

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

const markerComment = "+copier:generate"

// ScanPackage scans all .go files in the given directory and returns
// StructInfo for every struct marked with "// +copier:generate".
func ScanPackage(dir string, cfg Config) ([]*StructInfo, error) {
	fset := token.NewFileSet()

	// Filter out test and generated files
	filter := func(info os.FileInfo) bool {
		name := info.Name()
		return !strings.HasSuffix(name, "_test.go") && !strings.HasSuffix(name, "_copier.go")
	}

	pkgs, err := parser.ParseDir(fset, dir, filter, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	var structs []*StructInfo

	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			marked := findMarkedStructs(fset, file)
			if len(marked) == 0 {
				continue
			}
			imports, err := sourceImports(file, pkg.Name, dir)
			if err != nil {
				return nil, err
			}
			for _, ms := range marked {
				fi := classifyFields(ms.fields, cfg.ExcludeFields)
				if len(fi) > 0 {
					structs = append(structs, &StructInfo{
						Name:        ms.name,
						PackageName: pkg.Name,
						Fields:      fi,
						Imports:     imports,
					})
				}
			}
		}
	}

	return structs, nil
}

// ScanFile scans a single .go file and returns StructInfo for every
// struct marked with "// +copier:generate".
func ScanFile(filePath string, cfg Config) ([]*StructInfo, error) {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, filePath, nil, parser.ParseComments)
	if err != nil {
		return nil, err
	}

	marked := findMarkedStructs(fset, f)
	if len(marked) == 0 {
		return nil, nil
	}
	imports, err := sourceImports(f, f.Name.Name, filepath.Dir(filePath))
	if err != nil {
		return nil, err
	}
	var structs []*StructInfo
	for _, ms := range marked {
		fi := classifyFields(ms.fields, cfg.ExcludeFields)
		if len(fi) > 0 {
			structs = append(structs, &StructInfo{
				Name:        ms.name,
				PackageName: f.Name.Name,
				Fields:      fi,
				Imports:     imports,
			})
		}
	}

	return structs, nil
}

type markedStruct struct {
	name   string
	fields []fieldEntry
}

type fieldEntry struct {
	name       string
	typeName   string
	isEmbedded bool
}

// extractImports builds a map from package name to import path
// using the file's import specs. For example:
//
//	import "time"        → {"time": "time"}
//	import "net/http"    → {"http": "net/http"}
//	import pb "protobuf" → {"pb": "protobuf"}
func extractImports(f *ast.File) map[string]string {
	if len(f.Imports) == 0 {
		return nil
	}
	m := make(map[string]string, len(f.Imports))
	for _, imp := range f.Imports {
		path := strings.Trim(imp.Path.Value, `"`)
		var pkgName string
		if imp.Name != nil {
			// Explicit package name override (e.g., pb "protobuf")
			pkgName = imp.Name.Name
		} else {
			// Default: last segment of import path
			pkgName = path
			if idx := strings.LastIndex(path, "/"); idx >= 0 {
				pkgName = path[idx+1:]
			}
		}
		m[pkgName] = path
	}
	return m
}

func sourceImports(file *ast.File, packageName, dir string) (map[string]string, error) {
	imports := extractImports(file)
	importPath, err := resolveImportPath(dir)
	if err != nil {
		return nil, err
	}
	if imports == nil {
		imports = make(map[string]string)
	}
	imports[packageName] = importPath
	return imports, nil
}

// findMarkedStructs walks the AST and finds structs preceded by the marker comment.
func findMarkedStructs(fset *token.FileSet, file *ast.File) []markedStruct {
	var result []markedStruct

	// Build a map from comment position to comment text
	commentMap := make(map[int64]string)
	for _, cg := range file.Comments {
		for _, c := range cg.List {
			if strings.Contains(c.Text, markerComment) {
				// Store by line number of the comment
				commentMap[int64(fset.Position(c.Pos()).Line)] = c.Text
			}
		}
	}

	// Walk the file looking for type specs
	for _, decl := range file.Decls {
		gd, ok := decl.(*ast.GenDecl)
		if !ok || gd.Tok != token.TYPE {
			continue
		}

		for _, spec := range gd.Specs {
			ts, ok := spec.(*ast.TypeSpec)
			if !ok {
				continue
			}

			_, ok = ts.Type.(*ast.StructType)
			if !ok {
				continue
			}

			// Check if the previous line has the marker
			prevLine := int64(fset.Position(ts.Pos()).Line) - 1
			if _, hasMarker := commentMap[prevLine]; hasMarker {
				// Extract fields
				st := ts.Type.(*ast.StructType)
				var fields []fieldEntry
				for _, field := range st.Fields.List {
					for _, name := range field.Names {
						fields = append(fields, fieldEntry{
							name:       name.Name,
							typeName:   typeToString(fset, field.Type),
							isEmbedded: false,
						})
					}
					// Anonymous/embedded field
					if field.Names == nil {
						fields = append(fields, fieldEntry{
							name:       "",
							typeName:   typeToString(fset, field.Type),
							isEmbedded: true,
						})
					}
				}

				result = append(result, markedStruct{
					name:   ts.Name.Name,
					fields: fields,
				})
			}
		}
	}

	return result
}

// typeToString converts a Go AST expression to its string representation.
func typeToString(fset *token.FileSet, expr ast.Expr) string {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name
	case *ast.StarExpr:
		return "*" + typeToString(fset, t.X)
	case *ast.ArrayType:
		if t.Len != nil {
			// Array: [N]T
			lenStr := typeToString(fset, t.Len)
			return "[" + lenStr + "]" + typeToString(fset, t.Elt)
		}
		// Slice: []T
		return "[]" + typeToString(fset, t.Elt)
	case *ast.MapType:
		return "map[" + typeToString(fset, t.Key) + "]" + typeToString(fset, t.Value)
	case *ast.ChanType:
		switch t.Dir {
		case ast.SEND:
			return "<-" + typeToString(fset, t.Value)
		case ast.RECV:
			return typeToString(fset, t.Value) + "<-"
		default:
			return "chan " + typeToString(fset, t.Value)
		}
	case *ast.FuncType:
		return "func"
	case *ast.SelectorExpr:
		return typeToString(fset, t.X) + "." + t.Sel.Name
	case *ast.BasicLit:
		return t.Value
	default:
		return "unknown"
	}
}

// classifyFields classifies all fields, returning only those not excluded.
func classifyFields(fields []fieldEntry, excludeFields []string) []*FieldInfo {
	var result []*FieldInfo
	for _, f := range fields {
		fi := classifyField(f.name, f.typeName, f.isEmbedded, excludeFields)
		if fi != nil {
			result = append(result, fi)
		}
	}
	return result
}

// resolveImportPath computes the full import path of the scanned directory.
// It reads the module name from go.mod and combines it with the relative
// path from the module root to the scanned directory.
//
// Example: modulePath="github.com/user/copier", dir="testdata"
// → "github.com/user/copier/testdata"
func resolveImportPath(dir string) (string, error) {
	gomodDir := dir
	for {
		gomodPath := filepath.Join(gomodDir, "go.mod")
		if _, err := os.Stat(gomodPath); err == nil {
			// Read module name from go.mod
			data, err := os.ReadFile(gomodPath)
			if err != nil {
				return "", fmt.Errorf("read %s: %w", gomodPath, err)
			}
			for _, line := range strings.Split(string(data), "\n") {
				line = strings.TrimSpace(line)
				if strings.HasPrefix(line, "module ") {
					moduleName := strings.TrimSpace(strings.TrimPrefix(line, "module "))
					// Remove trailing comment if any
					if idx := strings.Index(moduleName, "//"); idx >= 0 {
						moduleName = moduleName[:idx]
					}
					moduleName = strings.TrimSpace(moduleName)

					// Compute relative path from module root to scanned dir
					rel, err := filepath.Rel(gomodDir, dir)
					if err != nil {
						return "", fmt.Errorf("resolve source import path: %w", err)
					}
					rel = filepath.ToSlash(rel)

					if rel == "." || rel == "" {
						return moduleName, nil
					}
					return moduleName + "/" + rel, nil
				}
			}
			return "", fmt.Errorf("%s does not declare a module path", gomodPath)
		} else if !os.IsNotExist(err) {
			return "", fmt.Errorf("inspect %s: %w", gomodPath, err)
		}

		parent := filepath.Dir(gomodDir)
		if parent == gomodDir {
			break
		}
		gomodDir = parent
	}

	return "", fmt.Errorf("no go.mod found for source directory %s", dir)
}
