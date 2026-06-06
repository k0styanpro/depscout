package config

import (
	"encoding/json"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/k0styanpro/depscout/internal/model"
)

const DefaultFileName = ".depscout.json"

type Config struct {
	Ignore []IgnoreRule `json:"ignore,omitempty"`
	Cache  CacheConfig  `json:"cache,omitempty"`
}

type CacheConfig struct {
	Enabled *bool  `json:"enabled,omitempty"`
	Dir     string `json:"dir,omitempty"`
	TTL     string `json:"ttl,omitempty"`
}

type IgnoreRule struct {
	Module   string          `json:"module"`
	Version  string          `json:"version,omitempty"`
	Risk     model.RiskLevel `json:"risk,omitempty"`
	Evidence string          `json:"evidence,omitempty"`
	Reason   string          `json:"reason,omitempty"`
	Expires  string          `json:"expires,omitempty"`
}

func Load(configPath string, moduleDir string, now time.Time) (Config, error) {
	pathToRead := configPath
	required := pathToRead != ""
	if pathToRead == "" {
		pathToRead = filepath.Join(moduleDir, DefaultFileName)
	}

	data, err := os.ReadFile(pathToRead)
	if err != nil {
		if os.IsNotExist(err) && !required {
			return Config{}, nil
		}
		return Config{}, fmt.Errorf("read config %s: %w", pathToRead, err)
	}

	var cfg Config
	decoder := json.NewDecoder(strings.NewReader(string(data)))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&cfg); err != nil {
		return Config{}, fmt.Errorf("parse config %s: %w", pathToRead, err)
	}
	if err := cfg.Validate(now); err != nil {
		return Config{}, fmt.Errorf("validate config %s: %w", pathToRead, err)
	}
	return cfg, nil
}

func (c Config) Validate(now time.Time) error {
	for i, rule := range c.Ignore {
		if strings.TrimSpace(rule.Module) == "" {
			return fmt.Errorf("ignore[%d].module is required", i)
		}
		if rule.Risk != "" && model.RiskRank(rule.Risk) == 0 && rule.Risk != model.RiskOK {
			return fmt.Errorf("ignore[%d].risk has invalid value %q", i, rule.Risk)
		}
		if rule.Expires == "" {
			continue
		}
		expires, err := time.Parse("2006-01-02", rule.Expires)
		if err != nil {
			return fmt.Errorf("ignore[%d].expires must use YYYY-MM-DD: %w", i, err)
		}
		today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
		expires = time.Date(expires.Year(), expires.Month(), expires.Day(), 0, 0, 0, 0, today.Location())
		if expires.Before(today) {
			return fmt.Errorf("ignore[%d] for %s expired on %s", i, rule.Module, rule.Expires)
		}
	}
	if c.Cache.TTL != "" {
		if _, err := time.ParseDuration(c.Cache.TTL); err != nil {
			return fmt.Errorf("cache.ttl must be a Go duration like 24h: %w", err)
		}
	}
	return nil
}

func ApplyIgnores(report model.Report, rules []IgnoreRule) model.Report {
	if len(rules) == 0 || len(report.Modules) == 0 {
		return report
	}

	filtered := make([]model.Finding, 0, len(report.Modules))
	ignored := append([]model.Finding{}, report.Ignored...)
	for _, finding := range report.Modules {
		rule, ok := matchingRule(finding, rules)
		if !ok {
			filtered = append(filtered, finding)
			continue
		}
		finding.Evidence = append(finding.Evidence, model.Evidence{
			Code:   "depscout.ignored",
			Detail: ignoreDetail(rule),
		})
		ignored = append(ignored, finding)
	}
	report.Modules = filtered
	report.Ignored = ignored
	return report
}

func matchingRule(finding model.Finding, rules []IgnoreRule) (IgnoreRule, bool) {
	for _, rule := range rules {
		if !moduleMatches(rule.Module, finding.Module.Path) {
			continue
		}
		if rule.Version != "" && rule.Version != finding.Module.Version {
			continue
		}
		if rule.Risk != "" && rule.Risk != finding.Risk {
			continue
		}
		if rule.Evidence != "" && !hasEvidence(finding, rule.Evidence) {
			continue
		}
		return rule, true
	}
	return IgnoreRule{}, false
}

func moduleMatches(pattern string, modulePath string) bool {
	if !strings.ContainsAny(pattern, "*?[") {
		return pattern == modulePath
	}
	matched, err := path.Match(pattern, modulePath)
	return err == nil && matched
}

func hasEvidence(finding model.Finding, code string) bool {
	for _, evidence := range finding.Evidence {
		if evidence.Code == code {
			return true
		}
	}
	return false
}

func ignoreDetail(rule IgnoreRule) string {
	parts := []string{"ignored by config"}
	if rule.Reason != "" {
		parts = append(parts, "reason: "+rule.Reason)
	}
	if rule.Expires != "" {
		parts = append(parts, "expires: "+rule.Expires)
	}
	return strings.Join(parts, "; ")
}
