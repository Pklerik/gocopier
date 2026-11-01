package copier

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGenerateEndToEnd(t *testing.T) {
	// Create a temp directory
	tmpDir := t.TempDir()
	writeModuleFile(t, tmpDir, "github.com/user/copier/testdata")

	// Copy test fixtures to temp dir
	fixturePath := filepath.Join("..", "testdata", "fixtures.go")
	content, err := os.ReadFile(fixturePath)
	require.NoError(t, err)

	err = os.WriteFile(filepath.Join(tmpDir, "fixtures.go"), content, 0644)
	require.NoError(t, err)

	cfg := Config{
		GenerateTests: false,
		OutputDir:     filepath.Join(tmpDir, "clone"),
		OutputPackage: "clone",
		ExcludeFields: nil,
	}

	files, err := Generate(tmpDir, cfg)
	require.NoError(t, err)
	require.NotEmpty(t, files)

	// Verify files were generated (9 structs + 1 shared helpers file = 10)
	assert.Equal(t, 10, len(files))

	// Verify each file has content
	for _, f := range files {
		assert.NotEmpty(t, f.Content)
		assert.True(t, strings.Contains(f.Name, "copier"))
	}
	_, err = os.Stat(filepath.Join(tmpDir, "clone", "User_copier.go"))
	require.NoError(t, err)
}

func TestGenerateWithTests(t *testing.T) {
	tmpDir := t.TempDir()
	writeModuleFile(t, tmpDir, "github.com/user/copier/testdata")

	fixturePath := filepath.Join("..", "testdata", "fixtures.go")
	content, err := os.ReadFile(fixturePath)
	require.NoError(t, err)

	err = os.WriteFile(filepath.Join(tmpDir, "fixtures.go"), content, 0644)
	require.NoError(t, err)

	cfg := Config{
		GenerateTests: true,
		OutputDir:     filepath.Join(tmpDir, "clone"),
		OutputPackage: "clone",
	}

	files, err := Generate(tmpDir, cfg)
	require.NoError(t, err)

	// Should have copier files + test file
	var hasTest bool
	for _, f := range files {
		if f.Name == "copier_test.go" {
			hasTest = true
			break
		}
	}
	assert.True(t, hasTest, "expected copier_test.go to be generated")
}

func TestGenerateNoTests(t *testing.T) {
	tmpDir := t.TempDir()
	writeModuleFile(t, tmpDir, "github.com/user/copier/testdata")

	fixturePath := filepath.Join("..", "testdata", "fixtures.go")
	content, err := os.ReadFile(fixturePath)
	require.NoError(t, err)

	err = os.WriteFile(filepath.Join(tmpDir, "fixtures.go"), content, 0644)
	require.NoError(t, err)

	cfg := Config{
		GenerateTests: false,
		OutputDir:     filepath.Join(tmpDir, "clone"),
		OutputPackage: "clone",
	}

	files, err := Generate(tmpDir, cfg)
	require.NoError(t, err)

	var hasTest bool
	for _, f := range files {
		if f.Name == "copier_test.go" {
			hasTest = true
			break
		}
	}
	assert.False(t, hasTest, "expected no copier_test.go when GenerateTests is false")
}

func TestExcludeFields(t *testing.T) {
	tmpDir := t.TempDir()
	writeModuleFile(t, tmpDir, "github.com/user/copier/testdata")

	fixturePath := filepath.Join("..", "testdata", "fixtures.go")
	content, err := os.ReadFile(fixturePath)
	require.NoError(t, err)

	err = os.WriteFile(filepath.Join(tmpDir, "fixtures.go"), content, 0644)
	require.NoError(t, err)

	cfg := Config{
		OutputDir:     filepath.Join(tmpDir, "clone"),
		OutputPackage: "clone",
		ExcludeFields: []string{"Tags"},
	}

	files, err := Generate(tmpDir, cfg)
	require.NoError(t, err)

	// Verify Tags is not in any generated file
	for _, f := range files {
		assert.NotContains(t, string(f.Content), "Tags", "Tags field should be excluded")
	}
}

