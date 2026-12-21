# Kite

A fast, minimal static site generator written in Go. Transform Markdown files into beautiful, themed websites with zero dependencies at runtime.

<p>
  <img src="https://img.shields.io/github/v/release/HimanshuSardana/kite" alt="Latest release">
  <img src="https://img.shields.io/badge/Go-1.25+-00ADD8.svg" alt="Go Version">
</p>

![kite demo — install, init, build in milliseconds](demo.gif)

## Website

Docs and landing page live at **https://kite.himanshu.co** — source in [`website/`](website/) (built with kite itself).

## Installation

```bash
go install github.com/HimanshuSardana/kite@latest
```

## Updating

```bash
kite update         # download and install the latest release binary
kite update --check # just check whether an update is available
kite -v             # show the installed version
```

Releases are cut from `v*` git tags — pushing a tag builds version-stamped
binaries for Linux, macOS and Windows and publishes them on GitHub, which is
what `kite update` downloads (and checksum-verifies).

## Usage

### Initialize a New Blog

```bash
kite init
```

This interactive command walks you through:
- Blog name and site title
- Author information
- Theme selection
- Creates `content/`, `output/`, `themes/` directories
- Generates config and a sample post

### Build Your Site

```bash
kite build
```

Or specify a theme:

```bash
kite build gruvbox
```

### Preview Locally

```bash
kite serve
```

Visit `http://localhost:8000` to see your site.

### Static Files

Anything in `static/` is copied as-is to `output/` on every build
(favicons, images, `robots.txt`, extra CSS). `kite serve` watches it too.

### Drafts

`draft: true` in frontmatter hides a post from normal builds.
`kite build --drafts` / `kite serve --drafts` includes it for preview.

### Audio Snippets

Fence a clip URL with `audio`:

````md
```audio
/audio/clip.mp3
```
````

Place the file in `static/` so it is copied to `output/`. The block renders as
a native `<audio controls>` element; themes can style or enhance it.

### Feeds & Sitemap

Every build regenerates `feed.xml` and `sitemap.xml`, and adds an RSS
autodiscovery `<link>` to each page — no theme changes needed.

## Commands

| Command | Description |
|---------|-------------|
| `kite init` | Initialize a new blog project |
| `kite new hello.md` | Create a post with stamped frontmatter (`--draft` starts it as a draft) |
| `kite build` | Build the static site |
| `kite build <theme>` | Build with a specific theme |
| `kite serve` | Start local development server |
| `kite serve --port 8080` | Serve on custom port |
| `kite list-themes` | Show available themes |
| `kite check` | Check `output/` for broken internal links (exit 1 if any) |
| `kite version` / `kite -v` | Show the installed version |
| `kite update` | Self-update to the latest GitHub release (`--check` to dry-run, `--force` to reinstall) |

## Configuration

Edit `config.yaml` to customize your site:

```yaml
siteTitle: "Your Blog Name"
authorName: "Your Name"
authorRole: "Writer & Developer"
authorBio: "A short bio about yourself"
defaultTheme: "modern-light"
siteUrl: "https://your-domain.com"
```

## Themes

Kite comes with 13 built-in themes:
- modern-light
- modern-dark
- modern-dark-2
- modern-dark-catppuccin
- everforest
- gruvbox
- rose-pine
- terminal-gruvbox
- tufte
- magical
- notes — margin/floating table of contents, four-per-row home grid and LaTeX math + TikZ/Mermaid diagrams
- minimal-notes — same post pages as notes, slrncl-style dateline index home page
- flectar — dark SaaS-landing style home (hero, featured-post window, archive strip, cards) with matching serif post pages

