package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/HimanshuSardana/kite/pkg/content"
)

const pageIndexTemplate = `<!doctype html>
<html lang="en">
<head>
<meta charset="UTF-8" />
<meta name="viewport" content="width=device-width, initial-scale=1.0" />
<title>{{ .Title }}{{ if .SiteTitle }} · {{ .SiteTitle }}{{ end }}</title>
<style>
:root{color-scheme:dark light;--bg:#101010;--surface:#171717;--text:#ededed;--body:#c9c9c9;--muted:#9c9c9c;--border:#262626}
@media (prefers-color-scheme:light){:root{--bg:#fafafa;--surface:#fff;--text:#171717;--body:#3a3a3a;--muted:#565656;--border:#e6e6e6}}
*{box-sizing:border-box}
body{margin:0;background:var(--bg);color:var(--body);font:16px/1.7 system-ui,-apple-system,"Segoe UI",Roboto,sans-serif}
.wrap{max-width:680px;margin:0 auto;padding:3rem 1.25rem}
a{color:var(--text);text-decoration:underline;text-decoration-color:var(--muted);text-underline-offset:3px}
.top{display:flex;justify-content:space-between;gap:1rem;font-size:.85rem;margin-bottom:3rem}
h1{color:var(--text);font-size:2rem;letter-spacing:-.02em;margin:0 0 .5rem}
.lede{color:var(--muted);margin:0 0 2rem}
.posts{list-style:none;margin:0;padding:0}
.posts li{display:flex;align-items:baseline;justify-content:space-between;gap:1.5rem;padding:.5rem 0;border-bottom:1px solid var(--border)}
.posts time{flex:0 0 auto;font-size:.82rem;color:var(--muted);white-space:nowrap}
.empty{color:var(--muted)}
.topics{display:flex;flex-wrap:wrap;gap:.5rem;margin:1rem 0 2rem}
.topics a{font-size:.82rem;color:var(--muted);text-decoration:none;border:1px solid var(--border);border-radius:999px;padding:.2rem .7rem}
footer{margin-top:3rem;font-size:.8rem;color:var(--muted)}
</style>
</head>
<body>
<div class="wrap">
<header class="top">
{{ if .Topic }}<a href="/{{ .Name }}/">← {{ .Title }}</a>{{ else }}<a href="/">← {{ if .SiteTitle }}{{ .SiteTitle }}{{ else }}Home{{ end }}</a>{{ end }}
<span>{{ .Name }}</span>
</header>
{{ if .Topic }}
<h1>{{ .Topic }}</h1>
<p class="lede">Notes filed under {{ .Topic }}.</p>
{{ else }}
<h1>{{ .Title }}</h1>
<p class="lede">Notes filed under {{ .Name }}.</p>
{{ if .Topics }}
<nav class="topics">
{{ range .Topics }}<a href="/{{ $.Name }}/topic/{{ .Slug }}/">{{ .Name }} ({{ len .Posts }})</a>{{ end }}
</nav>
{{ end }}
{{ end }}
{{ if .Posts }}
<ul class="posts">
{{ range .Posts }}
<li>
<a href="/{{ .Slug }}/">{{ .Title }}</a>
{{ if .Date }}<time{{ if .DateTime }} datetime="{{ .DateTime }}"{{ end }}>{{ .Date }}</time>{{ end }}
</li>
{{ end }}
</ul>
{{ else }}
<p class="empty">No posts yet. Add a Markdown file to <code>{{ .Name }}/content/</code>.</p>
{{ end }}
<footer>© {{ .Year }}{{ if .AuthorName }} {{ .AuthorName }}{{ end }}</footer>
</div>
</body>
</html>
`

func runNewPage(args []string) {
	if len(args) < 3 || args[2] == "--help" || args[2] == "-h" {
		fmt.Fprintln(os.Stderr, "Usage: kite new-page <name>")
		os.Exit(1)
	}

	created, err := createNewPage(".", args[2])
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
	for _, path := range created {
		fmt.Println("Created", path)
	}
}

// createNewPage scaffolds <root>/<name>/{index.html,content/hello.md}.
// It returns the paths it created, relative to root.
func createNewPage(root, name string) ([]string, error) {
	name = strings.TrimSpace(name)
	if !validPageName(name) {
		return nil, fmt.Errorf("invalid page name %q (use letters, numbers, -, _, .)", name)
	}

	pageDir := filepath.Join(root, name)
	if _, err := os.Stat(pageDir); err == nil {
		return nil, fmt.Errorf("%s already exists (refusing to overwrite)", pageDir)
	} else if !os.IsNotExist(err) {
		return nil, err
	}

	contentDir := filepath.Join(pageDir, "content")
	if err := os.MkdirAll(contentDir, 0o755); err != nil {
		return nil, err
	}

	indexPath := filepath.Join(pageDir, "index.html")
	if err := os.WriteFile(indexPath, []byte(pageIndexTemplate), 0o644); err != nil {
		os.RemoveAll(pageDir)
		return nil, err
	}

	starterPath := filepath.Join(contentDir, "hello.md")
	title := content.TitleFromSlug(name)
	starter := "---\n" +
		"title: Hello from " + title + "\n" +
		"date: " + time.Now().Format(time.RFC3339) + "\n" +
		"tags: []\n" +
		"---\n\nWrite your first note here.\n"
	if err := os.WriteFile(starterPath, []byte(starter), 0o644); err != nil {
		os.RemoveAll(pageDir)
		return nil, err
	}

	return []string{
		filepath.Join(pageDir, "index.html"),
		starterPath,
	}, nil
}

func validPageName(name string) bool {
	if name == "" || name == "." || name == ".." {
		return false
	}
	for i, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
		case r >= '0' && r <= '9':
		case (r == '-' || r == '_' || r == '.') && i > 0:
		default:
			return false
		}
	}
	return true
}
