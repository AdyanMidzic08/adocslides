package render

import (
	"os"
	"path/filepath"
	"testing"
)

func TestReadTitle(t *testing.T) {
	dir := t.TempDir()
	tests := []struct {
		name, content, want string
	}{
		{"title", "= My Talk\n\n== Slide\n", "My Talk"},
		{"leading comment and spaces", "// comment\n  = Indented Title  \n", "Indented Title"},
		{"slide heading is not a title", "== Only a slide\n", "fallback"},
		{"empty", "", "fallback"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := filepath.Join(dir, tt.name+".adoc")
			if err := os.WriteFile(path, []byte(tt.content), 0o644); err != nil {
				t.Fatal(err)
			}
			if got := readTitle(path, "fallback"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}

	if got := readTitle(filepath.Join(dir, "missing.adoc"), "fallback"); got != "fallback" {
		t.Errorf("missing file: got %q", got)
	}
}
