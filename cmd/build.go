package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command {
	Use: "build",
	Short: "Render all .adoc files to the output directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("build: not implemented yet")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}

