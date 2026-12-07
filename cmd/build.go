package cmd

import (
	"fmt"

	"github.com/adyanmidzic08/adocslides/internal/config"
	"github.com/adyanmidzic08/adocslides/internal/render"
	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command {
	Use: "build",
	Short: "Render all .adoc files to the output directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(config.FileName)

		if err != nil {
			return fmt.Errorf("Could not load config: %w",err)
		}

		files, err := render.FindAdocFiles(cfg.SourceDir)
		if(err != nil) {
			return fmt.Errorf("could not search %s: %w", cfg.SourceDir, err)
		}

		if len(files) == 0 {
			return fmt.Errorf("no .adoc files found in %s",cfg.SourceDir)
		}

		for _, f := range files {
			fmt.Println("found:", f)
		}

		return nil
	},
}

func init() {
	rootCmd.AddCommand(buildCmd)
}

