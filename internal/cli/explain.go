package cli

import "github.com/spf13/cobra"

func newExplainCommand(_ any) *cobra.Command {
	return &cobra.Command{
		Use:   "explain MODULE",
		Short: "Explain one dependency finding",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}
}
