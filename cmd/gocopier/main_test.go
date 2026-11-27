package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestMainIntegration(t *testing.T) {
	// Build the gocopier binary
	copierBin, err := os.MkdirTemp("", "gocopier-bin-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(copierBin)

	binPath := filepath.Join(copierBin, "gocopier")
	buildCmd := exec.Command("go", "build", "-o", binPath, ".")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build gocopier: %s\n%s", err, string(out))
	}

	outputDir := filepath.Join(t.TempDir(), "clone")

	// Run gocopier
	cmd := exec.Command(binPath, "-o", outputDir, filepath.Join("..", "..", "testdata"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("gocopier failed: %s\n%s", err, string(out))
	}

	// Verify generated files exist
	expectedFiles := []string{
		"User_copier.go",
		"Address_copier.go",
		"Config_copier.go",
		"Item_copier.go",
		"Inner_copier.go",
		"WithChannel_copier.go",
		"LargeStruct_copier.go",
		"NestedStruct1Level_copier.go",
		"NestedStruct2Level_copier.go",
	}

	for _, f := range expectedFiles {
		path := filepath.Join(outputDir, f)
		if _, err := os.Stat(path); os.IsNotExist(err) {
			t.Errorf("expected generated file %s not found", f)
		}
	}

	// Verify each file has content
	for _, f := range expectedFiles {
		path := filepath.Join(outputDir, f)
		content, err := os.ReadFile(path)
		if err != nil {
			t.Errorf("failed to read %s: %v", f, err)
			continue
		}
		if len(content) == 0 {
			t.Errorf("file %s is empty", f)
		}
	}
}

func TestMainIntegrationWithTests(t *testing.T) {
	// Build the gocopier binary
	copierBin, err := os.MkdirTemp("", "gocopier-bin-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(copierBin)

	binPath := filepath.Join(copierBin, "gocopier")
	buildCmd := exec.Command("go", "build", "-o", binPath, ".")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build gocopier: %s\n%s", err, string(out))
	}

	// Create temp output directory
	outputDir := filepath.Join(t.TempDir(), "clone")

	// Run gocopier with -t flag
	cmd := exec.Command(binPath, "-o", outputDir, "-t", filepath.Join("..", "..", "testdata"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("gocopier failed: %s\n%s", err, string(out))
	}

	// Verify test file exists
	testPath := filepath.Join(outputDir, "copier_test.go")
	if _, err := os.Stat(testPath); os.IsNotExist(err) {
		t.Error("expected copier_test.go not found")
	}
}

func TestMainIntegrationWithExclude(t *testing.T) {
	// Build the gocopier binary
	copierBin, err := os.MkdirTemp("", "gocopier-bin-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(copierBin)

	binPath := filepath.Join(copierBin, "gocopier")
	buildCmd := exec.Command("go", "build", "-o", binPath, ".")
	if out, err := buildCmd.CombinedOutput(); err != nil {
		t.Fatalf("failed to build gocopier: %s\n%s", err, string(out))
	}

	// Create temp output directory
	outputDir := filepath.Join(t.TempDir(), "clone")

	// Run gocopier with -e flag to exclude Tags field
	cmd := exec.Command(binPath, "-o", outputDir, "-e", "Tags", filepath.Join("..", "..", "testdata"))
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("gocopier failed: %s\n%s", err, string(out))
	}

	// Verify Tags is not in any generated file
	UserPath := filepath.Join(outputDir, "User_copier.go")
	content, err := os.ReadFile(UserPath)
	if err != nil {
		t.Fatalf("failed to read User_copier.go: %v", err)
	}
	// Tags should not appear in generated code
	for _, substr := range []string{"Tags", "copyStringSlice"} {
		if containsLine(string(content), substr) {
			t.Errorf("excluded field %s should not appear in generated code", substr)
		}
	}
}

func containsLine(content, substr string) bool {
	for _, line := range splitLines(content) {
		if contains(line, substr) {
			return true
		}
	}
	return false
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	lines = append(lines, s[start:])
	return lines
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
