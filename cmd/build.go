package cmd

import (
	"fmt"
	"os"
	"path/filepath"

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

	files, err := render.FindAdocFiles(cfg.SourceDir)
	if err != nil {
		return fmt.Errorf("could not search %s: %w", cfg.SourceDir, err)
	}
	noteFiles, err := render.FindAdocFiles(cfg.NotesDir)
	if err != nil {
		return fmt.Errorf("could not search %s: %w", cfg.NotesDir, err)
	}
	if len(files) > 0 || len(noteFiles) > 0 {
		if err := docker.Check(); err != nil {
			return err
		}
	}

	workDir, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("could not get current directory: %w", err)
	}

	if err := os.MkdirAll(cfg.OutputDir, 0o755); err != nil {
		return fmt.Errorf("could not create output dir: %w", err)
	}

	if len(files) > 0 {
		dockerArgs := []string{
			"asciidoctor-revealjs",
			"-a", "revealjsdir=https://cdn.jsdelivr.net/npm/reveal.js@" + cfg.RevealVersion,
			"-a", "revealjs_theme=" + cfg.Theme,
			// keep the current slide in the URL so a reload stays on it
			"-a", "revealjs_hash=true",
			"-R", cfg.SourceDir,
			"-D", cfg.OutputDir,
		}
		dockerArgs = append(dockerArgs, files...)

		fmt.Printf("rendering %d presentation(s)...\n", len(files))
		if err := docker.Run(workDir, dockerArgs...); err != nil {
			return fmt.Errorf("rendering failed: %w", err)
		}
	}

	presentations, err := render.Collect(cfg.SourceDir, files)
	if err != nil {
		return fmt.Errorf("could not collect presentations: %w", err)
	}

	// render notes if the notes directory exists and contains .adoc files
	var notes []render.Presentation
	if len(noteFiles) > 0 {
		notesOut := filepath.Join(cfg.OutputDir, "notes")
		if err := os.MkdirAll(notesOut, 0o755); err != nil {
			return fmt.Errorf("could not create notes output dir: %w", err)
		}
		noteArgs := []string{"asciidoctor", "-R", cfg.NotesDir, "-D", notesOut}
		noteArgs = append(noteArgs, noteFiles...)
		fmt.Printf("rendering %d note(s)...\n", len(noteFiles))
		if err := docker.Run(workDir, noteArgs...); err != nil {
			return fmt.Errorf("notes rendering failed: %w", err)
		}
		notes, err = render.Collect(cfg.NotesDir, noteFiles)
		if err != nil {
			return fmt.Errorf("could not collect notes: %w", err)
		}
		// asciidoctor does not copy images; ship notes/images next to the rendered HTML
		imgSrc := filepath.Join(cfg.NotesDir, "images")
		if _, err := os.Stat(imgSrc); err == nil {
			imgDst := filepath.Join(notesOut, "images")
			if err := os.RemoveAll(imgDst); err != nil {
				return fmt.Errorf("could not clear old note images: %w", err)
			}
			if err := os.CopyFS(imgDst, os.DirFS(imgSrc)); err != nil {
				return fmt.Errorf("could not copy note images: %w", err)
			}
		}
		for i := range notes {
			notes[i].Href = "notes/" + notes[i].Href
		}
	}

	if err := render.WriteIndex(cfg.OutputDir, presentations, notes); err != nil {
		return fmt.Errorf("could not write index.html: %w", err)
	}

	// copy README.md to dist/ so it is included in the GitHub Pages deployment
	if data, err := os.ReadFile("README.md"); err == nil {
		_ = os.WriteFile(filepath.Join(cfg.OutputDir, "README.md"), data, 0o644)
	}

	fmt.Printf("done: %d presentation(s), %d note(s) written to %s/\n", len(presentations), len(notes), cfg.OutputDir)
	return nil
}

func init() {
	rootCmd.AddCommand(buildCmd)
}
