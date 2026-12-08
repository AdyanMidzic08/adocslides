package render

import (
	"bufio"
	"html/template"
	"os"
	"path/filepath"
	"strings"
)

type Presentation struct {
	Title string
	Href  string
}

// Collect builds a Presentation list from a set of .adoc file paths.
func Collect(sourceDir string, files []string) ([]Presentation, error) {
	var list []Presentation

	for _, f := range files {
		rel, err := filepath.Rel(sourceDir, f)
		if err != nil {
			return nil, err
		}
		href := filepath.ToSlash(strings.TrimSuffix(rel, ".adoc") + ".html")
		list = append(list, Presentation{Title: readTitle(f, rel), Href: href})
	}

	return list, nil
}

// ReadTitle returns the first "= Title" line of an .adoc file, or the filename as fallback.
func ReadTitle(path string) string { return readTitle(path, filepath.Base(path)) }

func readTitle(path, fallback string) string {
	file, err := os.Open(path)
	if err != nil {
		return fallback
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if strings.HasPrefix(line, "= ") {
			return strings.TrimPrefix(line, "= ")
		}
	}
	return fallback
}

type indexData struct {
	Presentations []Presentation
	Notes         []Presentation
}

var indexTmpl = template.Must(template.New("index").Parse(`<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>Presentations</title>
<style>
  body { font-family: system-ui, sans-serif; max-width: 640px; margin: 4rem auto; padding: 0 1rem; color: #222; }
  ul { list-style: none; padding: 0; }
  li { margin: .5rem 0; }
  a { display: block; padding: .9rem 1rem; border: 1px solid #ddd; border-radius: 8px; text-decoration: none; color: inherit; }
  a:hover { background: #f5f5f5; }
</style>
</head>
<body>
<h1>Presentations</h1>
<ul>
{{range .Presentations}}  <li><a href="{{.Href}}">{{.Title}}</a></li>
{{end}}</ul>
{{if .Notes}}<h2>Notes</h2>
<ul>
{{range .Notes}}  <li><a href="{{.Href}}">{{.Title}}</a></li>
{{end}}</ul>{{end}}
</body>
</html>
`))

// WriteIndex writes index.html to the output directory.
func WriteIndex(outputDir string, presentations, notes []Presentation) error {
	f, err := os.Create(filepath.Join(outputDir, "index.html"))
	if err != nil {
		return err
	}
	defer f.Close()

	return indexTmpl.Execute(f, indexData{Presentations: presentations, Notes: notes})
}