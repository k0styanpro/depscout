package cli

import (
	"context"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/k0styanpro/depscout/internal/forge"
	"github.com/k0styanpro/depscout/internal/model"
	"github.com/k0styanpro/depscout/internal/osv"
	"github.com/k0styanpro/depscout/internal/report"
	"github.com/k0styanpro/depscout/internal/scan"
	"github.com/spf13/cobra"
)

type Scanner interface {
	Scan(ctx context.Context, options scan.Options) (model.Report, error)
}

type ExitError struct {
	Code int
	Err  error
}

func (e ExitError) Error() string {
	if e.Err != nil {
		return e.Err.Error()
	}
	return fmt.Sprintf("exit code %d", e.Code)
}

func (e ExitError) Unwrap() error {
	return e.Err
}

func newScanCommand(scanner Scanner) *cobra.Command {
	var dir string
	var jsonOutput bool
	var failOn string
	var timeout time.Duration
	var githubTokenEnv string

	cmd := &cobra.Command{
		Use:           "scan",
		Short:         "Scan Go module dependencies",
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

			if jsonOutput {
				rendered, err := report.RenderJSON(result)
				if err != nil {
					return ExitError{Code: 2, Err: err}
				}
				fmt.Fprint(cmd.OutOrStdout(), rendered)
			} else {
				fmt.Fprint(cmd.OutOrStdout(), report.RenderText(result))
			}

			threshold, err := parseRiskThreshold(failOn)
			if err != nil {
				return ExitError{Code: 2, Err: err}
			}
			if threshold != "" && reportMeetsThreshold(result, threshold) {
				return ExitError{Code: 1}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&dir, "dir", ".", "Go module directory to scan")
	cmd.Flags().BoolVar(&jsonOutput, "json", false, "write JSON report")
	cmd.Flags().StringVar(&failOn, "fail-on", "", "fail when risk is at least one of: low, medium, high, critical")
	cmd.Flags().DurationVar(&timeout, "timeout", 30*time.Second, "scan timeout")
	cmd.Flags().StringVar(&githubTokenEnv, "github-token-env", "GITHUB_TOKEN", "environment variable containing a GitHub token")
	return cmd
}

func parseRiskThreshold(value string) (model.RiskLevel, error) {
	switch strings.ToLower(value) {
	case "":
		return "", nil
	case "low":
		return model.RiskLow, nil
	case "medium":
		return model.RiskMedium, nil
	case "high":
		return model.RiskHigh, nil
	case "critical":
		return model.RiskCritical, nil
	default:
		return "", fmt.Errorf("invalid --fail-on value %q", value)
	}
}

func reportMeetsThreshold(result model.Report, threshold model.RiskLevel) bool {
	for _, finding := range result.Modules {
		if model.RiskRank(finding.Risk) >= model.RiskRank(threshold) {
			return true
		}
	}
	return false
}
