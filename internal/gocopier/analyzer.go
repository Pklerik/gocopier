package gocopier

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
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
		var declarations []markedStruct
		hasMarked := false
		for _, file := range pkg.Files {
			decls := findStructs(fset, file)
			for _, decl := range decls {
				if decl.marked {
					hasMarked = true
				}
				declarations = append(declarations, decl)
			}
		}
		if !hasMarked {
			continue
		}

		byName := make(map[string]*StructInfo, len(declarations))
		for _, decl := range declarations {
			if _, exists := byName[decl.name]; exists {
				continue
			}
			imports, err := sourceImports(decl.file, pkg.Name, dir)
			if err != nil {
				return nil, err
			}
			byName[decl.name] = &StructInfo{
				Name:        decl.name,
				PackageName: pkg.Name,
				Fields:      classifyFields(decl.fields, cfg.ExcludeFields),
				Imports:     imports,
			}
		}
		for _, decl := range declarations {
			if !decl.marked {
				continue
			}
			info := byName[decl.name]
			if len(info.Fields) == 0 {
				continue
			}
			info.NestedStructs = discoverNestedStructs(info, byName)
			structs = append(structs, info)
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

	declarations := findStructs(fset, f)
	var marked []markedStruct
	for _, decl := range declarations {
		if decl.marked {
			marked = append(marked, decl)
		}
	}
	if len(marked) == 0 {
		return nil, nil
	}
	imports, err := sourceImports(f, f.Name.Name, filepath.Dir(filePath))
	if err != nil {
		return nil, err
	}
	byName := make(map[string]*StructInfo, len(declarations))
	for _, decl := range declarations {
		byName[decl.name] = &StructInfo{
			Name:        decl.name,
			PackageName: f.Name.Name,
			Fields:      classifyFields(decl.fields, cfg.ExcludeFields),
			Imports:     imports,
		}
	}
	var structs []*StructInfo
	for _, ms := range marked {
		info := byName[ms.name]
		if len(info.Fields) > 0 {
			info.NestedStructs = discoverNestedStructs(info, byName)
			structs = append(structs, info)
		}
	}

	return structs, nil
}

type markedStruct struct {
	name   string
	fields []fieldEntry
	marked bool
	file   *ast.File
}

type fieldEntry struct {
	name       string
	typeName   string
	isEmbedded bool
	typeExpr   ast.Expr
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

// findStructs walks the AST and finds all struct declarations and their marker status.
func findStructs(fset *token.FileSet, file *ast.File) []markedStruct {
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
			_, hasMarker := commentMap[prevLine]
			st := ts.Type.(*ast.StructType)
			var fields []fieldEntry
			for _, field := range st.Fields.List {
				for _, name := range field.Names {
					fields = append(fields, fieldEntry{
						name:       name.Name,
						typeName:   typeToString(fset, field.Type),
						isEmbedded: false,
						typeExpr:   field.Type,
					})
				}
				if field.Names == nil {
					fields = append(fields, fieldEntry{
						name:       "",
						typeName:   typeToString(fset, field.Type),
						isEmbedded: true,
						typeExpr:   field.Type,
					})
				}
			}

			result = append(result, markedStruct{
				name:   ts.Name.Name,
				fields: fields,
				marked: hasMarker,
				file:   file,
			})
		}
	}

	return result
}

func discoverNestedStructs(root *StructInfo, byName map[string]*StructInfo) []*StructInfo {
	visited := map[string]bool{root.Name: true}
	var nested []*StructInfo
	var visit func(*StructInfo)
	visit = func(current *StructInfo) {
		names := make(map[string]bool)
		for _, field := range current.Fields {
			if field.IsUncopyable || field.typeExpr == nil {
				continue
			}
			collectNestedStructNames(field.typeExpr, byName, names)
		}
		ordered := make([]string, 0, len(names))
		for name := range names {
			if !visited[name] {
				ordered = append(ordered, name)
			}
		}
		sort.Strings(ordered)
		for _, name := range ordered {
			visited[name] = true
			child := byName[name]
			nested = append(nested, child)
			visit(child)
		}
	}
	visit(root)
	return nested
}

func collectNestedStructNames(expr ast.Expr, byName map[string]*StructInfo, names map[string]bool) {
	switch typ := expr.(type) {
	case *ast.Ident:
		if byName[typ.Name] != nil {
			names[typ.Name] = true
		}
	case *ast.StarExpr:
		collectNestedStructNames(typ.X, byName, names)
	case *ast.ArrayType:
		collectNestedStructNames(typ.Elt, byName, names)
	case *ast.MapType:
		collectNestedStructNames(typ.Value, byName, names)
	case *ast.ParenExpr:
		collectNestedStructNames(typ.X, byName, names)
	}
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
			fi.typeExpr = f.typeExpr
			result = append(result, fi)
		}
	}
	return result
}

// resolveImportPath computes the full import path of the scanned directory.
// It reads the module name from go.mod and combines it with the relative
// path from the module root to the scanned directory.
//
// Example: modulePath="github.com/Pklerik/gocopier", dir="testdata"
// → "github.com/Pklerik/gocopier/testdata"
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
