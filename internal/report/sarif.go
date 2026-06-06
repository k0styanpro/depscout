package report

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"github.com/k0styanpro/depscout/internal/model"
)

const sarifSchema = "https://docs.oasis-open.org/sarif/sarif/v2.1.0/errata01/os/schemas/sarif-schema-2.1.0.json"

type sarifLog struct {
	Schema  string     `json:"$schema"`
	Version string     `json:"version"`
	Runs    []sarifRun `json:"runs"`
}

type sarifRun struct {
	Tool    sarifTool     `json:"tool"`
	Results []sarifResult `json:"results"`
}

type sarifTool struct {
	Driver sarifDriver `json:"driver"`
}

type sarifDriver struct {
	Name           string      `json:"name"`
	InformationURI string      `json:"informationUri"`
	Rules          []sarifRule `json:"rules,omitempty"`
}

type sarifRule struct {
	ID               string                 `json:"id"`
	Name             string                 `json:"name,omitempty"`
	ShortDescription sarifMessage           `json:"shortDescription,omitempty"`
	FullDescription  sarifMessage           `json:"fullDescription,omitempty"`
	HelpURI          string                 `json:"helpUri,omitempty"`
	Properties       map[string]interface{} `json:"properties,omitempty"`
}

type sarifResult struct {
	RuleID              string            `json:"ruleId"`
	Level               string            `json:"level"`
	Message             sarifMessage      `json:"message"`
	Locations           []sarifLocation   `json:"locations,omitempty"`
	PartialFingerprints map[string]string `json:"partialFingerprints,omitempty"`
	Properties          map[string]string `json:"properties,omitempty"`
}

type sarifMessage struct {
	Text string `json:"text"`
}

type sarifLocation struct {
	PhysicalLocation sarifPhysicalLocation `json:"physicalLocation"`
}

type sarifPhysicalLocation struct {
	ArtifactLocation sarifArtifactLocation `json:"artifactLocation"`
	Region           sarifRegion           `json:"region,omitempty"`
}

type sarifArtifactLocation struct {
	URI string `json:"uri"`
}

type sarifRegion struct {
	StartLine int `json:"startLine,omitempty"`
}

func RenderSARIF(report model.Report) (string, error) {
	results := sarifResults(report)
	log := sarifLog{
		Schema:  sarifSchema,
		Version: "2.1.0",
		Runs: []sarifRun{{
			Tool: sarifTool{Driver: sarifDriver{
				Name:           "depscout",
				InformationURI: "https://github.com/k0styanpro/depscout",
				Rules:          sarifRules(results),
			}},
			Results: results,
		}},
	}

	data, err := json.MarshalIndent(log, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}

func sarifResults(report model.Report) []sarifResult {
	var results []sarifResult
	for _, finding := range report.Modules {
		if finding.Risk == model.RiskOK {
			continue
		}
		evidence := finding.Evidence
		if len(evidence) == 0 {
			evidence = []model.Evidence{{Code: "depscout.risk", Detail: finding.Summary}}
		}
		for _, item := range evidence {
			ruleID := item.Code
			if ruleID == "" {
				ruleID = "depscout.risk"
			}
			results = append(results, sarifResult{
				RuleID:  ruleID,
				Level:   sarifLevel(finding.Risk),
				Message: sarifMessage{Text: sarifMessageText(finding, item)},
				Locations: []sarifLocation{{
					PhysicalLocation: sarifPhysicalLocation{
						ArtifactLocation: sarifArtifactLocation{URI: "go.mod"},
						Region:           sarifRegion{StartLine: 1},
					},
				}},
				PartialFingerprints: map[string]string{
					"depscout/v1": sarifFingerprint(finding, item),
				},
				Properties: map[string]string{
					"module":  finding.Module.Path,
					"version": finding.Module.Version,
					"risk":    string(finding.Risk),
				},
			})
		}
	}
	return results
}

func sarifRules(results []sarifResult) []sarifRule {
	seen := map[string]bool{}
	rules := make([]sarifRule, 0, len(results))
	for _, result := range results {
		if seen[result.RuleID] {
			continue
		}
		seen[result.RuleID] = true
		rules = append(rules, ruleFor(result.RuleID))
	}
	sort.Slice(rules, func(i, j int) bool {
		return rules[i].ID < rules[j].ID
	})
	return rules
}

func ruleFor(id string) sarifRule {
	names := map[string]string{
		"osv.vulnerable":               "Known vulnerability",
		"forge.archived":               "Archived repository",
		"forge.stale":                  "Stale repository activity",
		"forge.default_branch_missing": "Missing default branch metadata",
		"license.unknown":              "Unknown license",
		"module.replace_local":         "Local module replacement",
		"depscout.risk":                "Dependency health risk",
	}
	name := names[id]
	if name == "" {
		name = id
	}
	return sarifRule{
		ID:               id,
		Name:             name,
		ShortDescription: sarifMessage{Text: name},
		FullDescription:  sarifMessage{Text: "depscout dependency health signal: " + id},
		HelpURI:          "https://github.com/k0styanpro/depscout#what-it-checks",
		Properties: map[string]interface{}{
			"tags": []string{"dependency-health", "go-modules"},
		},
	}
}

func sarifLevel(risk model.RiskLevel) string {
	switch risk {
	case model.RiskCritical, model.RiskHigh:
		return "error"
	case model.RiskMedium:
		return "warning"
	case model.RiskLow:
		return "note"
	default:
		return "none"
	}
}

func sarifMessageText(finding model.Finding, evidence model.Evidence) string {
	module := finding.Module.Path
	if finding.Module.Version != "" {
		module += " " + finding.Module.Version
	}
	detail := strings.TrimSpace(evidence.Detail)
	if detail == "" {
		detail = finding.Summary
	}
	return fmt.Sprintf("%s: %s", module, detail)
}

func sarifFingerprint(finding model.Finding, evidence model.Evidence) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{
		finding.Module.Path,
		finding.Module.Version,
		string(finding.Risk),
		evidence.Code,
		evidence.Detail,
	}, "\x00")))
	return hex.EncodeToString(sum[:])
}
