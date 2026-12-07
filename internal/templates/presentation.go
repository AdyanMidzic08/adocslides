package templates

import (
	"fmt"
	"regexp"
	"strings"
)

var nonAlnum = regexp.MustCompile(`[^a-z0-9]+`)

// "My First Talk!" → "my-first-talk"
func Slugify(title string) string {
	s := strings.ToLower(title)
	s = nonAlnum.ReplaceAllString(s, "-")
	return strings.Trim(s, "-")
}

// Presentation erzeugt den Inhalt einer neuen Präsentation.
func Presentation(title string) string {
	return fmt.Sprintf(`= %s

== First slide

Start writing here.

== Second slide

* Point one
* Point two
`, title)
}