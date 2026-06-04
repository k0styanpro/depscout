package license

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/k0styanpro/depscout/internal/model"
)

var candidateFiles = []string{
	"LICENSE",
	"LICENSE.md",
	"LICENSE.txt",
	"COPYING",
	"COPYING.md",
	"COPYING.txt",
}

func Detect(dir string) model.LicenseSignal {
	if dir == "" {
		return model.LicenseSignal{Name: "unknown"}
	}
	for _, name := range candidateFiles {
		path := filepath.Join(dir, name)
		data, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		return model.LicenseSignal{Name: classify(string(data)), File: name}
	}
	return model.LicenseSignal{Name: "unknown"}
}

func classify(content string) string {
	text := strings.ToLower(content)
	switch {
	case strings.Contains(text, "mit license") && strings.Contains(text, "permission is hereby granted"):
		return "MIT"
	case strings.Contains(text, "apache license") && strings.Contains(text, "version 2.0"):
		return "Apache-2.0"
	case strings.Contains(text, "bsd 3-clause"):
		return "BSD-3-Clause"
	case strings.Contains(text, "bsd 2-clause"):
		return "BSD-2-Clause"
	case strings.Contains(text, "gnu general public license"):
		return "GPL"
	default:
		return "unknown"
	}
}
