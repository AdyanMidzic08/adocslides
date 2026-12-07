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

var newCmd = &cobra.Command{
	Use:   "new [title]",
	Short: "Create a new presentation",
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

		path := filepath.Join(cfg.SourceDir, slug+".adoc")

		if _, err := os.Stat(path); err == nil && !newForce {
			return fmt.Errorf("%s already exists, use --force to overwrite", path)
		}

		if err := os.MkdirAll(cfg.SourceDir, 0o755); err != nil {
			return fmt.Errorf("could not create %s: %w", cfg.SourceDir, err)
		}

		content := templates.Presentation(title)
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			return fmt.Errorf("could not write %s: %w", path, err)
		}

		fmt.Println("  created:", path)
		fmt.Println("\nNext steps:")
		fmt.Println("  edit", path)
		fmt.Println("  adocslides build")
		return nil
	},
}

func init() {
	newCmd.Flags().BoolVarP(&newForce, "force", "f", false, "overwrite an existing presentation")
	rootCmd.AddCommand(newCmd)
}