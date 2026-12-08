# adocslides

[![CI](https://github.com/AdyanMidzic08/adocslides/actions/workflows/ci.yml/badge.svg)](https://github.com/AdyanMidzic08/adocslides/actions/workflows/ci.yml)
[![Release](https://img.shields.io/github/v/release/AdyanMidzic08/adocslides)](https://github.com/AdyanMidzic08/adocslides/releases)

![Demo](docs/demo.gif)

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
10. [Troubleshooting](#10-troubleshooting)
11. [License](#11-license)

---

## 1. Overview

**adocslides** is a command-line tool written in Go that turns plain-text [AsciiDoc](https://asciidoc.org/) files into [reveal.js](https://revealjs.com/) slide decks. You write your slides in a simple text format, preview them in the browser with live rebuilds, and publish them to GitHub Pages with a single command.

### Key Features

- **Write slides as text**: Every presentation is a single `.adoc` file that is easy to read, diff and version with Git.
- **One-command setup**: `init` scaffolds a ready-to-use project, `new` creates a presentation from a template.
- **Live preview**: `serve` starts a local web server and rebuilds automatically whenever an `.adoc` file changes.
- **Automatic index page**: Every build generates an `index.html` that links to all of your presentations and notes.
- **Lecture notes**: Drop `.adoc` files in `notes/` and they are rendered as full HTML documents (with TOC) alongside your slides. Images go in `notes/images/` and are referenced with `image::name.png[]`.
- **Automatic publishing**: A GitHub Action builds and deploys your slides on every `git push`. `publish` remains available for manual deploys.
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
2.  **Render**: It runs `asciidoctor-revealjs` in the `asciidoctor/docker-asciidoctor` container (pinned to a fixed version). Your project directory is mounted into the container, and reveal.js is loaded from the jsDelivr CDN.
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

- [Docker](https://docs.docker.com/get-docker/) (installed and running) to render slides
- [Git](https://git-scm.com/) to publish slides

### Installation

**Prebuilt binary (recommended):** download the archive for your system (Linux, macOS, Windows; amd64 and arm64) from the [releases page](https://github.com/AdyanMidzic08/adocslides/releases), unpack it and put `adocslides` on your `PATH`.

**With Go** (1.27 or higher):

```bash
go install github.com/adyanmidzic08/adocslides@latest
```

**From source:**

```bash
git clone https://github.com/AdyanMidzic08/adocslides.git
cd adocslides
go build -o bin/adocslides .
```

Verify the installation with `adocslides --version`.

---

## 7. Usage

### Quick Start

```bash
mkdir my-talks && cd my-talks
adocslides init                      # creates config, slides/example.adoc and the Pages workflow
adocslides new "My First Talk"       # creates slides/my-first-talk.adoc
adocslides serve                     # preview at http://localhost:8080
```

### Commands

| Command                    | Description                                                        |
| -------------------------- | ------------------------------------------------------------------ |
| `adocslides init`          | Sets up config, example slides and a GitHub Actions workflow       |
| `adocslides new "<title>"` | Creates a new presentation in the source directory                 |
| `adocslides build`         | Renders all slides and notes, writes an `index.html`               |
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

### Automatically with the GitHub Action (recommended)

`adocslides init` creates `.github/workflows/slides.yml` and sets up everything you need. Then push your project to GitHub:

```bash
git init
git add .
git commit -m "init"
gh repo create <name> --public --source=. --remote=origin --push
```

Then set **Settings → Pages → Source: GitHub Actions** once — every push to `main` builds and deploys automatically.

To add this workflow to an existing project manually:

```yaml
name: Slides
on:
  push:
    branches: [main]
permissions:
  contents: read
  pages: write
  id-token: write
jobs:
  slides:
    runs-on: ubuntu-latest
    environment:
      name: github-pages
      url: ${{ steps.slides.outputs.page_url }}
    steps:
      - uses: actions/checkout@v5
      - id: slides
        uses: adyanmidzic08/adocslides@v1
```

Then set **Settings → Pages → Source: GitHub Actions** once. Every push to `main` builds and deploys your slides; no local `publish` needed.

> **New project?** Use `adocslides init` — it creates the workflow for you. Then follow the `git init` / `gh repo create` steps above.

| Input     | Default | Description                                         |
| --------- | ------- | --------------------------------------------------- |
| `output`  | `dist`  | Output directory, must match `output` in the config |
| `publish` | `true`  | Set to `false` to only build                        |

The action runs the image `ghcr.io/adyanmidzic08/adocslides`, which has a fixed version per release (`1.0.0`, `1.0`, `1`). There is no `latest` tag, so a new Asciidoctor release cannot break your build.

### Manually from your machine

1.  Make sure your project is a Git repository with a GitHub remote called `origin`.
2.  Run `adocslides build` and then `adocslides publish`.
3.  On your first publish, set **Settings → Pages → Source: Deploy from a branch → `gh-pages` / (root)**.

Your slides are then available at `https://<username>.github.io/<repository>/`.

> **Note:** `publish` force-pushes to the `gh-pages` branch and replaces its contents on every run. Do not keep anything else on that branch.

---

## 10. Troubleshooting

| Problem | Solution |
| ------- | -------- |
| `docker is not installed` | Install [Docker](https://docs.docker.com/get-docker/). |
| `docker is installed but not running` | Start Docker Desktop, run `colima start` or `sudo systemctl start docker`. |
| `no .adoc files found in slides` | Run `adocslides init` or check `source` in `.adocslides.yaml`. |
| Slides show a white screen | The `reveal_version` does not match the converter. Use the default from the config section. |
| `could not write index.html: ... permission denied` (Linux) | `dist/` was created by an older version as root. Remove it once with `sudo rm -rf dist` and build again.|
| `serve` fails with "address already in use" | Pick another port: `adocslides serve -p 3000`. |
| Action fails with `manifest unknown` / `denied` | The image tag does not exist or the ghcr.io package is private. Use a released tag like `@v1`. |
| Action deploy fails with 404 / "Pages not enabled" | Set **Settings → Pages → Source: GitHub Actions**. |
| `publish` fails with `no git remote 'origin'` | Run `git remote add origin <url>`. |

---

## 11. License

This project is licensed under the [MIT License](LICENSE).
