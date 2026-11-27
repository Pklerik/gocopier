package gocopier_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Pklerik/gocopier"
)

func TestGeneratePublicAPI(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module example.com/source\n\ngo 1.26\n"), 0644); err != nil {
		t.Fatal(err)
	}
	source := "package source\n\n// +copier:generate\ntype User struct { Name string }\n"
	if err := os.WriteFile(filepath.Join(dir, "user.go"), []byte(source), 0644); err != nil {
		t.Fatal(err)
	}

	outputDir := filepath.Join(dir, "generated")
	if err := gocopier.Generate(dir, gocopier.Config{OutputDir: outputDir}); err != nil {
		t.Fatalf("Generate returned error: %v", err)
	}
	if _, err := os.Stat(filepath.Join(outputDir, "User_copier.go")); err != nil {
		t.Fatalf("expected generated file: %v", err)
	}
}

func TestGenerateReturnsError(t *testing.T) {
	err := gocopier.Generate(filepath.Join(t.TempDir(), "missing"), gocopier.Config{})
	if err == nil {
		t.Fatal("expected Generate to return an error for a missing source directory")
	}
}
