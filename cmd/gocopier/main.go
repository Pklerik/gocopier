package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/Pklerik/gocopier/internal/gocopier"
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
		fmt.Fprintln(os.Stderr, "Usage: gocopier [flags] <directory>")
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
	cfg := gocopier.Config{
		GenerateTests: *tests,
		OutputDir:     *outputDir,
		OutputPackage: *outputPkg,
		ExcludeFields: excludeFields,
	}

	files, err := gocopier.Generate(dir, cfg)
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
	for _, v := range strings.Split(s, ",") {
		v = strings.TrimSpace(v)
		if v != "" {
			result = append(result, v)
		}
	}
	return result
}
