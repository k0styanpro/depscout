package risk

import (
	"testing"
	"time"

	"github.com/k0styanpro/depscout/internal/model"
)

func TestEvaluateCriticalForDirectVulnerability(t *testing.T) {
	input := Input{
		Module: model.Module{Path: "github.com/old/lib", Version: "v1.0.0", Direct: true},
		Signals: model.Signals{
			Vulnerabilities: []model.Vulnerability{{ID: "GHSA-1111"}},
		},
	}

	got := Evaluate(input, time.Date(2026, 6, 4, 0, 0, 0, 0, time.UTC))
	if got.Risk != model.RiskCritical {
		t.Fatalf("risk = %q, want %q", got.Risk, model.RiskCritical)
	}
	assertEvidence(t, got, "osv.vulnerable")
}

func TestEvaluateHighForArchivedDirectDependency(t *testing.T) {
	input := Input{
		Module: model.Module{Path: "github.com/old/lib", Version: "v1.0.0", Direct: true},
		Signals: model.Signals{
			Forge: &model.ForgeSignal{Host: "github.com", Owner: "old", Repo: "lib", Archived: true},
		},
	}

	got := Evaluate(input, time.Date(2026, 6, 4, 0, 0, 0, 0, time.UTC))
	if got.Risk != model.RiskHigh {
		t.Fatalf("risk = %q, want %q", got.Risk, model.RiskHigh)
	}
	assertEvidence(t, got, "forge.archived")
}

func TestEvaluateMediumForUnknownLicense(t *testing.T) {
	input := Input{
		Module:  model.Module{Path: "github.com/acme/lib", Version: "v0.1.0", Direct: true},
		Signals: model.Signals{License: &model.LicenseSignal{Name: "unknown"}},
	}

	got := Evaluate(input, time.Date(2026, 6, 4, 0, 0, 0, 0, time.UTC))
	if got.Risk != model.RiskMedium {
		t.Fatalf("risk = %q, want %q", got.Risk, model.RiskMedium)
	}
	assertEvidence(t, got, "license.unknown")
}

func TestEvaluateOKWhenNoSignalsAreConcerning(t *testing.T) {
	pushed := time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)
	input := Input{
		Module: model.Module{Path: "github.com/go-chi/chi/v5", Version: "v5.2.3", Direct: true},
		Signals: model.Signals{
			License: &model.LicenseSignal{Name: "MIT", File: "LICENSE"},
			Forge:   &model.ForgeSignal{Host: "github.com", Owner: "go-chi", Repo: "chi", PushedAt: &pushed, DefaultBranch: "master"},
		},
	}

	got := Evaluate(input, time.Date(2026, 6, 4, 0, 0, 0, 0, time.UTC))
	if got.Risk != model.RiskOK {
		t.Fatalf("risk = %q, want %q; evidence = %#v", got.Risk, model.RiskOK, got.Evidence)
	}
}

func assertEvidence(t *testing.T, finding model.Finding, code string) {
	t.Helper()
	for _, evidence := range finding.Evidence {
		if evidence.Code == code {
			return
		}
	}
	t.Fatalf("finding %#v does not contain evidence code %q", finding, code)
}
