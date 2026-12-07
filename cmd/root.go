package cmd

import (
	"fmt"
	"os"
	"github.com/spf13/cobra"
)

var version = "dev"

var rootCmd = &cobra.Command {
	Use: "adocslides",
	Short: "Turn AsciiDoc into reaveal.js slides decks",
	Version: version,
	SilenceUsage: true,
	SilenceErrors: true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr,err)
		os.Exit(1)
	}
}

