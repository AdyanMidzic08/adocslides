package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/adyanmidzic08/adocslides/internal/config"
	"github.com/adyanmidzic08/adocslides/internal/templates"
	"github.com/spf13/cobra"
)

var newForce bool
var newNotes bool

var newCmd = &cobra.Command{
	Use:   "new [title]",
	Short: "Create a new presentation or note",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(config.FileName)
		if err != nil {
			return fmt.Errorf("could not load config: %w", err)
		}

		title := args[0]
		slug := templates.Slugify(title)
		if slug == "" {
			return errors.New("title must contain at least one letter or number")
		}

		dir := cfg.SourceDir
		content := templates.Presentation(title)
		if newNotes {
			dir = cfg.NotesDir
			content = templates.Note(title)
		}

		path := filepath.Join(dir, slug+".adoc")

		if _, err := os.Stat(path); err == nil && !newForce {
			return fmt.Errorf("%s already exists, use --force to overwrite", path)
		}

		if err := os.MkdirAll(dir, 0o755); err != nil {
			return fmt.Errorf("could not create %s: %w", dir, err)
		}
		if newNotes {
			if err := os.MkdirAll(filepath.Join(dir, "images"), 0o755); err != nil {
				return fmt.Errorf("could not create images folder: %w", err)
			}
		}

		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return fmt.Errorf("could not write %s: %w", path, err)
		}

		fmt.Println("  created:", path)
		fmt.Println("\nNext steps:")
		fmt.Println("  edit", path)
		if newNotes {
			fmt.Println("  put images in", filepath.Join(dir, "images"), "and use image::name.png[]")
		}
		fmt.Println("  adocslides build")
		return nil
	},
}

func init() {
	newCmd.Flags().BoolVarP(&newForce, "force", "f", false, "overwrite an existing file")
	newCmd.Flags().BoolVarP(&newNotes, "notes", "n", false, "create a note instead of a presentation")
	rootCmd.AddCommand(newCmd)
}