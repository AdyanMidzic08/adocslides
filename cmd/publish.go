package cmd

import (
	"github.com/adyanmidzic08/adocslides/internal/publish"
	"github.com/spf13/cobra"
)

var publishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Publish the output directory to GitHub Pages",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := publish.Push(); err != nil {
			return err
		}
		return nil
	},
}

func init() {
	rootCmd.AddCommand(publishCmd)
}