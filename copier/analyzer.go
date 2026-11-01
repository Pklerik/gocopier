package copier

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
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
			imports := extractImports(file)
			marked := findMarkedStructs(fset, file)
			for _, ms := range marked {
				fi := classifyFields(ms.fields, cfg.ExcludeFields)
				if len(fi) > 0 {
					structs = append(structs, &StructInfo{
						Name:          ms.name,
						PackageName:   pkg.Name,
						Fields:        fi,
						Imports:       imports,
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

	imports := extractImports(f)
	var structs []*StructInfo
	for _, ms := range findMarkedStructs(fset, f) {
		fi := classifyFields(ms.fields, cfg.ExcludeFields)
		if len(fi) > 0 {
			structs = append(structs, &StructInfo{
				Name:          ms.name,
				PackageName:   f.Name.Name,
				Fields:        fi,
				Imports:       imports,
			})
		}
	}

	return structs, nil
}

type markedStruct struct {
	name  string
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
