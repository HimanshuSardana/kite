package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestPagePostExposesPageFields(t *testing.T) {
	opts := writeFixtureSite(t)
	writeSitePage(t, opts, "fieldnotes", testTopicIndexHTML, map[string]string{
		"between-sessions": "---\ntitle: Between sessions\ndate: 2024-02-01\n---\n\nbody\n",
	})
	// Layout prints the page fields the theme uses for its back link.
	layout := filepath.Join(opts.ThemesDir, "fixture", "layout.html")
	if err := os.WriteFile(layout, []byte(`<p data-page="{{ .Page }}" data-title="{{ .PageTitle }}">{{ .Content }}</p>`), 0o644); err != nil {
		t.Fatal(err)
	}

	quietBuild(t, opts)

	raw, err := os.ReadFile(filepath.Join(opts.OutputDir, "fieldnotes", "between-sessions", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	got := string(raw)
	for _, want := range []string{`data-page="fieldnotes"`, `data-title="Fieldnotes"`} {
		if !strings.Contains(got, want) {
			t.Errorf("post page missing %q:\n%s", want, got)
		}
	}

	root, err := os.ReadFile(filepath.Join(opts.OutputDir, "hello", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(root), `data-page="" data-title=""`) {
		t.Errorf("root post should have empty page fields:\n%s", root)
	}
}
