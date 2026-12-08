package cmd

import (
	"fmt"

	"github.com/adyanmidzic08/adocslides/internal/config"
	"github.com/adyanmidzic08/adocslides/internal/server"
	"github.com/adyanmidzic08/adocslides/internal/watcher"
	"github.com/spf13/cobra"
)

var servePort int

var serveCmd = &cobra.Command{
	Use:   "serve",
	Short: "Preview slides and notes locally, rebuild and reload the browser on changes",
	RunE: func(cmd *cobra.Command, args []string) error {
		if err := runBuild(); err != nil {
			return err
		}

		cfg, err := config.Load(config.FileName)
		if err != nil {
			return fmt.Errorf("could not load config: %w", err)
		}

		go func() {
			err := watcher.Watch([]string{cfg.SourceDir, cfg.NotesDir}, func() {
				fmt.Println("\nchange detected, rebuilding...")
				if err := runBuild(); err != nil {
					fmt.Println("build failed:", err)
					return
				}
				server.Reload()
			})
			if err != nil {
				fmt.Println("watcher stopped:", err)
			}
		}()

		fmt.Printf("\nserving on http://localhost:%d (press Ctrl+C to stop)\n", servePort)
		return server.Serve(cfg.OutputDir, servePort)
	},
}

func init() {
	serveCmd.Flags().IntVarP(&servePort, "port", "p", 8080, "port for the local server")
	rootCmd.AddCommand(serveCmd)
}