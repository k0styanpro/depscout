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

func TestClassifyCommonLicenses(t *testing.T) {
	tests := []struct {
		name    string
		content string
		want    string
	}{
		{
			name:    "Apache",
			content: "Apache License\nVersion 2.0, January 2004",
			want:    "Apache-2.0",
		},
		{
			name:    "GPL3",
			content: "GNU GENERAL PUBLIC LICENSE\nVersion 3, 29 June 2007",
			want:    "GPL-3.0",
		},
		{
			name:    "MPL2",
			content: "Mozilla Public License Version 2.0",
			want:    "MPL-2.0",
		},
		{
			name:    "ISC",
			content: "ISC License\nPermission to use, copy, modify, and/or distribute this software",
			want:    "ISC",
		},
		{
			name:    "Unlicense",
			content: "This is free and unencumbered software released into the public domain.",
			want:    "Unlicense",
		},
		{
			name:    "CC0",
			content: "Creative Commons Zero v1.0 Universal",
			want:    "CC0-1.0",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := classify(tt.content); got != tt.want {
				t.Fatalf("classify() = %q, want %q", got, tt.want)
			}
		})
	}
}

func writeFile(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
