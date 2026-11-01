package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/user/copier/copier"
)

func main() {
	var (
		outputDir = flag.String("o", "./clone", "output directory")
		outputPkg = flag.String("p", "clone", "generated package name")
		tests     = flag.Bool("t", false, "generate test files")
		exclude   = flag.String("e", "", "comma-separated field names to exclude")
	)
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "Usage: copier [flags] <directory>")
		flag.PrintDefaults()
		os.Exit(1)
	}

	dir := flag.Arg(0)

	// Parse exclude fields
	var excludeFields []string
	if *exclude != "" {
		for _, f := range splitCSV(*exclude) {
			excludeFields = append(excludeFields, f)
		}
	}

	// Run generator
	cfg := copier.Config{
		GenerateTests: *tests,
		OutputDir:     *outputDir,
		OutputPackage: *outputPkg,
		ExcludeFields: excludeFields,
	}

	files, err := copier.Generate(dir, cfg)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error generating copier code: %v\n", err)
		os.Exit(1)
	}

	if len(files) == 0 {
		fmt.Println("No structs marked with // +copier:generate found.")
		return
	}

	fmt.Printf("Generated %d file(s):\n", len(files))
	for _, f := range files {
		fmt.Printf("  %s/%s\n", *outputDir, f.Name)
	}
}

func splitCSV(s string) []string {
	var result []string
	for _, v := range splitComma(s) {
		v = trimSpace(v)
		if v != "" {
			result = append(result, v)
		}
	}
	return result
}

func splitComma(s string) []string {
	var result []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == ',' {
			result = append(result, s[start:i])
			start = i + 1
		}
	}
	result = append(result, s[start:])
	return result
}

func trimSpace(s string) string {
	start := 0
	for start < len(s) && (s[start] == ' ' || s[start] == '\t') {
		start++
	}
	end := len(s)
	for end > start && (s[end-1] == ' ' || s[end-1] == '\t') {
		end--
	}
	return s[start:end]
}
