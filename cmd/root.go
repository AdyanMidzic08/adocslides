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
}

func Execute() {
	if error := rootCmd.Execute(); error != nil {
		fmt.Fprintln(os.Stderr,error)
		os.Exit(1)
	}
}

