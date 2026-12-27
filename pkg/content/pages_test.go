package content

import (
	"os"
	"path/filepath"
	"testing"
)

func TestListPagesFindsPagesAndSkipsOtherDirs(t *testing.T) {
	root := t.TempDir()
	mk := func(rel string, dir bool) {
		t.Helper()
		p := filepath.Join(root, rel)
		if dir {
			if err := os.MkdirAll(p, 0o755); err != nil {
				t.Fatal(err)
			}
			return
		}
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	// Real page.
	mk("fieldnotes/index.html", false)
	mk("fieldnotes/content", true)
	mk("fieldnotes/content/note.md", false)
	// Page without content dir is ignored.
	mk("projects/index.html", false)
	// Page without index.html is ignored.
	mk("drafts/content", true)
	// Reserved and hidden dirs are ignored even if they look like pages.
	mk("content/index.html", false)
	mk(".hidden/index.html", false)
	mk(".hidden/content", true)

	pages, err := ListPages(root)
	if err != nil {
		t.Fatalf("ListPages: %v", err)
	}
	if len(pages) != 1 || pages[0].Name != "fieldnotes" {
		t.Fatalf("ListPages = %+v, want only fieldnotes", pages)
	}
	if pages[0].ContentDir != filepath.Join(root, "fieldnotes", "content") {
		t.Errorf("ContentDir = %q", pages[0].ContentDir)
	}
}
