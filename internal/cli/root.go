package cli

import "github.com/spf13/cobra"

type RootOption func(*rootConfig)

type rootConfig struct {
	version string
	commit  string
	date    string
}

func WithVersion(version string, commit string, date string) RootOption {
	return func(config *rootConfig) {
		config.version = version
		config.commit = commit
		config.date = date
	}
}

func NewRootCommand(options ...RootOption) *cobra.Command {
	config := rootConfig{
		version: "dev",
		commit:  "none",
		date:    "unknown",
	}
	for _, option := range options {
		option(&config)
	}

	cmd := &cobra.Command{
		Use:           "depscout",
		Short:         "Explain Go dependency health risks",
		Version:       formatVersion(config),
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	cmd.SetVersionTemplate("{{.Version}}\n")

	cmd.AddCommand(newScanCommand(nil))
	cmd.AddCommand(newExplainCommand(nil))
	cmd.AddCommand(newVersionCommand(config))
	return cmd
}
