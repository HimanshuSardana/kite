---
title: Writing posts
date: 2026-09-02
tags: [guide, markdown]
---

Every `.md` file in `content/` becomes a page at `/<filename>/`. `hello.md` → `/hello/`.

## Frontmatter

Each file starts with a small block describing the post:

```md
---
title: My first post
date: 2026-09-18
tags: [go, ssg]
---

Your markdown here...
```

Dates in `YYYY-MM-DD` format are displayed nicely on the home page (e.g. "Sep 2026"). Tags render as pills under each post title.

## Tag pages

Every build generates `/tag/<slug>/` indexes (plus a `/tag/` directory)
from your tags — `Go` and `go` share one page, `My Tag` becomes `my-tag`.
Tag pages are included in `sitemap.xml` automatically.

## Pages

A page is a separate section with its own post list:

```sh
kite new-page fieldnotes
```

That creates `fieldnotes/index.html` and `fieldnotes/content/`. Add `.md`
posts to `fieldnotes/content/`; each renders at `/fieldnotes/<slug>/` and
the page's `index.html` renders to `/fieldnotes/index.html` with the posts
available as `.Posts` (newest first, with `Title`, `Slug`, `Date`,
`DateTime`, `Tags`):

```html
{{ range .Posts }}
<a href="/{{ .Slug }}/">{{ .Title }}</a>
{{ end }}
```

The template also gets `.Name`, `.Title`, `.SiteTitle`, `.AuthorName`,
`.AuthorRole`, `.AuthorBio` and `.Year`. Page posts join the home page,
feeds, tags, sitemap and OG cards automatically.

### Home page visibility

Frontmatter `home` controls whether a post appears in the home page's
`.Posts` list:

- Root `content/` posts default to `home: true`; set `home: false` to keep one
  off the home list while still building its page, feed entry, tags, sitemap
  entry and OG card.
- Posts under a site page (`<page>/content/`) default to `home: false`; set
  `home: true` to opt one into the home list.

### Topics inside a page

Add `topics` to a page post's frontmatter to group it under page-scoped
topics:

```md
---
title: Working memory in agents
date: 2026-12-27
topics: [agentic memory]
---
```

The page template gets `.Topics` (`Name`, `Slug`, `Posts`, newest first):

```html
{{ range .Topics }}
<a href="/{{ $.Name }}/topic/{{ .Slug }}/">{{ .Name }} ({{ len .Posts }})</a>
{{ end }}
```

Each topic renders at `/<page>/topic/<slug>/index.html` from the same
`index.html` template, with `.Topic`, `.TopicSlug` and `.Posts` (that topic's
posts, ordered by date). Topics are page-scoped; `tags` still drive the
site-wide `/tag/<slug>/` pages.

## Drafts

Add `draft: true` to a post's frontmatter to hide it from `kite build`
(home page, RSS, sitemap and output all skip it). Preview drafts with:

```sh
kite build --drafts   # include drafts in output/
kite serve --drafts   # preview with drafts at http://localhost:8000
```

Rebuilding without `--drafts` also removes stale draft output, so drafts
never leak into production from an earlier preview.

## Markdown

Standard Markdown, rendered with gomarkdown: headings, lists, quotes, tables, fenced code blocks with language hints, links and images.

## Audio snippets

Fence a clip URL with `audio`:

````md
```audio
/audio/clip.mp3
```
````

Put the file in `static/` so it is copied to `output/`. The block renders as a native `<audio controls>` element; themes can style or enhance it.

Headings automatically build the page's table of contents — themes receive it as structured data and can render a sidebar, a dropdown, or nothing at all.

## Home page + RSS

On every build, kite collects all posts (newest first) for the home page and regenerates `feed.xml`, so readers can subscribe without any plugins or config.
