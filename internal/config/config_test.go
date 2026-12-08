package config

import (
	"os"
	"path/filepath"
	"testing"
)

func write(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), FileName)
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestLoadMissingFileUsesDefaults(t *testing.T) {
	cfg, err := Load(filepath.Join(t.TempDir(), FileName))
	if err != nil {
		t.Fatal(err)
	}
	if cfg != Default() {
		t.Errorf("got %+v, want defaults", cfg)
	}
}

func TestLoadOverridesOnlyGivenKeys(t *testing.T) {
	cfg, err := Load(write(t, "theme: white\noutput: public\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := Default()
	want.Theme = "white"
	want.OutputDir = "public"
	if cfg != want {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadAllKeys(t *testing.T) {
	cfg, err := Load(write(t, "source: talks\noutput: out\ntheme: sky\nreveal_version: 4.6.0\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := Config{SourceDir: "talks", NotesDir: "notes", OutputDir: "out", Theme: "sky", RevealVersion: "4.6.0"}
	if cfg != want {
		t.Errorf("got %+v, want %+v", cfg, want)
	}
}

func TestLoadInvalidYAML(t *testing.T) {
	if _, err := Load(write(t, "theme: [unclosed\n")); err == nil {
		t.Error("expected an error for invalid YAML")
	}
}