func TestGeneratedCodeCompiles(t *testing.T) {
	tmpDir := t.TempDir()
	writeModuleFile(t, tmpDir, "testdata")

	fixturePath := filepath.Join("..", "testdata", "fixtures.go")
	content, err := os.ReadFile(fixturePath)
	require.NoError(t, err)

	err = os.WriteFile(filepath.Join(tmpDir, "fixtures.go"), content, 0644)
	require.NoError(t, err)

	cfg := Config{
		OutputDir: filepath.Join(tmpDir, "clone"),
	}

	_, err = Generate(tmpDir, cfg)
	require.NoError(t, err)

	// Run go build to verify generated code compiles
	cmd := exec.Command("go", "build", "./...")
	cmd.Dir = tmpDir
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("generated code does not compile: %s\n%s", err, string(out))
	}
}

func TestScanFile(t *testing.T) {
	fixturePath := filepath.Join("..", "testdata", "fixtures.go")

	structs, err := ScanFile(fixturePath, Config{})
	require.NoError(t, err)
	require.Len(t, structs, 9)

	// Check User struct
	var userFound bool
	for _, si := range structs {
		if si.Name == "User" {
			userFound = true
			assert.Equal(t, "testdata", si.PackageName)
			assert.Len(t, si.Fields, 5) // Name, Email, Tags, Address, Callback
		}
	}
	assert.True(t, userFound, "expected User struct to be found")
}

func TestClassifyField(t *testing.T) {
	tests := []struct {
		name               string
		fieldName          string
		typeName           string
		isEmbedded         bool
		expectedIsPtr      bool
		expectedIsSlice    bool
		expectedIsMap      bool
		expectedIsArray    bool
		expectedUncopyable bool
	}{
		{"string field", "Name", "string", false, false, false, false, false, false},
		{"pointer field", "Addr", "*Address", false, true, false, false, false, false},
		{"slice field", "Tags", "[]string", false, false, true, false, false, false},
		{"map field", "Settings", "map[string]string", false, false, false, true, false, false},
		{"array field", "Tags", "[3]string", false, false, false, false, true, false},
		{"chan field", "Ch", "chan int", false, false, false, false, false, true},
		{"func field", "Cb", "func()", false, false, false, false, false, true},
		{"embedded field", "", "Base", true, false, false, false, false, false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fi := classifyField(tt.fieldName, tt.typeName, tt.isEmbedded, nil)
			assert.NotNil(t, fi)
			assert.Equal(t, tt.expectedIsPtr, fi.IsPointer)
			assert.Equal(t, tt.expectedIsSlice, fi.IsSlice)
			assert.Equal(t, tt.expectedIsMap, fi.IsMap)
			assert.Equal(t, tt.expectedIsArray, fi.IsArray)
			assert.Equal(t, tt.expectedUncopyable, fi.IsUncopyable)
		})
	}
}

func TestCopyHelperNil(t *testing.T) {
	si := &StructInfo{
		Name:        "User",
		PackageName: "test",
		Fields:      []*FieldInfo{},
	}

	content, err := GenerateCopierCode(si)
	require.NoError(t, err)
	// Verify the generated CopyUser function handles nil input
	assert.Contains(t, string(content), "func CopyUser(ctx context.Context, src *User) (*User, error)")
	assert.Contains(t, string(content), "if src == nil")
	assert.Contains(t, string(content), "return nil, nil")
}

func TestGenerateScalarFields(t *testing.T) {
	// Test that scalar fields are copied by value
	si := &StructInfo{
		Name:        "TestStruct",
		PackageName: "test",
		Fields: []*FieldInfo{
			{Name: "Name", TypeName: "string", IsPointer: false, IsSlice: false, IsMap: false, IsArray: false},
			{Name: "Age", TypeName: "int", IsPointer: false, IsSlice: false, IsMap: false, IsArray: false},
			{Name: "Active", TypeName: "bool", IsPointer: false, IsSlice: false, IsMap: false, IsArray: false},
		},
	}

	content, err := GenerateCopierCode(si)
	require.NoError(t, err)
	assert.Contains(t, string(content), "dst.Name = src.Name")
	assert.Contains(t, string(content), "dst.Age = src.Age")
	assert.Contains(t, string(content), "dst.Active = src.Active")
}

func TestCopyPointerFields(t *testing.T) {
	si := &StructInfo{
		Name:        "TestStruct",
		PackageName: "test",
		Fields: []*FieldInfo{
			{Name: "Addr", TypeName: "*Address", IsPointer: true, UnderlyingTypeName: "Address"},
		},
	}

	content, err := GenerateCopierCode(si)
	require.NoError(t, err)
	assert.Contains(t, string(content), "if src.Addr == nil")
	assert.Contains(t, string(content), "dst.Addr = &valCopy")
}

