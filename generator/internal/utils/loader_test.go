package utils

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadYAMLRejectsUnknownField(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "data.yml")
	if err := os.WriteFile(path, []byte("name: test\nunknown: value\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	var out struct {
		Name string `yaml:"name"`
	}

	err := LoadYAML(path, &out)
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "unknown") {
		t.Fatalf("error should mention the unknown field: %v", err)
	}
}

func TestLoadYAMLMissingFile(t *testing.T) {
	err := LoadYAML(filepath.Join(t.TempDir(), "missing.yml"), &struct{}{})
	if err == nil {
		t.Fatal("expected an error")
	}
	if !strings.Contains(err.Error(), "missing.yml") {
		t.Fatalf("error should name the file: %v", err)
	}
}
