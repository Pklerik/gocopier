// Package gocopier provides a compile-time code generator for deep-copying
// Go structs with validation of uncopyable types.
package gocopier

import internal "github.com/Pklerik/gocopier/internal/gocopier"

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

// Generate scans dir for marked structs and writes generated copier code.
func Generate(dir string, cfg Config) error {
	_, err := internal.Generate(dir, internal.Config{
		GenerateTests: cfg.GenerateTests,
		OutputDir:     cfg.OutputDir,
		OutputPackage: cfg.OutputPackage,
		ExcludeFields: cfg.ExcludeFields,
	})
	return err
}