func TestCopySliceFields(t *testing.T) {
	si := &StructInfo{
		Name:        "TestStruct",
		PackageName: "test",
		Fields: []*FieldInfo{
			{Name: "Tags", TypeName: "[]string", IsSlice: true, UnderlyingTypeName: "string"},
		},
	}

	content, err := GenerateCopierCode(si)
	require.NoError(t, err)
	assert.Contains(t, string(content), "copyStringSlice(src.Tags)")
}

func TestCopyMapFields(t *testing.T) {
	si := &StructInfo{
		Name:        "TestStruct",
		PackageName: "test",
		Fields: []*FieldInfo{
			{Name: "Settings", TypeName: "map[string]string", IsMap: true, UnderlyingTypeName: "string"},
		},
	}

	content, err := GenerateCopierCode(si)
	require.NoError(t, err)
	assert.Contains(t, string(content), "copyStringMap(src.Settings)")
}

func TestUncopyableFieldsExcluded(t *testing.T) {
	// Test that uncopyable fields are excluded from generated code
	si := &StructInfo{
		Name:        "TestStruct",
		PackageName: "test",
		Fields: []*FieldInfo{
			{Name: "Ch", TypeName: "chan int", IsUncopyable: true, UncopyableReason: "Ch: channel type cannot be copied"},
			{Name: "Cb", TypeName: "func()", IsUncopyable: true, UncopyableReason: "Cb: function type cannot be copied"},
			{Name: "Name", TypeName: "string"},
		},
	}

	content, err := GenerateCopierCode(si)
	require.NoError(t, err)
	// Uncopyable fields should not appear in the generated copy logic
	assert.NotContains(t, string(content), "src.Ch")
	assert.NotContains(t, string(content), "src.Cb")
	// But copyable fields should be present
	assert.Contains(t, string(content), "dst.Name = src.Name")
}

func TestPublicHelperGenerated(t *testing.T) {
	si := &StructInfo{
		Name:        "User",
		PackageName: "test",
		Fields:      []*FieldInfo{},
	}

	content, err := GenerateCopierCode(si)
	require.NoError(t, err)
	assert.Contains(t, string(content), "func CopyUser(ctx context.Context, src *User) (*User, error)")
}

func TestLargeStructNestedPointer(t *testing.T) {
	si := &StructInfo{
		Name:        "LargeStruct",
		PackageName: "testdata",
		Fields: []*FieldInfo{
			{Name: "NestedStruct1Level", TypeName: "*NestedStruct1Level", IsPointer: true, UnderlyingTypeName: "NestedStruct1Level"},
			{Name: "NestedStruct1LevelSlice", TypeName: "[]NestedStruct1Level", IsSlice: true, UnderlyingTypeName: "NestedStruct1Level"},
		},
	}

	content, err := GenerateCopierCode(si)
	require.NoError(t, err)
	assert.Contains(t, string(content), "if src.NestedStruct1Level == nil")
	assert.Contains(t, string(content), "dst.NestedStruct1Level = &valCopy")
	assert.Contains(t, string(content), "copyNestedStruct1LevelSlice(src.NestedStruct1LevelSlice)")
}

func TestNestedStruct1LevelSlice(t *testing.T) {
	si := &StructInfo{
		Name:        "NestedStruct1Level",
		PackageName: "testdata",
		Fields: []*FieldInfo{
			{Name: "NestedStruct2LevelSlice", TypeName: "[]NestedStruct2Level", IsSlice: true, UnderlyingTypeName: "NestedStruct2Level"},
		},
	}

	content, err := GenerateCopierCode(si)
	require.NoError(t, err)
	assert.Contains(t, string(content), "copyNestedStruct2LevelSlice")
}

func TestNestedStruct2LevelScalars(t *testing.T) {
	si := &StructInfo{
		Name:        "NestedStruct2Level",
		PackageName: "testdata",
		Fields: []*FieldInfo{
			{Name: "Base", TypeName: "bool"},
			{Name: "Sum", TypeName: "float64"},
		},
	}

	content, err := GenerateCopierCode(si)
	require.NoError(t, err)
	assert.Contains(t, string(content), "dst.Base = src.Base")
	assert.Contains(t, string(content), "dst.Sum = src.Sum")
}

