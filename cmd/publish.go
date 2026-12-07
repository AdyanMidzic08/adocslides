package cmd

import (
	"fmt"
	"os"

	"github.com/adyanmidzic08/adocslides/internal/config"
	"github.com/adyanmidzic08/adocslides/internal/publish"
	"github.com/spf13/cobra"
)

var publishCmd = &cobra.Command{
	Use:   "publish",
	Short: "Publish the output directory to GitHub Pages",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(config.FileName)
		if err != nil {
			return fmt.Errorf("could not load config: %w", err)
		}

		if _, err := os.Stat(cfg.OutputDir); err != nil {
			return fmt.Errorf("%s not found, run 'adocslides build' first", cfg.OutputDir)
		}

		fmt.Printf("publishing %s/ to gh-pages...\n", cfg.OutputDir)

		if err := publish.GhPages(cfg.OutputDir); err != nil {
			return err
		}

		fmt.Println("\ndone! If this is your first publish, enable GitHub Pages:")
		fmt.Println("  Repository → Settings → Pages → Branch: gh-pages / (root)")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(publishCmd)
}