package model

import "time"

type RiskLevel string

const (
	RiskOK       RiskLevel = "ok"
	RiskLow      RiskLevel = "low"
	RiskMedium   RiskLevel = "medium"
	RiskHigh     RiskLevel = "high"
	RiskCritical RiskLevel = "critical"
)

type Module struct {
	Path     string `json:"path"`
	Version  string `json:"version"`
	Main     bool   `json:"main"`
	Direct   bool   `json:"direct"`
	Indirect bool   `json:"indirect"`
	Replace  string `json:"replace,omitempty"`
	Dir      string `json:"dir,omitempty"`
}

type Evidence struct {
	Code   string `json:"code"`
	Detail string `json:"detail"`
}

type Vulnerability struct {
	ID       string `json:"id"`
	Modified string `json:"modified,omitempty"`
}

type LicenseSignal struct {
	Name string `json:"name"`
	File string `json:"file,omitempty"`
}

type ForgeSignal struct {
	Host          string     `json:"host"`
	Owner         string     `json:"owner"`
	Repo          string     `json:"repo"`
	Archived      bool       `json:"archived"`
	PushedAt      *time.Time `json:"pushed_at,omitempty"`
	LatestRelease *time.Time `json:"latest_release,omitempty"`
	DefaultBranch string     `json:"default_branch,omitempty"`
	Unavailable   string     `json:"unavailable,omitempty"`
}

type Signals struct {
	Vulnerabilities []Vulnerability `json:"vulnerabilities,omitempty"`
	License         *LicenseSignal  `json:"license,omitempty"`
	Forge           *ForgeSignal    `json:"forge,omitempty"`
}

type Finding struct {
	Module   Module     `json:"module"`
	Risk     RiskLevel  `json:"risk"`
	Summary  string     `json:"summary"`
	Evidence []Evidence `json:"evidence,omitempty"`
	Paths    []string   `json:"paths,omitempty"`
}

type Report struct {
	RootModule string    `json:"root_module,omitempty"`
	Generated  time.Time `json:"generated,omitempty"`
	Modules    []Finding `json:"modules"`
	Ignored    []Finding `json:"ignored,omitempty"`
}

func RiskRank(level RiskLevel) int {
	switch level {
	case RiskCritical:
		return 4
	case RiskHigh:
		return 3
	case RiskMedium:
		return 2
	case RiskLow:
		return 1
	default:
		return 0
	}
}
