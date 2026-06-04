package cli

import (
	"bytes"
	"testing"

	"github.com/k0styanpro/depscout/internal/model"
)

func TestExplainCommandFiltersOneModule(t *testing.T) {
	fake := fakeScanner{report: model.Report{Modules: []model.Finding{
		{
			Module:  model.Module{Path: "github.com/old/lib", Version: "v1.0.0"},
			Risk:    model.RiskHigh,
			Summary: "High dependency health risk",
		},
		{
			Module:  model.Module{Path: "github.com/ok/lib", Version: "v1.0.0"},
			Risk:    model.RiskOK,
			Summary: "No concerning signals found",
		},
	}}}
	var out bytes.Buffer
	cmd := newExplainCommand(fake)
	cmd.SetOut(&out)
	cmd.SetErr(&out)
	cmd.SetArgs([]string{"github.com/old/lib"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	assertContains(t, out.String(), "github.com/old/lib")
	if bytes.Contains(out.Bytes(), []byte("github.com/ok/lib")) {
		t.Fatalf("explain output included unrelated module:\n%s", out.String())
	}
}
