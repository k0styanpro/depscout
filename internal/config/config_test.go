package config

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/k0styanpro/depscout/internal/model"
)

func TestLoadDefaultConfigOptional(t *testing.T) {
	got, err := Load("", t.TempDir(), time.Date(2026, 6, 6, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}
	if len(got.Ignore) != 0 {
		t.Fatalf("Ignore len = %d, want 0", len(got.Ignore))
	}
}

func TestLoadConfigValidatesExpiredIgnore(t *testing.T) {
	dir := t.TempDir()
	writeConfig(t, filepath.Join(dir, DefaultFileName), `{
  "ignore": [
    {"module":"github.com/acme/lib","expires":"2026-06-05"}
  ]
}`)

	_, err := Load("", dir, time.Date(2026, 6, 6, 0, 0, 0, 0, time.UTC))
	if err == nil {
		t.Fatal("Load() error = nil, want expired rule error")
	}
}

func TestApplyIgnoresMovesMatchingFinding(t *testing.T) {
	report := model.Report{
		Modules: []model.Finding{
			{
				Module: model.Module{Path: "github.com/acme/lib", Version: "v1.2.3"},
				Risk:   model.RiskMedium,
				Evidence: []model.Evidence{
					{Code: "forge.stale", Detail: "old"},
				},
			},
			{
				Module: model.Module{Path: "github.com/acme/keep", Version: "v1.0.0"},
				Risk:   model.RiskHigh,
			},
		},
	}
	got := ApplyIgnores(report, []IgnoreRule{{
		Module:   "github.com/acme/*",
		Risk:     model.RiskMedium,
		Evidence: "forge.stale",
		Reason:   "accepted temporarily",
		Expires:  "2026-12-31",
	}})

	if len(got.Modules) != 1 || got.Modules[0].Module.Path != "github.com/acme/keep" {
		t.Fatalf("Modules = %#v, want only keep", got.Modules)
	}
	if len(got.Ignored) != 1 || got.Ignored[0].Module.Path != "github.com/acme/lib" {
		t.Fatalf("Ignored = %#v, want acme/lib", got.Ignored)
	}
	if !hasEvidence(got.Ignored[0], "depscout.ignored") {
		t.Fatalf("Ignored evidence = %#v, want depscout.ignored", got.Ignored[0].Evidence)
	}
}

func writeConfig(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
