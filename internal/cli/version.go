package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newVersionCommand(config rootConfig) *cobra.Command {
	return &cobra.Command{
		Use:           "version",
		Short:         "Print version information",
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintln(cmd.OutOrStdout(), formatVersion(config))
			return nil
		},
	}
}

func formatVersion(config rootConfig) string {
	return fmt.Sprintf("depscout %s (commit %s, built %s)", config.version, config.commit, config.date)
}
