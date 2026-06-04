package cli

import "github.com/spf13/cobra"

func newScanCommand(_ any) *cobra.Command {
	return &cobra.Command{
		Use:   "scan",
		Short: "Scan Go module dependencies",
		RunE: func(cmd *cobra.Command, args []string) error {
			return nil
		},
	}
}
