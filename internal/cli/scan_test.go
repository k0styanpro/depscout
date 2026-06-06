package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/k0styanpro/depscout/internal/model"
	"github.com/k0styanpro/depscout/internal/scan"
)

func TestScanCommandJSON(t *testing.T) {
	fake := fakeScanner{report: model.Report{
		Generated: time.Date(2026, 6, 4, 0, 0, 0, 0, time.UTC),
		Modules: []model.Finding{{
			Module:  model.Module{Path: "github.com/acme/lib", Version: "v1.0.0"},
			Risk:    model.RiskOK,
			Summary: "No concerning signals found",
		}},
	}}
	var out bytes.Buffer
	cmd := newScanCommand(fake)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--json"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	assertContains(t, out.String(), `"path": "github.com/acme/lib"`)
}

func TestScanCommandSARIF(t *testing.T) {
	fake := fakeScanner{report: model.Report{
		Modules: []model.Finding{{
			Module:  model.Module{Path: "github.com/old/lib", Version: "v1.0.0"},
			Risk:    model.RiskHigh,
			Summary: "High dependency health risk",
			Evidence: []model.Evidence{
				{Code: "osv.vulnerable", Detail: "1 known vulnerability record(s): GHSA-1111"},
			},
		}},
	}}
	var out bytes.Buffer
	cmd := newScanCommand(fake)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"--format", "sarif"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	assertContains(t, out.String(), `"version": "2.1.0"`)
	assertContains(t, out.String(), `"ruleId": "osv.vulnerable"`)
}

func TestScanCommandAppliesConfigIgnoresBeforeThreshold(t *testing.T) {
	dir := t.TempDir()
	writeCLIConfig(t, filepath.Join(dir, ".depscout.json"), `{
  "ignore": [
    {
      "module": "github.com/old/lib",
      "risk": "high",
      "evidence": "forge.archived",
      "reason": "accepted for test",
      "expires": "2099-01-01"
    }
  ]
}`)
	fake := fakeScanner{report: model.Report{
		Modules: []model.Finding{{
			Module:  model.Module{Path: "github.com/old/lib", Version: "v1.0.0"},
			Risk:    model.RiskHigh,
			Summary: "High dependency health risk",
			Evidence: []model.Evidence{
				{Code: "forge.archived", Detail: "old/lib is archived"},
			},
		}},
	}}
	cmd := newScanCommand(fake)
	cmd.SetArgs([]string{"--dir", dir, "--fail-on", "high"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
}

func TestScanCommandFailsOnThreshold(t *testing.T) {
	fake := fakeScanner{report: model.Report{Modules: []model.Finding{{
		Module:  model.Module{Path: "github.com/old/lib", Version: "v1.0.0"},
		Risk:    model.RiskHigh,
		Summary: "High dependency health risk",
	}}}}
	cmd := newScanCommand(fake)
	cmd.SetArgs([]string{"--fail-on", "high"})

	err := cmd.Execute()
	var exitErr ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("error = %T %v, want ExitError", err, err)
	}
	if exitErr.Code != 1 {
		t.Fatalf("exit code = %d, want 1", exitErr.Code)
	}
}

func TestScanCommandRejectsAmbiguousOutputFormat(t *testing.T) {
	cmd := newScanCommand(fakeScanner{})
	cmd.SetArgs([]string{"--json", "--format", "sarif"})

	err := cmd.Execute()
	var exitErr ExitError
	if !errors.As(err, &exitErr) {
		t.Fatalf("error = %T %v, want ExitError", err, err)
	}
	if exitErr.Code != 2 {
		t.Fatalf("exit code = %d, want 2", exitErr.Code)
	}
}

type fakeScanner struct {
	report model.Report
	err    error
}

func (f fakeScanner) Scan(ctx context.Context, options scan.Options) (model.Report, error) {
	return f.report, f.err
}

func writeCLIConfig(t *testing.T, path string, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatalf("WriteFile() error = %v", err)
	}
}
