package cli

import "github.com/spf13/cobra"

func NewRootCommand() *cobra.Command {
	cmd := &cobra.Command{
		Use:           "depscout",
		Short:         "Explain Go dependency health risks",
		SilenceUsage:  true,
		SilenceErrors: true,
	}

	cmd.AddCommand(newScanCommand(nil))
	cmd.AddCommand(newExplainCommand(nil))
	return cmd
}