// TestWriteGeneratedFilesForReview writes all generated copier files to
// testdata/generated/ so they can be inspected outside git.
//
// Run: go test ./copier -run TestWriteGeneratedFilesForReview -v
func TestWriteGeneratedFilesForReview(t *testing.T) {
	reviewDir := filepath.Join("..", "testdata", "generated", "clone")
	os.RemoveAll(reviewDir)
	require.NoError(t, os.MkdirAll(reviewDir, 0755))

	cfg := Config{
		GenerateTests: false,
		OutputDir:     reviewDir,
		OutputPackage: "clone",
	}

	files, err := Generate(filepath.Join("..", "testdata"), cfg)
	require.NoError(t, err)

	t.Logf("Generated %d file(s) in %s:", len(files), reviewDir)
	for _, f := range files {
		t.Logf("  %s (%d bytes)", f.Name, len(f.Content))
	}
}

func TestGenerateDefaultsOutputDir(t *testing.T) {
	tmpDir := t.TempDir()
	srcDir := filepath.Join(tmpDir, "src")
	require.NoError(t, os.MkdirAll(srcDir, 0755))
	writeModuleFile(t, srcDir, "testdata")
	writeFixture(t, srcDir)

	workingDir, err := os.Getwd()
	require.NoError(t, err)
	require.NoError(t, os.Chdir(tmpDir))
	t.Cleanup(func() {
		_ = os.Chdir(workingDir)
	})

	_, err = Generate(srcDir, Config{})
	require.NoError(t, err)
	_, err = os.Stat(filepath.Join(tmpDir, "clone", "User_copier.go"))
	require.NoError(t, err)
}

func TestGenerateDefaultsOutputPackage(t *testing.T) {
	tmpDir := t.TempDir()
	writeModuleFile(t, tmpDir, "testdata")
	writeFixture(t, tmpDir)

	_, err := Generate(tmpDir, Config{OutputDir: filepath.Join(tmpDir, "out")})
	require.NoError(t, err)
	content, err := os.ReadFile(filepath.Join(tmpDir, "out", "User_copier.go"))
	require.NoError(t, err)
	assert.Contains(t, string(content), "package clone")
}

func TestGenerateUsesConfiguredOutputPackage(t *testing.T) {
	tmpDir := t.TempDir()
	writeModuleFile(t, tmpDir, "testdata")
	writeFixture(t, tmpDir)

	_, err := Generate(tmpDir, Config{
		OutputDir:     filepath.Join(tmpDir, "out"),
		OutputPackage: "copies",
	})
	require.NoError(t, err)
	content, err := os.ReadFile(filepath.Join(tmpDir, "out", "User_copier.go"))
	require.NoError(t, err)
	assert.Contains(t, string(content), "package copies")
}

func TestGenerateWhenSourceAndOutputPackageNamesMatch(t *testing.T) {
	tmpDir := t.TempDir()
	writeModuleFile(t, tmpDir, "example.com/source")
	source := "package clone\n\n// +copier:generate\ntype User struct { Name string }\n"
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "user.go"), []byte(source), 0644))
	outputDir := filepath.Join(tmpDir, "generated")

	_, err := Generate(tmpDir, Config{OutputDir: outputDir, OutputPackage: "clone"})
	require.NoError(t, err)

	content, err := os.ReadFile(filepath.Join(outputDir, "User_copier.go"))
	require.NoError(t, err)
	assert.Contains(t, string(content), `clone "example.com/source"`)
	assert.Contains(t, string(content), "src *clone.User")

	cmd := exec.Command("go", "test", "./...")
	cmd.Dir = tmpDir
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, string(out))
}

func TestGenerateRequiresSourceModulePath(t *testing.T) {
	tmpDir := t.TempDir()
	source := "package testdata\n\n// +copier:generate\ntype User struct { Name string }\n"
	require.NoError(t, os.WriteFile(filepath.Join(tmpDir, "user.go"), []byte(source), 0644))

	_, err := Generate(tmpDir, Config{OutputDir: filepath.Join(tmpDir, "clone")})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "no go.mod found")
}

func writeModuleFile(t *testing.T, dir, module string) {
	t.Helper()
	require.NoError(t, os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module "+module+"\ngo 1.21\n"), 0644))
}

func writeFixture(t *testing.T, dir string) {
	t.Helper()
	content, err := os.ReadFile(filepath.Join("..", "testdata", "fixtures.go"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "fixtures.go"), content, 0644))
}
