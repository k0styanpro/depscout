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
	"LICENSE-MIT",
	"LICENSE-APACHE",
	"LICENCE",
	"LICENCE.md",
	"LICENCE.txt",
	"COPYING",
	"COPYING.md",
	"COPYING.txt",
	"UNLICENSE",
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
	case strings.Contains(text, "apache license") && strings.Contains(text, "version 2.0"):
		return "Apache-2.0"
	case strings.Contains(text, "mit license") && strings.Contains(text, "permission is hereby granted"):
		return "MIT"
	case strings.Contains(text, "mozilla public license") && strings.Contains(text, "version 2.0"):
		return "MPL-2.0"
	case strings.Contains(text, "eclipse public license") && strings.Contains(text, "version 2.0"):
		return "EPL-2.0"
	case strings.Contains(text, "gnu affero general public license") && containsGPLVersion(text, "3"):
		return "AGPL-3.0"
	case strings.Contains(text, "gnu lesser general public license") && containsGPLVersion(text, "3"):
		return "LGPL-3.0"
	case strings.Contains(text, "gnu lesser general public license") && containsGPLVersion(text, "2.1"):
		return "LGPL-2.1"
	case strings.Contains(text, "gnu general public license") && containsGPLVersion(text, "3"):
		return "GPL-3.0"
	case strings.Contains(text, "gnu general public license") && containsGPLVersion(text, "2"):
		return "GPL-2.0"
	case strings.Contains(text, "bsd 3-clause") || strings.Contains(text, "neither the name of the copyright holder nor the names of its contributors"):
		return "BSD-3-Clause"
	case strings.Contains(text, "bsd 2-clause") || (strings.Contains(text, "redistributions of source code must retain") && strings.Contains(text, "redistributions in binary form must reproduce")):
		return "BSD-2-Clause"
	case strings.Contains(text, "isc license") || strings.Contains(text, "permission to use, copy, modify, and/or distribute this software"):
		return "ISC"
	case strings.Contains(text, "this is free and unencumbered software released into the public domain"):
		return "Unlicense"
	case strings.Contains(text, "creative commons zero") || strings.Contains(text, "cc0 1.0"):
		return "CC0-1.0"
	default:
		return "unknown"
	}
}

func containsGPLVersion(text string, version string) bool {
	return strings.Contains(text, "version "+version) || strings.Contains(text, "version "+version+",") || strings.Contains(text, "v"+version)
}
