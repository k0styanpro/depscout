package risk

import (
	"fmt"
	"strings"
	"time"

	"github.com/k0styanpro/depscout/internal/model"
)

type Input struct {
	Module  model.Module
	Signals model.Signals
	Paths   []string
}

func Evaluate(input Input, now time.Time) model.Finding {
	finding := model.Finding{
		Module:  input.Module,
		Risk:    model.RiskOK,
		Summary: "No concerning signals found",
		Paths:   input.Paths,
	}

	if count := len(input.Signals.Vulnerabilities); count > 0 {
		level := model.RiskHigh
		if input.Module.Direct {
			level = model.RiskCritical
		}
		raise(&finding, level, model.Evidence{
			Code:   "osv.vulnerable",
			Detail: fmt.Sprintf("%d known vulnerability record(s): %s", count, vulnerabilityIDs(input.Signals.Vulnerabilities)),
		})
	}

	if input.Signals.Forge != nil {
		forge := input.Signals.Forge
		if forge.Archived {
			level := model.RiskMedium
			if input.Module.Direct {
				level = model.RiskHigh
			}
			raise(&finding, level, model.Evidence{
				Code:   "forge.archived",
				Detail: fmt.Sprintf("%s/%s is archived", forge.Owner, forge.Repo),
			})
		}
		if forge.PushedAt != nil && now.Sub(*forge.PushedAt) > 730*24*time.Hour {
			ageDays := int(now.Sub(*forge.PushedAt).Hours() / 24)
			raise(&finding, model.RiskMedium, model.Evidence{
				Code:   "forge.stale",
				Detail: fmt.Sprintf("repository has not been pushed for %d days", ageDays),
			})
		}
		if forge.DefaultBranch == "" && forge.Unavailable == "" {
			raise(&finding, model.RiskMedium, model.Evidence{
				Code:   "forge.default_branch_missing",
				Detail: "repository metadata does not include a default branch",
			})
		}
	}

	if input.Signals.License != nil && strings.EqualFold(input.Signals.License.Name, "unknown") {
		raise(&finding, model.RiskMedium, model.Evidence{
			Code:   "license.unknown",
			Detail: "no recognized license file was found in the local module cache",
		})
	}

	if input.Module.Replace != "" && !strings.Contains(input.Module.Replace, "@") {
		raise(&finding, model.RiskMedium, model.Evidence{
			Code:   "module.replace_local",
			Detail: fmt.Sprintf("module is replaced by %s", input.Module.Replace),
		})
	}

	if len(finding.Evidence) > 0 {
		finding.Summary = summaryFor(finding)
	}
	return finding
}

func raise(finding *model.Finding, level model.RiskLevel, evidence model.Evidence) {
	if model.RiskRank(level) > model.RiskRank(finding.Risk) {
		finding.Risk = level
	}
	finding.Evidence = append(finding.Evidence, evidence)
}

func summaryFor(finding model.Finding) string {
	switch finding.Risk {
	case model.RiskCritical:
		return "Critical dependency health risk"
	case model.RiskHigh:
		return "High dependency health risk"
	case model.RiskMedium:
		return "Medium dependency health risk"
	case model.RiskLow:
		return "Low dependency health risk"
	default:
		return "No concerning signals found"
	}
}

func vulnerabilityIDs(vulns []model.Vulnerability) string {
	ids := make([]string, 0, len(vulns))
	for _, vuln := range vulns {
		ids = append(ids, vuln.ID)
	}
	return strings.Join(ids, ", ")
}
