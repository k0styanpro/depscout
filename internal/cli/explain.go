package cli

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/k0styanpro/depscout/internal/forge"
	"github.com/k0styanpro/depscout/internal/model"
	"github.com/k0styanpro/depscout/internal/osv"
	"github.com/k0styanpro/depscout/internal/report"
	"github.com/k0styanpro/depscout/internal/scan"
	"github.com/spf13/cobra"
)

func newExplainCommand(scanner Scanner) *cobra.Command {
	var dir string
	var timeout time.Duration
	var githubTokenEnv string

	cmd := &cobra.Command{
		Use:           "explain MODULE",
		Short:         "Explain one dependency finding",
		Args:          cobra.ExactArgs(1),
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			if scanner == nil {
				token := ""
				if githubTokenEnv != "" {
					token = os.Getenv(githubTokenEnv)
				}
				scanner = scan.Scanner{
					OSV: osv.Client{},
					Forge: forge.GitHubClient{
						Token: token,
					},
				}
			}

			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()
			result, err := scanner.Scan(ctx, scan.Options{Dir: dir})
			if err != nil {
				return ExitError{Code: 2, Err: err}
			}

			modulePath := args[0]
			for _, finding := range result.Modules {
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
	cmd.Flags().StringVar(&githubTokenEnv, "github-token-env", "GITHUB_TOKEN", "environment variable containing a GitHub token")
	return cmd
}
