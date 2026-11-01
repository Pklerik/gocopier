// Package main provides a bootstrap for go generate.
//
// Usage:
//
//	go run github.com/user/copier/bootstrap
//
// Or install:
//
//	go install github.com/user/copier/bootstrap@latest
package main

import (
	"fmt"
	"os"

	"github.com/user/copier/copier"
)

func main() {
	// Determine the directory to scan (current working directory)
	dir, err := os.Getwd()
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error getting working directory: %v\n", err)
		os.Exit(1)
	}

	// Default configuration
	cfg := copier.Config{
		GenerateTests: false,
		OutputDir:     "",
		OutputPackage: "clone",
		ExcludeFields: nil,
	}

	// Scan the current directory
	files, err := copier.Generate(dir, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}

	if len(files) == 0 {
		fmt.Println("No structs marked with // +copier:generate found.")
		return
	}

	for _, f := range files {
		fmt.Println("Generated:", f.Name)
	}
}
