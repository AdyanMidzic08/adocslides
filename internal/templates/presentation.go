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

// Presentation returns the content for a new .adoc file.
func Presentation(title string) string {
	return fmt.Sprintf(`= %s

== First slide

Start writing here.

== Second slide

* Point one
* Point two
`, title)
}

// Note returns the content for a new note .adoc file.
func Note(title string) string {
	return fmt.Sprintf(`= %s
:toc: left
:toclevels: 2
:imagesdir: images

== First Section

Start writing here.

== Second Section

* Bullet one
* Bullet two
`, title)
}