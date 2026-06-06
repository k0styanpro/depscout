package cli

import (
	"context"
	"fmt"
	"time"

	configpkg "github.com/k0styanpro/depscout/internal/config"
	"github.com/k0styanpro/depscout/internal/model"
	"github.com/k0styanpro/depscout/internal/report"
	"github.com/k0styanpro/depscout/internal/scan"
	"github.com/spf13/cobra"
)

func newExplainCommand(scanner Scanner) *cobra.Command {
	var dir string
	var timeout time.Duration
	var configPath string
	var githubTokenEnv string
	var gitlabTokenEnv string
	var cacheDir string
	var cacheTTL time.Duration
	var noCache bool

	cmd := &cobra.Command{
		Use:           "explain MODULE",
		Short:         "Explain one dependency finding",
		Args:          cobra.ExactArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			now := time.Now
			cfg, err := configpkg.Load(configPath, dir, now())
			if err != nil {
				return ExitError{Code: 2, Err: err}
			}
			cacheSettings, err := resolveCacheSettings(cmd, cfg, dir, cacheDir, cacheTTL, noCache)
			if err != nil {
				return ExitError{Code: 2, Err: err}
			}
			if scanner == nil {
				scanner = newDefaultScanner(githubTokenEnv, gitlabTokenEnv, cacheSettings, now)
			}

			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()
			result, err := scanner.Scan(ctx, scan.Options{Dir: dir})
			if err != nil {
				return ExitError{Code: 2, Err: err}
			}
			result = configpkg.ApplyIgnores(result, cfg.Ignore)

			modulePath := args[0]
			for _, finding := range append(result.Modules, result.Ignored...) {
				if finding.Module.Path == modulePath {
					filtered := model.Report{
						RootModule: result.RootModule,
						Generated:  result.Generated,
						Modules:    []model.Finding{finding},
					}
					fmt.Fprint(cmd.OutOrStdout(), report.RenderText(filtered))
					return nil
				}
			}
			return ExitError{Code: 2, Err: fmt.Errorf("module %q not found in scan results", modulePath)}
		},
	}
	cmd.Flags().StringVar(&dir, "dir", ".", "Go module directory to scan")
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Second, "scan timeout")
	cmd.Flags().StringVar(&configPath, "config", "", "config file path (default: .depscout.json in --dir)")
	cmd.Flags().StringVar(&githubTokenEnv, "github-token-env", "GITHUB_TOKEN", "environment variable containing a GitHub token")
	cmd.Flags().StringVar(&gitlabTokenEnv, "gitlab-token-env", "GITLAB_TOKEN", "environment variable containing a GitLab token")
	cmd.Flags().StringVar(&cacheDir, "cache-dir", "", "lookup cache directory")
	cmd.Flags().DurationVar(&cacheTTL, "cache-ttl", 24*time.Hour, "lookup cache TTL")
	cmd.Flags().BoolVar(&noCache, "no-cache", false, "disable lookup cache")
	return cmd
}
