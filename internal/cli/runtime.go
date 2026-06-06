package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	cachepkg "github.com/k0styanpro/depscout/internal/cache"
	configpkg "github.com/k0styanpro/depscout/internal/config"
	"github.com/k0styanpro/depscout/internal/forge"
	"github.com/k0styanpro/depscout/internal/model"
	"github.com/k0styanpro/depscout/internal/osv"
	"github.com/k0styanpro/depscout/internal/report"
	"github.com/k0styanpro/depscout/internal/scan"
	"github.com/spf13/cobra"
)

type cacheSettings struct {
	Enabled bool
	Dir     string
	TTL     time.Duration
}

func newDefaultScanner(githubTokenEnv string, gitlabTokenEnv string, settings cacheSettings, now func() time.Time) Scanner {
	var osvClient scan.OSVClient = osv.Client{}
	var forgeClient scan.ForgeClient = forge.MultiClient{Clients: []forge.Client{
		forge.GitHubClient{Token: envValue(githubTokenEnv)},
		forge.GitLabClient{Token: envValue(gitlabTokenEnv)},
	}}

	if settings.Enabled && settings.Dir != "" && settings.TTL > 0 {
		store := cachepkg.Store{Dir: settings.Dir, TTL: settings.TTL, Now: now}
		osvClient = cachepkg.CachedOSVClient{Next: osvClient, Store: store}
		forgeClient = cachepkg.CachedForgeClient{Next: forgeClient, Store: store}
	}

	return scan.Scanner{
		OSV:   osvClient,
		Forge: forgeClient,
		Now:   now,
	}
}

func envValue(name string) string {
	if name == "" {
		return ""
	}
	return os.Getenv(name)
}

func resolveCacheSettings(cmd *cobra.Command, cfg configpkg.Config, moduleDir string, cacheDir string, cacheTTL time.Duration, noCache bool) (cacheSettings, error) {
	settings := cacheSettings{
		Enabled: true,
		Dir:     cacheDir,
		TTL:     cacheTTL,
	}
	if cfg.Cache.Enabled != nil {
		settings.Enabled = *cfg.Cache.Enabled
	}
	if cfg.Cache.Dir != "" && !cmd.Flags().Changed("cache-dir") {
		settings.Dir = cfg.Cache.Dir
	}
	if cfg.Cache.TTL != "" && !cmd.Flags().Changed("cache-ttl") {
		ttl, err := time.ParseDuration(cfg.Cache.TTL)
		if err != nil {
			return cacheSettings{}, fmt.Errorf("parse cache ttl: %w", err)
		}
		settings.TTL = ttl
	}
	if noCache {
		settings.Enabled = false
	}
	if settings.Dir == "" {
		settings.Dir = defaultCacheDir()
	}
	if settings.Dir != "" && !filepath.IsAbs(settings.Dir) {
		settings.Dir = filepath.Join(moduleDir, settings.Dir)
	}
	return settings, nil
}

func defaultCacheDir() string {
	dir, err := os.UserCacheDir()
	if err != nil || dir == "" {
		return filepath.Join(os.TempDir(), "depscout")
	}
	return filepath.Join(dir, "depscout")
}

func resolveOutputFormat(cmd *cobra.Command, jsonOutput bool, outputFormat string) (string, error) {
	outputFormat = strings.ToLower(outputFormat)
	if jsonOutput {
		if cmd.Flags().Changed("format") && outputFormat != "json" {
			return "", fmt.Errorf("--json cannot be combined with --format %s", outputFormat)
		}
		return "json", nil
	}
	switch outputFormat {
	case "", "text":
		return "text", nil
	case "json":
		return "json", nil
	case "sarif":
		return "sarif", nil
	default:
		return "", fmt.Errorf("invalid --format value %q", outputFormat)
	}
}

func renderReport(result model.Report, outputFormat string) (string, error) {
	switch outputFormat {
	case "text":
		return report.RenderText(result), nil
	case "json":
		return report.RenderJSON(result)
	case "sarif":
		return report.RenderSARIF(result)
	default:
		return "", fmt.Errorf("invalid output format %q", outputFormat)
	}
}
