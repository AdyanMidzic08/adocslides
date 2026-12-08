# My Slides

> Built with [adocslides](https://github.com/AdyanMidzic08/adocslides) — write slides in plain text, present anywhere.

## Writing slides

Each `.adoc` file in `slides/` becomes its own presentation.

```asciidoc
= Presentation Title       ← shown in the index

== First Slide             ← new slide with ==

Any text, *bold*, _italic_, `code`.

== Bullet Points

* Item one
* Item two
** Nested item

== Code Block

[source,go]
----
fmt.Println("Hello, world!")
----

== Two Columns

[.columns]
--
[.column]
Left side

[.column]
Right side
--

== Speaker Notes

Normal slide content.

[NOTE.speaker]
--
These notes are only visible in presenter mode (press S).
--
```

## Writing notes

Each `.adoc` file in `notes/` becomes a standalone HTML document — perfect for lecture notes, meeting minutes, or reference pages.

```asciidoc
= My Lecture Notes
:toc: left

== Topic One

Regular paragraphs, lists, tables and code blocks.
```

Create a new note with:

```bash
adocslides new --notes "My Topic"
```

Notes appear in the index below the presentations and are rendered with a table of contents on the left.

## Themes

Change the theme in `.adocslides.yaml`:

```yaml
theme: black
```

| Theme       | Look                          |
| ----------- | ----------------------------- |
| `black`     | Dark, high contrast (default) |
| `white`     | Clean, light background       |
| `league`    | Gray, bold headers            |
| `beige`     | Warm, paper-like              |
| `sky`       | Blue gradient                 |
| `night`     | Dark blue                     |
| `serif`     | Classic, typographic          |
| `simple`    | Minimal, no distractions      |
| `solarized` | Solarized color scheme        |
| `moon`      | Dark, muted tones             |
| `blood`     | Dark with red accents         |
| `dracula`   | Dark with purple accents      |

## Commands

| Command                        | What it does                           |
| ------------------------------ | -------------------------------------- |
| `adocslides build`             | Render all slides and notes to `dist/` |
| `adocslides serve`             | Live preview at http://localhost:8080  |
| `adocslides new "Title"`       | Create a new slide file                |
| `adocslides new --notes "Title"` | Create a new note file               |
| `adocslides publish`           | Deploy manually to GitHub Pages        |

## Publishing

Run `setup.sh` once to create the GitHub repo and enable Pages automatically:

```bash
bash setup.sh
# or with a custom name:
bash setup.sh my-repo-name
```

After that, every `git push` to `main` builds and deploys your slides automatically.

Your slides will be live at `https://<username>.github.io/<repository>/`.

📖 **Full documentation:** https://github.com/AdyanMidzic08/adocslides

---

Created by [AdyanMidzic](https://github.com/AdyanMidzic08) — have fun presenting! 🎉
