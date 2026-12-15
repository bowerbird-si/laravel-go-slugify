package slugify_test

import (
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestCorePackageStaysFrameworkFree ensures the root slugify package never
// imports go.laravel.com, keeping it usable without the framework and clean on
// 32-bit GOARCH=386 builds.
func TestCorePackageStaysFrameworkFree(t *testing.T) {
	t.Parallel()

	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read dir: %v", err)
	}
	fset := token.NewFileSet()
	checked := 0
	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		file, err := parser.ParseFile(fset, filepath.Join(".", name), nil, parser.ImportsOnly)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		checked++
		for _, imp := range file.Imports {
			importPath := strings.Trim(imp.Path.Value, `"`)
			if importPath == "go.laravel.com" || strings.HasPrefix(importPath, "go.laravel.com/") {
				t.Errorf("%s imports framework package %q; root core must stay framework-free", name, importPath)
			}
		}
	}
	if checked == 0 {
		t.Fatal("expected at least one Go source file in root package")
	}
}
