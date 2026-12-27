package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeSitePage(t *testing.T, opts BuildOptions, name, indexHTML string, posts map[string]string) {
	t.Helper()
	root := filepath.Dir(opts.ContentDir)
	pageDir := filepath.Join(root, name)
	if err := os.MkdirAll(filepath.Join(pageDir, "content"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(pageDir, "index.html"), []byte(indexHTML), 0o644); err != nil {
		t.Fatal(err)
	}
	for slug, body := range posts {
		if err := os.WriteFile(filepath.Join(pageDir, "content", slug+".md"), []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

const testPageIndexHTML = `<!doctype html>
<html><head><title>{{ .Title }} — {{ .SiteTitle }}</title></head><body>
<h1>{{ .Name }}: {{ .Title }}</h1>
{{ if .Posts }}<ul>{{ range .Posts }}<li><a href="/{{ .Slug }}/">{{ .Title }}</a> {{ .Date }}</li>{{ end }}</ul>{{ else }}<p>empty</p>{{ end }}
</body></html>
`

func TestBuildRendersSitePageAndItsPosts(t *testing.T) {
	opts := writeFixtureSite(t)
	writeSitePage(t, opts, "fieldnotes", testPageIndexHTML, map[string]string{
		"older": "---\ntitle: Older note\ndate: 2024-01-01\ntags: [go]\n---\n\nOlder body.\n",
		"newer": "---\ntitle: Newer note\ndate: 2024-03-01\n---\n\nNewer body.\n",
		"draft": "---\ntitle: Draft note\ndate: 2024-04-01\ndraft: true\n---\n\nDraft body.\n",
	})

	quietBuild(t, opts)

	index, err := os.ReadFile(filepath.Join(opts.OutputDir, "fieldnotes", "index.html"))
	if err != nil {
		t.Fatalf("reading page index: %v", err)
	}
	html := string(index)
	for _, want := range []string{
		"fieldnotes: Fieldnotes",
		"Test",
		`href="/fieldnotes/newer/"`,
		`href="/fieldnotes/older/"`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page index missing %q:\n%s", want, html)
		}
	}
	if strings.Contains(html, "draft") {
		t.Errorf("draft leaked into page index:\n%s", html)
	}
	if strings.Index(html, "/fieldnotes/newer/") > strings.Index(html, "/fieldnotes/older/") {
		t.Errorf("page posts not newest-first:\n%s", html)
	}

	postHTML, err := os.ReadFile(filepath.Join(opts.OutputDir, "fieldnotes", "newer", "index.html"))
	if err != nil {
		t.Fatalf("reading page post: %v", err)
	}
	if !strings.Contains(string(postHTML), "Newer note") || !strings.Contains(string(postHTML), "Newer body.") {
		t.Errorf("page post not rendered with theme layout:\n%s", postHTML)
	}
	if _, err := os.Stat(filepath.Join(opts.OutputDir, "fieldnotes", "draft", "index.html")); !os.IsNotExist(err) {
		t.Errorf("draft post was built: %v", err)
	}

	// Page posts participate in the site feed and sitemap.
	feed, err := os.ReadFile(filepath.Join(opts.OutputDir, "feed.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(feed), "https://example.com/fieldnotes/newer/") {
		t.Errorf("feed missing page post:\n%s", feed)
	}
	sitemap, err := os.ReadFile(filepath.Join(opts.OutputDir, "sitemap.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"https://example.com/fieldnotes/", "https://example.com/fieldnotes/newer/"} {
		if !strings.Contains(string(sitemap), want) {
			t.Errorf("sitemap missing %q:\n%s", want, sitemap)
		}
	}
}

func TestBuildRendersEmptySitePage(t *testing.T) {
	opts := writeFixtureSite(t)
	writeSitePage(t, opts, "notes", testPageIndexHTML, nil)

	quietBuild(t, opts)

	index, err := os.ReadFile(filepath.Join(opts.OutputDir, "notes", "index.html"))
	if err != nil {
		t.Fatalf("reading empty page index: %v", err)
	}
	if !strings.Contains(string(index), "notes: Notes") || !strings.Contains(string(index), "<p>empty</p>") {
		t.Errorf("empty page index unexpected:\n%s", index)
	}
}
