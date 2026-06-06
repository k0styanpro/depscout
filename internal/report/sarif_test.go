package report

import (
	"encoding/json"
	"testing"

	"github.com/k0styanpro/depscout/internal/model"
)

func TestRenderSARIFReport(t *testing.T) {
	input := model.Report{
		Modules: []model.Finding{
			{
				Module:  model.Module{Path: "github.com/old/lib", Version: "v1.2.3"},
				Risk:    model.RiskHigh,
				Summary: "High dependency health risk",
				Evidence: []model.Evidence{
					{Code: "osv.vulnerable", Detail: "1 known vulnerability record(s): GHSA-1111"},
				},
			},
			{
				Module:  model.Module{Path: "github.com/ok/lib", Version: "v1.0.0"},
				Risk:    model.RiskOK,
				Summary: "No concerning signals found",
			},
		},
	}

	got, err := RenderSARIF(input)
	if err != nil {
		t.Fatalf("RenderSARIF() error = %v", err)
	}

	var decoded sarifLog
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v; json = %s", err, got)
	}
	if decoded.Version != "2.1.0" {
		t.Fatalf("version = %q, want 2.1.0", decoded.Version)
	}
	if len(decoded.Runs) != 1 || len(decoded.Runs[0].Results) != 1 {
		t.Fatalf("runs = %#v, want one result", decoded.Runs)
	}
	result := decoded.Runs[0].Results[0]
	if result.RuleID != "osv.vulnerable" || result.Level != "error" {
		t.Fatalf("result = %#v, want osv error", result)
	}
	if result.Locations[0].PhysicalLocation.ArtifactLocation.URI != "go.mod" {
		t.Fatalf("location = %#v, want go.mod", result.Locations)
	}
}
