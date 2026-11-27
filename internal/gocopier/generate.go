package gocopier

import (
	"os"
	"path/filepath"
)

// Generate runs the code generator and returns produced files.
// It scans the given directory for structs marked with "// +copier:generate"
// and produces _copier.go files with CopyXxx functions and helper functions.
//
// Parameters:
//   - dir: the directory containing Go source files to scan
//   - cfg: configuration controlling generation behavior
//
// Returns:
//   - []GeneratedFile: the generated files (copied to disk if OutputDir is set)
//   - error: any error encountered during scanning or generation
func Generate(dir string, cfg Config) ([]GeneratedFile, error) {
	// Scan for marked structs
	structs, err := ScanPackage(dir, cfg)
	if err != nil {
		return nil, err
	}

	if len(structs) == 0 {
		return nil, nil
	}

	var files []GeneratedFile

	writeDir := cfg.OutputDir
	if writeDir == "" {
		writeDir = filepath.Join(".", "clone")
	}
	if err := os.MkdirAll(writeDir, 0755); err != nil {
		return nil, err
	}
	outputPackage := cfg.outputPackage()

	helperContent := generateRecursiveHelpers(structs, outputPackage)
	files = append(files, GeneratedFile{
		Name:    "copier_helpers.go",
		Content: helperContent,
	})
	outPath := filepath.Join(writeDir, "copier_helpers.go")
	if err := os.WriteFile(outPath, helperContent, 0644); err != nil {
		return nil, err
	}

	for _, si := range structs {
		content, err := generateCopierCodeNoHelpers(si, outputPackage)
		if err != nil {
			return nil, err
		}

		fileName := si.Name + "_copier.go"
		files = append(files, GeneratedFile{
			Name:    fileName,
			Content: content,
		})

		outPath := filepath.Join(writeDir, fileName)
		if err := os.WriteFile(outPath, content, 0644); err != nil {
			return nil, err
		}
	}

	// Generate test file if requested
	if cfg.GenerateTests {
		testContent, err := generateTestCode(structs, outputPackage)
		if err != nil {
			return nil, err
		}

		testFile := GeneratedFile{
			Name:    "copier_test.go",
			Content: testContent,
		}
		files = append(files, testFile)

		testPath := filepath.Join(writeDir, "copier_test.go")
		if err := os.WriteFile(testPath, testContent, 0644); err != nil {
			return nil, err
		}
	}

	return files, nil
}
