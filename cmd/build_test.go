package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildEmptyProject(t *testing.T) {
	for _, directoriesExist := range []bool{false, true} {
		name := "missing directories"
		if directoriesExist {
			name = "empty directories"
		}
		t.Run(name, func(t *testing.T) {
			root := t.TempDir()
			t.Chdir(root)
			t.Setenv("PATH", root)
			t.Setenv("ADOCSLIDES_NATIVE", "")
			if directoriesExist {
				for _, dir := range []string{"slides", "notes"} {
					if err := os.Mkdir(dir, 0o755); err != nil {
						t.Fatal(err)
					}
				}
			}

			if err := runBuild(); err != nil {
				t.Fatalf("build empty project: %v", err)
			}
			index, err := os.ReadFile(filepath.Join("dist", "index.html"))
			if err != nil {
				t.Fatal(err)
			}
			for _, text := range []string{"No presentations yet.", "No notes yet."} {
				if !strings.Contains(string(index), text) {
					t.Errorf("index is missing %q", text)
				}
			}
		})
	}
}
