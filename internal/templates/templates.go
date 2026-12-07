package templates

import (
	"embed"
	"io/fs"
	"os"
	"path/filepath"
)

//go:embed all:files
var files embed.FS

type Result struct {
	Created []string
	Skipped []string
}

func WriteTo(dst string, force bool) (Result, error) {
	var res Result

	root, err := fs.Sub(files, "files")
	if err != nil {
		return res, err
	}

	err = fs.WalkDir(root, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		target := filepath.Join(dst, path)

		if d.IsDir() {
			return os.MkdirAll(target, 0o755)
		}

		if _, err := os.Stat(target); err == nil && !force {
			res.Skipped = append(res.Skipped, path)
			return nil
		}

		data, err := fs.ReadFile(root, path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(target, data, 0o644); err != nil {
			return err
		}

		res.Created = append(res.Created, path)
		return nil
	})

	return res, err
}