package cmd

import (
	"fmt"
	"os"

	"github.com/adyanmidzic08/adocslides/internal/templates"
	"github.com/spf13/cobra"
)

var initForce bool

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Set up config and example slides in the current directory",
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("could not get current directory: %w", err)
		}

		res, err := templates.WriteTo(dir, initForce)
		if err != nil {
			return fmt.Errorf("could not create files: %w", err)
		}

		for _, f := range res.Created {
			fmt.Println("  created:", f)
		}
		for _, f := range res.Skipped {
			fmt.Println("  skipped:", f, "(already exists, use --force to overwrite)")
		}

		fmt.Println("\nNext steps:")
		fmt.Println("  adocslides build")
		fmt.Println("\nTo publish on every push, set Settings → Pages → Source: GitHub Actions")
		fmt.Println("and push to main. .github/workflows/slides.yml does the rest.")
		return nil
	},
}

func init() {
	initCmd.Flags().BoolVarP(&initForce, "force", "f", false, "overwrite existing files")
	rootCmd.AddCommand(initCmd)
}