package cmd

import (
	"fmt"
	"os"

	"github.com/adyanmidzic08/adocslides/internal/config"
	"github.com/adyanmidzic08/adocslides/internal/docker"
	"github.com/adyanmidzic08/adocslides/internal/render"
	"github.com/spf13/cobra"
)

var buildCmd = &cobra.Command{
	Use:   "build",
	Short: "Render all .adoc files to the output directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		return runBuild()
	},
}

func runBuild() error {
	cfg, err := config.Load(config.FileName)
	if err != nil {
		return fmt.Errorf("could not load config: %w", err)
	}

	if err := docker.Check(); err != nil {
		return err
	}

	files, err := render.FindAdocFiles(cfg.SourceDir)
	if err != nil {
		return fmt.Errorf("could not search %s: %w", cfg.SourceDir, err)
	}
	if len(files) == 0 {
		return fmt.Errorf("no .adoc files found in %s", cfg.SourceDir)
	}

	workDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("could not get current directory: %w", err)
	}

	dockerArgs := []string{
		"asciidoctor-revealjs",
		"-a", "revealjsdir=https://cdn.jsdelivr.net/npm/reveal.js@" + cfg.RevealVersion,
		"-a", "revealjs_theme=" + cfg.Theme,
		"-R", cfg.SourceDir,
		"-D", cfg.OutputDir,
	}
	dockerArgs = append(dockerArgs, files...)

	fmt.Printf("rendering %d file(s)...\n", len(files))
	if err := docker.Run(workDir, dockerArgs...); err != nil {
		return fmt.Errorf("rendering failed: %w", err)
	}

	list, err := render.Collect(cfg.SourceDir, files)
	if err != nil {
		return fmt.Errorf("could not collect presentations: %w", err)
	}
	if err := render.WriteIndex(cfg.OutputDir, list); err != nil {
		return fmt.Errorf("could not write index.html: %w", err)
	}

	fmt.Printf("done: %d presentation(s) written to %s/\n", len(list), cfg.OutputDir)
	return nil
}

func init() {
	rootCmd.AddCommand(buildCmd)
}