package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const testTopicIndexHTML = `<!doctype html>
<html><head><title>{{ .Title }}</title></head><body>
{{ if .Topic }}<p class="topic">{{ .Topic }}|{{ .TopicSlug }}</p>{{ else }}<p class="page">{{ .Name }}</p>{{ end }}
<nav class="topics">{{ range .Topics }}<a href="/{{ $.Name }}/topic/{{ .Slug }}/">{{ .Name }}:{{ len .Posts }}</a>{{ end }}</nav>
<ul>{{ range .Posts }}<li><a href="/{{ .Slug }}/">{{ .Title }}</a></li>{{ end }}</ul>
</body></html>
`

func TestBuildRendersPageTopicsOrderedByDate(t *testing.T) {
	opts := writeFixtureSite(t)
	writeSitePage(t, opts, "fieldnotes", testTopicIndexHTML, map[string]string{
		"memory-old": "---\ntitle: Old memory\ndate: 2024-01-01\ntopics: [agentic memory]\n---\n\nold\n",
		"memory-new": "---\ntitle: New memory\ndate: 2024-03-01\ntopics: [Agentic Memory, context]\n---\n\nnew\n",
		"other":      "---\ntitle: Other note\ndate: 2024-04-01\ntags: [agentic memory]\n---\n\nother\n",
	})

	quietBuild(t, opts)

	index, err := os.ReadFile(filepath.Join(opts.OutputDir, "fieldnotes", "index.html"))
	if err != nil {
		t.Fatalf("reading page index: %v", err)
	}
	html := string(index)
	for _, want := range []string{
		`href="/fieldnotes/topic/agentic-memory/"`,
		`href="/fieldnotes/topic/context/"`,
		`Agentic Memory:2`,
		`context:1`,
	} {
		if !strings.Contains(html, want) {
			t.Errorf("page index missing %q:\n%s", want, html)
		}
	}
	if strings.Contains(html, `topic/agentic-memory/`+`"`+`>Agentic Memory:3`) || strings.Contains(html, `:3`) {
		t.Errorf("tags leaked into page topics:\n%s", html)
	}

	topicPath := filepath.Join(opts.OutputDir, "fieldnotes", "topic", "agentic-memory", "index.html")
	topicHTML, err := os.ReadFile(topicPath)
	if err != nil {
		t.Fatalf("reading topic page: %v", err)
	}
	got := string(topicHTML)
	if !strings.Contains(got, `Agentic Memory|agentic-memory`) {
		t.Errorf("topic template data missing:\n%s", got)
	}
	for _, want := range []string{`href="/fieldnotes/memory-new/"`, `href="/fieldnotes/memory-old/"`} {
		if !strings.Contains(got, want) {
			t.Errorf("topic page missing %q:\n%s", want, got)
		}
	}
	if strings.Index(got, "/fieldnotes/memory-new/") > strings.Index(got, "/fieldnotes/memory-old/") {
		t.Errorf("topic posts not ordered newest-first:\n%s", got)
	}
	if strings.Contains(got, "/fieldnotes/other/") {
		t.Errorf("unrelated post leaked into topic page:\n%s", got)
	}

	sitemap, err := os.ReadFile(filepath.Join(opts.OutputDir, "sitemap.xml"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(sitemap), "https://example.com/fieldnotes/topic/agentic-memory/") {
		t.Errorf("sitemap missing topic page:\n%s", sitemap)
	}
}
