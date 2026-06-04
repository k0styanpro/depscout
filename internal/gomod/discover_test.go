package gomod

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestDiscoverRejectsDirectoryWithoutGoMod(t *testing.T) {
	dir := t.TempDir()
	_, err := Discover(context.Background(), dir)
	if err == nil {
		t.Fatal("Discover() error = nil, want missing go.mod error")
	}
	if got := err.Error(); got != "go.mod not found in "+dir {
		t.Fatalf("error = %q", got)
	}
}

func TestDiscoverFindsRootAndDirectDependency(t *testing.T) {
	parent := t.TempDir()
	dir := filepath.Join(parent, "app")
	dep := filepath.Join(parent, "dep")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("MkdirAll(app) error = %v", err)
	}
	if err := os.MkdirAll(dep, 0o755); err != nil {
		t.Fatalf("MkdirAll(dep) error = %v", err)
	}
	writeFile(t, filepath.Join(dep, "go.mod"), "module example.com/dep\n\ngo 1.26\n")
	writeFile(t, filepath.Join(dir, "go.mod"), "module example.com/app\n\ngo 1.26\n\nrequire example.com/dep v0.0.0\nreplace example.com/dep => ../dep\n")

	got, err := Discover(context.Background(), dir)
	if err != nil {
		t.Fatalf("Discover() error = %v", err)
	}
	if got.Root.Path != "example.com/app" {
		t.Fatalf("root = %q, want example.com/app", got.Root.Path)
	}
	if !got.Direct["example.com/dep"] {
		t.Fatalf("example.com/dep was not marked direct: %#v", got.Direct)
	}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile(%s) error = %v", path, err)
	}
}
