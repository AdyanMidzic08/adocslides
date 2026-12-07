package publish

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func GhPages(dir string) error {
	remote, err := gitOutput("remote", "get-url", "origin")
	if err != nil {
		return errors.New("no git remote 'origin' found, is this a GitHub repository?")
	}

	tmp, err := os.MkdirTemp("", "adocslides-publish-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	if err := os.CopyFS(tmp, os.DirFS(dir)); err != nil {
		return fmt.Errorf("could not copy %s: %w", dir, err)
	}

	// verhindert, dass GitHub Pages die Dateien mit Jekyll verarbeitet
	if err := os.WriteFile(filepath.Join(tmp, ".nojekyll"), nil, 0o644); err != nil {
		return err
	}

	steps := [][]string{
		{"init", "-b", "gh-pages"},
		{"add", "."},
		{"commit", "-m", "Publish slides"},
		{"push", "--force", remote, "gh-pages"},
	}

	for _, step := range steps {
		if err := git(tmp, step...); err != nil {
			return fmt.Errorf("git %s failed: %w", step[0], err)
		}
	}
	return nil
}

// git führt einen git-Befehl im Ordner dir aus und zeigt die Ausgabe an.
func git(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

// gitOutput führt einen git-Befehl aus und gibt seine Ausgabe als Text zurück.
func gitOutput(args ...string) (string, error) {
	out, err := exec.Command("git", args...).Output()
	return strings.TrimSpace(string(out)), err
}