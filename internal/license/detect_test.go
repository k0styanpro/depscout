package license

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDetectMITLicense(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "LICENSE"), "MIT License\n\nPermission is hereby granted, free of charge, to any person obtaining a copy")

	got := Detect(dir)
	if got.Name != "MIT" || got.File != "LICENSE" {
		t.Fatalf("Detect() = %#v, want MIT LICENSE", got)
	}
}

func TestDetectUnknownWhenNoLicenseFileExists(t *testing.T) {
	got := Detect(t.TempDir())
	if got.Name != "unknown" {
		t.Fatalf("Detect() = %#v, want unknown", got)
	}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
