package scan

import (
	"context"
	"sort"
	"time"

	"github.com/k0styanpro/depscout/internal/gomod"
	"github.com/k0styanpro/depscout/internal/license"
	"github.com/k0styanpro/depscout/internal/model"
	"github.com/k0styanpro/depscout/internal/risk"
)

type Options struct {
	Dir string
}

type Discoverer interface {
	Discover(ctx context.Context, dir string) (gomod.Discovery, error)
}

type OSVClient interface {
	QueryBatch(ctx context.Context, modules []model.Module) (map[string][]model.Vulnerability, error)
}

type LicenseDetector interface {
	Detect(dir string) model.LicenseSignal
}

type ForgeClient interface {
	Fetch(ctx context.Context, module model.Module) (*model.ForgeSignal, error)
}

type Scanner struct {
	Discoverer      Discoverer
	OSV             OSVClient
	LicenseDetector LicenseDetector
	Forge           ForgeClient
	Now             func() time.Time
}

type GoDiscoverer struct{}

func (GoDiscoverer) Discover(ctx context.Context, dir string) (gomod.Discovery, error) {
	return gomod.Discover(ctx, dir)
}

type LocalLicenseDetector struct{}

func (LocalLicenseDetector) Detect(dir string) model.LicenseSignal {
	return license.Detect(dir)
}

func (s Scanner) Scan(ctx context.Context, options Options) (model.Report, error) {
	discoverer := s.Discoverer
	if discoverer == nil {
		discoverer = GoDiscoverer{}
	}
	discovery, err := discoverer.Discover(ctx, options.Dir)
	if err != nil {
		return model.Report{}, err
	}

	modules := make([]model.Module, 0, len(discovery.Modules))
	for _, module := range discovery.Modules {
		if module.Main {
			continue
		}
		modules = append(modules, gomod.ToModel(module, discovery.Direct[module.Path]))
	}

	vulns := map[string][]model.Vulnerability{}
	if s.OSV != nil {
		vulns, err = s.OSV.QueryBatch(ctx, modules)
		if err != nil {
			return model.Report{}, err
		}
	}

	now := time.Now
	if s.Now != nil {
		now = s.Now
	}
	licenseDetector := s.LicenseDetector
	if licenseDetector == nil {
		licenseDetector = LocalLicenseDetector{}
	}

	findings := make([]model.Finding, 0, len(modules))
	for _, module := range modules {
		signals := model.Signals{
			Vulnerabilities: vulns[module.Path],
		}
		licenseSignal := licenseDetector.Detect(module.Dir)
		signals.License = &licenseSignal
		if s.Forge != nil {
			forgeSignal, err := s.Forge.Fetch(ctx, module)
			if err != nil {
				return model.Report{}, err
			}
			signals.Forge = forgeSignal
		}
		findings = append(findings, risk.Evaluate(risk.Input{
			Module:  module,
			Signals: signals,
			Paths:   discovery.Paths[module.Path],
		}, now()))
	}

	sort.Slice(findings, func(i, j int) bool {
		left := findings[i]
		right := findings[j]
		if model.RiskRank(left.Risk) != model.RiskRank(right.Risk) {
			return model.RiskRank(left.Risk) > model.RiskRank(right.Risk)
		}
		return left.Module.Path < right.Module.Path
	})

	return model.Report{
		RootModule: discovery.Root.Path,
		Generated:  now(),
		Modules:    findings,
	}, nil
}
