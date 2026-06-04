package scan

import (
	"context"
	"testing"
	"time"

	"github.com/k0styanpro/depscout/internal/gomod"
	"github.com/k0styanpro/depscout/internal/model"
)

func TestScannerBuildsReport(t *testing.T) {
	now := time.Date(2026, 6, 4, 0, 0, 0, 0, time.UTC)
	scanner := Scanner{
		Discoverer: fakeDiscoverer{
			discovery: gomod.Discovery{
				Root: gomod.ModuleInfo{Path: "example.com/app", Main: true},
				Modules: []gomod.ModuleInfo{
					{Path: "example.com/app", Main: true},
					{Path: "github.com/old/lib", Version: "v1.2.3", Dir: "/mod/old"},
				},
				Direct: map[string]bool{"github.com/old/lib": true},
				Paths:  map[string][]string{"github.com/old/lib": {"example.com/app -> github.com/old/lib"}},
			},
		},
		OSV: fakeOSV{vulns: map[string][]model.Vulnerability{
			"github.com/old/lib": {{ID: "GHSA-1111"}},
		}},
		LicenseDetector: fakeLicenseDetector{licenses: map[string]model.LicenseSignal{
			"/mod/old": {Name: "MIT", File: "LICENSE"},
		}},
		Forge: fakeForge{signals: map[string]*model.ForgeSignal{
			"github.com/old/lib": {Host: "github.com", Owner: "old", Repo: "lib"},
		}},
		Now: func() time.Time { return now },
	}

	got, err := scanner.Scan(context.Background(), Options{Dir: "/repo"})
	if err != nil {
		t.Fatalf("Scan() error = %v", err)
	}
	if got.RootModule != "example.com/app" {
		t.Fatalf("root = %q, want example.com/app", got.RootModule)
	}
	if len(got.Modules) != 1 {
		t.Fatalf("modules len = %d, want 1", len(got.Modules))
	}
	if got.Modules[0].Risk != model.RiskCritical {
		t.Fatalf("risk = %q, want critical", got.Modules[0].Risk)
	}
}

type fakeDiscoverer struct {
	discovery gomod.Discovery
	err       error
}

func (f fakeDiscoverer) Discover(ctx context.Context, dir string) (gomod.Discovery, error) {
	return f.discovery, f.err
}

type fakeOSV struct {
	vulns map[string][]model.Vulnerability
	err   error
}

func (f fakeOSV) QueryBatch(ctx context.Context, modules []model.Module) (map[string][]model.Vulnerability, error) {
	return f.vulns, f.err
}

type fakeLicenseDetector struct {
	licenses map[string]model.LicenseSignal
}

func (f fakeLicenseDetector) Detect(dir string) model.LicenseSignal {
	return f.licenses[dir]
}

type fakeForge struct {
	signals map[string]*model.ForgeSignal
}

func (f fakeForge) Fetch(ctx context.Context, module model.Module) (*model.ForgeSignal, error) {
	return f.signals[module.Path], nil
}
