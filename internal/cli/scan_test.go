package cli

import (
	"bytes"
	"context"
	"errors"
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

type fakeScanner struct {
	report model.Report
	err    error
}

func (f fakeScanner) Scan(ctx context.Context, options scan.Options) (model.Report, error) {
	return f.report, f.err
}
