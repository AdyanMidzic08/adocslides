package templates

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestSlugify(t *testing.T) {
	tests := map[string]string{
		"My First Talk!":  "my-first-talk",
		"  Go & Docker  ": "go-docker",
		"Already-a-slug":  "already-a-slug",
		"Version 2.0":     "version-2-0",
		"Übersicht":       "bersicht",
		"!!!":             "",
		"":                "",
	}
	for in, want := range tests {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestWriteTo(t *testing.T) {
	dir := t.TempDir()
	want := []string{".adocslides.yaml", ".gitignore", ".github/workflows/slides.yml", "README.md", "notes/example.adoc", "notes/images/.gitkeep", "setup.sh", "slides/example.adoc"}

	res, err := WriteTo(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range want {
		if !slices.Contains(res.Created, f) {
			t.Errorf("first run: %s not created, got %v", f, res.Created)
		}
		if _, err := os.Stat(filepath.Join(dir, f)); err != nil {
			t.Errorf("%s missing on disk: %v", f, err)
		}
	}

	// second run must not overwrite user changes
	cfg := filepath.Join(dir, ".adocslides.yaml")
	os.WriteFile(cfg, []byte("mine"), 0o644)

	res, err = WriteTo(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Created) != 0 || len(res.Skipped) != len(want) {
		t.Errorf("second run: created %v, skipped %v", res.Created, res.Skipped)
	}
	if data, _ := os.ReadFile(cfg); string(data) != "mine" {
		t.Error("existing file was overwritten without force")
	}

	res, err = WriteTo(dir, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(res.Created) != len(want) {
		t.Errorf("force run: created %v", res.Created)
	}
	if data, _ := os.ReadFile(cfg); string(data) == "mine" {
		t.Error("force did not overwrite")
	}
}
