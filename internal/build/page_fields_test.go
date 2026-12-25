package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const pageFieldsLayout = `<!doctype html>
<html><head><title>{{ .Title }}</title></head><body>
<h1>{{ .Title }}</h1>
<p class="meta" data-date="{{ .Date }}" data-datetime="{{ .DateTime }}">{{ .ReadingTime }} min read</p>
{{ if .Tags }}<div class="tags">{{ range .Tags }}<a href="/tag/{{ tagSlug . }}/">{{ . }}</a>{{ end }}</div>{{ end }}
{{ .Content }}
</body></html>
`

func writePageFieldsPost(t *testing.T, opts BuildOptions, post string) {
	t.Helper()
	if err := os.WriteFile(filepath.Join(opts.ContentDir, "hello.md"), []byte(post), 0o644); err != nil {
		t.Fatal(err)
	}
	layout := filepath.Join(opts.ThemesDir, "fixture", "layout.html")
	if err := os.WriteFile(layout, []byte(pageFieldsLayout), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readRenderedPage(t *testing.T, opts BuildOptions) string {
	t.Helper()
	quietBuild(t, opts)
	data, err := os.ReadFile(filepath.Join(opts.OutputDir, "hello", "index.html"))
	if err != nil {
		t.Fatalf("reading rendered page: %v", err)
	}
	return string(data)
}

func TestPostPageExposesDateAndTags(t *testing.T) {
	opts := writeFixtureSite(t)
	writePageFieldsPost(t, opts, `---
title: "Dated Post"
date: "2024-01-02"
tags: ["go", "web dev"]
---

Body.
`)

	got := readRenderedPage(t, opts)
	for _, want := range []string{
		`data-date="2024-01-02"`,
		`data-datetime="2024-01-02T00:00:00Z"`,
		`<a href="/tag/go/">go</a>`,
		`<a href="/tag/web-dev/">web dev</a>`,
	} {
		if !strings.Contains(got, want) {
			t.Errorf("rendered page missing %q:\n%s", want, got)
		}
	}
}

func TestPostPageMissingDateAndTags(t *testing.T) {
	opts := writeFixtureSite(t)
	writePageFieldsPost(t, opts, `---
title: "Undated Post"
---

Body.
`)

	got := readRenderedPage(t, opts)
	if !strings.Contains(got, `data-date="" data-datetime=""`) {
		t.Errorf("missing date fields should render empty:\n%s", got)
	}
	if strings.Contains(got, `class="tags"`) {
		t.Errorf("missing tags should not render the tag container:\n%s", got)
	}
}

func TestPostPageDateTimeKeepsTimestamp(t *testing.T) {
	opts := writeFixtureSite(t)
	writePageFieldsPost(t, opts, `---
title: "Timestamped Post"
date: "2024-01-02T03:04:05Z"
tags: ["go"]
---

Body.
`)

	got := readRenderedPage(t, opts)
	if !strings.Contains(got, `data-datetime="2024-01-02T03:04:05Z"`) {
		t.Errorf("timestamped post lost its RFC3339 datetime:\n%s", got)
	}
}
