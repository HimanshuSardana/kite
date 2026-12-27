---
title: Building themes
date: 2026-09-03
tags: [guide, themes]
---

A kite theme is two plain HTML files using Go's `html/template` syntax. No new templating language, no build step for the theme itself:

```sh
themes/mytheme/
  home.html     # the index page
  layout.html   # every post page
```

## home.html

Receives the site config plus the post list:

```html
<h1>{{ .AuthorName }}</h1>
<p>{{ .AuthorBio }}</p>

<ul>
{{ range .Posts }}
  <li>
    <a href="/{{ .Slug }}/">{{ .Title }}</a>
    <span>{{ .Date }}</span>
  </li>
{{ end }}
</ul>
```

Available fields: `SiteTitle`, `AuthorName`, `AuthorRole`, `AuthorBio`, `Year`, and `Posts` (each with `Title`, `Slug`, `Date`, `DateTime`, `Tags`).

Template helper: `{{ . | tagSlug }}` slugifies a tag for its index URL
(`My Tag` → `my-tag`), matching the generated `/tag/<slug>/` pages.

## layout.html

Receives the rendered post:

```html
<h1>{{ .Title }}</h1>

<nav>
{{ range .TOC }}
  <a href="#{{ .ID }}">{{ .Text }}</a>
{{ end }}
</nav>

{{ .Content }}
```

Fields: `Title`, `SiteTitle`, `AuthorName`, `Content` (already-rendered HTML), `TOC` (heading `Text` + `ID` pairs), `ReadingTime`, `Year`, `Date` (raw frontmatter), `DateTime` (RFC3339), `Tags`, `Topics`, and for posts inside a site page (`<page>/content/`), `Page` and `PageTitle`.

Use `{{ if .DateTime }}<time datetime="{{ .DateTime }}">{{ slice .DateTime 0 10 }}</time>{{ end }}` to render a machine-readable date, and `{{ range .Tags }}<a href="/tag/{{ tagSlug . }}/">{{ . }}</a>{{ end }}` for tag links.

## Styling

Inline a `<style>` block (like this site's theme does) and there is nothing else to deploy — one self-contained HTML file per page. `kite serve` also copies `themes/<name>/style.css` to `output/style.css` for previewing; for `kite build`, copy any extra assets yourself.

## Ship it

```sh
kite build mytheme
```

Thirteen themes ship with kite to steal ideas from: `modern-light`, `modern-dark`, `everforest`, `gruvbox`, `rose-pine`, `tufte`, `notes`, `minimal-notes`, `flectar` and more. Run `kite list-themes` to see them all. The `notes` theme adds a margin table of contents that collapses into a floating pill on small screens, a four-per-row home grid, and renders LaTeX math, TikZ and Mermaid diagrams (both lazy-loaded with placeholders). `minimal-notes` keeps the `notes` post pages unchanged and swaps the home grid for a dateline index (`YYYY · MM` + underlined titles).
