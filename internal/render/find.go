package render

import (
	"errors"
	"io/fs"
	"path/filepath"
	"strings"
)

func FindAdocFiles(dir string) ([]string, error) {
	var files []string

	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if path == dir && errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		if err != nil {
			return err
		}

		if !d.IsDir() && strings.HasSuffix(path, ".adoc") {
			files = append(files, path)
		}
		return nil

	})

	return files, err
}
