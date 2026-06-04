package report

import (
	"strings"
	"testing"

	"github.com/k0styanpro/depscout/internal/model"
)

func TestRenderTextReport(t *testing.T) {
	input := model.Report{
		Modules: []model.Finding{
			{
				Module:  model.Module{Path: "github.com/old/lib", Version: "v1.2.3", Direct: true},
				Risk:    model.RiskHigh,
				Summary: "Known vulnerabilities: 2",
				Evidence: []model.Evidence{
					{Code: "osv.vulnerable", Detail: "GHSA-1111 and GHSA-2222 affect this module version"},
				},
				Paths: []string{"example.com/app -> github.com/old/lib"},
			},
			{
				Module:  model.Module{Path: "github.com/go-chi/chi/v5", Version: "v5.2.3", Direct: true},
				Risk:    model.RiskOK,
				Summary: "No concerning signals found",
			},
		},
	}

	got := RenderText(input)
	for _, want := range []string{
		"Dependency Health Report",
		"HIGH  github.com/old/lib v1.2.3",
		"Known vulnerabilities: 2",
		"Used by: example.com/app -> github.com/old/lib",
		"OK    github.com/go-chi/chi/v5 v5.2.3",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("RenderText() missing %q in:\n%s", want, got)
		}
	}
}
