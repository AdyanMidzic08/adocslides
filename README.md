# adocslides

## Table of Contents

1.  [Overview](#1-overview)
2.  [Why adocslides](#2-why-adocslides)
3.  [How It Works](#3-how-it-works)
4.  [Technical Architecture](#4-technical-architecture)
5.  [Project Structure](#5-project-structure)
6.  [Getting Started](#6-getting-started)
7.  [Usage](#7-usage)
8.  [Configuration](#8-configuration)
9.  [Publishing to GitHub Pages](#9-publishing-to-github-pages)
10. [License](#10-license)

---

## 1. Overview

**adocslides** is a command-line tool written in Go that turns plain-text [AsciiDoc](https://asciidoc.org/) files into [reveal.js](https://revealjs.com/) slide decks. You write your slides in a simple text format, preview them in the browser with live rebuilds, and publish them to GitHub Pages with a single command.

### Key Features

- **Write slides as text**: Every presentation is a single `.adoc` file that is easy to read, diff and version with Git.
- **One-command setup**: `init` scaffolds a ready-to-use project, `new` creates a presentation from a template.
- **Live preview**: `serve` starts a local web server and rebuilds automatically whenever an `.adoc` file changes.
- **Automatic index page**: Every build generates an `index.html` that links to all of your presentations.
- **One-command publishing**: `publish` deploys the rendered slides to the `gh-pages` branch of your repository.
- **No toolchain to install**: Rendering runs inside the official Asciidoctor Docker image, so Ruby and Asciidoctor never touch your machine.

---

## 2. Why adocslides

Slide tools like PowerPoint or Google Slides lock your content into binary files or online editors. adocslides treats presentations like code:

- **Version control friendly**: Slides are plain text, so every change shows up as a clean Git diff and can be reviewed in a pull request.
- **Focus on content**: You write structure (`==` for a new slide, `*` for bullet points) and the theme takes care of the layout.
- **Reproducible builds**: Rendering always uses the same Docker image and a pinned reveal.js version, so the output looks the same on every machine.
- **Free hosting**: Decks are static HTML files that are served for free by GitHub Pages.
- **Single binary**: The CLI is one Go executable without runtime dependencies besides Docker and Git.
- **Fast feedback**: File changes are debounced and trigger a rebuild within moments, so you see your edits almost immediately.

---

## 3. How It Works

```text
slides/*.adoc ──► adocslides build ──► Docker (asciidoctor-revealjs) ──► dist/*.html
                                                                      └─► dist/index.html
dist/ ──► adocslides publish ──► gh-pages branch ──► GitHub Pages
```

1.  **Find**: `build` searches the source directory (default `slides/`) for all `.adoc` files.
2.  **Render**: It runs `asciidoctor-revealjs` in the `asciidoctor/docker-asciidoctor` container. Your project directory is mounted into the container, and reveal.js is loaded from the jsDelivr CDN.
3.  **Index**: The title of each presentation is read from its first line (`= Title`) and an `index.html` linking all decks is written to the output directory (default `dist/`).
4.  **Serve**: `serve` runs a build, serves `dist/` on `localhost` and watches the source directory. Each change to an `.adoc` file triggers a new build.
5.  **Publish**: `publish` copies `dist/` into a temporary Git repository, adds a `.nojekyll` file and force-pushes it to the `gh-pages` branch of your `origin` remote.

---

## 4. Technical Architecture

- **Language**: Go
- **CLI Framework**: [Cobra](https://github.com/spf13/cobra)
- **Configuration**: YAML via `gopkg.in/yaml.v3`
- **File Watching**: [fsnotify](https://github.com/fsnotify/fsnotify)
- **Rendering**: [Asciidoctor reveal.js](https://docs.asciidoctor.org/reveal.js-converter/latest/) inside Docker
- **Presentation Framework**: [reveal.js](https://revealjs.com/) (via CDN)
- **Deployment**: Git and GitHub Pages

---

## 5. Project Structure

```text
.
├── main.go                  # Entry point
├── cmd/                     # CLI commands (Cobra)
│   ├── root.go              # Root command and version
│   ├── init.go              # adocslides init
│   ├── new.go               # adocslides new
│   ├── build.go             # adocslides build
│   ├── serve.go             # adocslides serve
│   └── publish.go           # adocslides publish
├── internal/
│   ├── config/              # Loads .adocslides.yaml and defaults
│   ├── docker/              # Checks for Docker and runs the Asciidoctor container
│   ├── render/              # Finds .adoc files and writes index.html
│   ├── server/              # Local HTTP file server
│   ├── watcher/             # Watches the source directory for changes
│   ├── publish/             # Deploys the output directory to gh-pages
│   └── templates/           # Embedded starter files and presentation template
└── examples/demo/           # Example project with source and rendered output
```

---

## 6. Getting Started

### Prerequisites

- [Go](https://go.dev/dl/) (version 1.27 or higher) to build the CLI
- [Docker](https://docs.docker.com/get-docker/) (installed and running) to render slides
- [Git](https://git-scm.com/) to publish slides

### Installation

1.  Clone the repository:

    ```bash
    git clone https://github.com/AdyanMidzic08/adocslides.git
    cd adocslides
    ```

2.  Install the CLI:

    ```bash
    go install .
    ```

    Alternatively, build a local binary with `go build -o bin/adocslides .`

3.  Verify the installation:

    ```bash
    adocslides --version
    ```

---

## 7. Usage

### Quick Start

```bash
mkdir my-talks && cd my-talks
adocslides init                      # creates slides/example.adoc
adocslides new "My First Talk"       # creates slides/my-first-talk.adoc
adocslides serve                     # preview at http://localhost:8080
```

### Commands

| Command                    | Description                                                        |
| -------------------------- | ------------------------------------------------------------------ |
| `adocslides init`          | Sets up example slides in the current directory                    |
| `adocslides new "<title>"` | Creates a new presentation in the source directory                 |
| `adocslides build`         | Renders all `.adoc` files and writes an `index.html`               |
| `adocslides serve`         | Builds, serves the output locally and rebuilds on every change     |
| `adocslides publish`       | Deploys the output directory to GitHub Pages (run `build` first)   |

### Flags

| Flag            | Command        | Description                                  |
| --------------- | -------------- | -------------------------------------------- |
| `-f`, `--force` | `init`, `new`  | Overwrite existing files                     |
| `-p`, `--port`  | `serve`        | Port for the local server (default: `8080`)  |

### Writing Slides

A presentation is a regular AsciiDoc file. The document title becomes the title slide, and every level-2 heading starts a new slide:

```asciidoc
= My First Talk

== First slide

Start writing here.

== Second slide

* Point one
* Point two
```

See the [Asciidoctor reveal.js documentation](https://docs.asciidoctor.org/reveal.js-converter/latest/) for vertical slides, speaker notes, fragments and more.

---

## 8. Configuration

adocslides works without any configuration. To change the defaults, create a `.adocslides.yaml` file in your project directory:

```yaml
source: slides          # directory with your .adoc files
output: dist            # directory for the rendered HTML
theme: black            # reveal.js theme (black, white, league, sky, ...)
reveal_version: 5.1.0   # reveal.js version loaded from the CDN
```

All keys are optional. Missing keys fall back to the values shown above.

---

## 9. Publishing to GitHub Pages

1.  Make sure your project is a Git repository with a GitHub remote called `origin`.
2.  Run:

    ```bash
    adocslides build
    adocslides publish
    ```

3.  On your first publish, enable GitHub Pages in your repository:
    **Settings → Pages → Branch: `gh-pages` / (root)**

Your slides are then available at `https://<username>.github.io/<repository>/`.

> **Note:** `publish` force-pushes to the `gh-pages` branch and replaces its contents on every run. Do not keep anything else on that branch.

---

## 10. License

This project is licensed under the [MIT License](LICENSE).
