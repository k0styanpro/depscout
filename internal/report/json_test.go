package report

import (
	"encoding/json"
	"testing"

	"github.com/k0styanpro/depscout/internal/model"
)

func TestRenderJSONReport(t *testing.T) {
	input := model.Report{
		Modules: []model.Finding{
			{
				Module:  model.Module{Path: "github.com/old/lib", Version: "v1.2.3", Direct: true},
				Risk:    model.RiskHigh,
				Summary: "Known vulnerabilities: 1",
			},
		},
	}

	got, err := RenderJSON(input)
	if err != nil {
		t.Fatalf("RenderJSON() error = %v", err)
	}

	var decoded model.Report
	if err := json.Unmarshal([]byte(got), &decoded); err != nil {
		t.Fatalf("json.Unmarshal() error = %v; json = %s", err, got)
	}
	if decoded.Modules[0].Risk != model.RiskHigh {
		t.Fatalf("risk = %q, want %q", decoded.Modules[0].Risk, model.RiskHigh)
	}
}
