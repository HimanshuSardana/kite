package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildHomeVisibilityFrontmatter(t *testing.T) {
	opts := writeFixtureSite(t)

	// Render the home page's post list so we can assert exactly which slugs
	// reach it.
	homeTmpl := filepath.Join(opts.ThemesDir, "fixture", "home.html")
	if err := os.WriteFile(homeTmpl, []byte(`{{ range .Posts }}{{ .Slug }},{{ end }}`), 0o644); err != nil {
		t.Fatal(err)
	}

	hidden := "---\ntitle: Hidden root\ndate: 2024-02-01\nhome: false\n---\n\nbody\n"
	if err := os.WriteFile(filepath.Join(opts.ContentDir, "hidden.md"), []byte(hidden), 0o644); err != nil {
		t.Fatal(err)
	}

	writeSitePage(t, opts, "fieldnotes", testTopicIndexHTML, map[string]string{
		"note":     "---\ntitle: Page note\ndate: 2024-02-01\ntopics: [Agentic Memory]\n---\n\nbody\n",
		"featured": "---\ntitle: Featured page note\ndate: 2024-03-01\nhome: true\n---\n\nbody\n",
	})

	quietBuild(t, opts)

	home, err := os.ReadFile(filepath.Join(opts.OutputDir, "index.html"))
	if err != nil {
		t.Fatalf("reading home: %v", err)
	}
	got := string(home)
	for _, want := range []string{"hello,", "fieldnotes/featured,"} {
		if !strings.Contains(got, want) {
			t.Errorf("home post list missing %q: %s", want, got)
		}
	}
	for _, unwanted := range []string{"hidden", "fieldnotes/note"} {
		if strings.Contains(got, unwanted) {
			t.Errorf("home post list should not contain %q: %s", unwanted, got)
		}
	}
	if strings.Count(got, ",") != 2 {
		t.Errorf("home should list exactly 2 posts, got: %s", got)
	}

	// Page index still lists its own posts regardless of home visibility.
	pageIndex, err := os.ReadFile(filepath.Join(opts.OutputDir, "fieldnotes", "index.html"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"/fieldnotes/note/", "/fieldnotes/featured/"} {
		if !strings.Contains(string(pageIndex), want) {
			t.Errorf("page index missing %q:\n%s", want, pageIndex)
		}
	}

	// Home-hidden posts still get pages and feed entries.
	feed, err := os.ReadFile(filepath.Join(opts.OutputDir, "feed.xml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"https://example.com/hidden/", "https://example.com/fieldnotes/note/"} {
		if !strings.Contains(string(feed), want) {
			t.Errorf("feed missing %q:\n%s", want, feed)
		}
	}
}
