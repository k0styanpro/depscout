package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/k0styanpro/depscout/internal/cli"
)

var (
	version = "dev"
	commit  = "none"
	date    = "unknown"
)

func main() {
	metadata := currentBuildMetadata()
	cmd := cli.NewRootCommand(cli.WithVersion(metadata.version, metadata.commit, metadata.date))
	if err := cmd.Execute(); err != nil {
		var exitErr cli.ExitError
		if errors.As(err, &exitErr) {
			if exitErr.Err != nil {
				fmt.Fprintln(cmd.ErrOrStderr(), exitErr.Err)
			}
			os.Exit(exitErr.Code)
		}
		fmt.Fprintln(cmd.ErrOrStderr(), err)
		os.Exit(1)
	}
}
