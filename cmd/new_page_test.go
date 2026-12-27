package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateNewPageScaffoldsPage(t *testing.T) {
	root := t.TempDir()

	created, err := createNewPage(root, "fieldnotes")
	if err != nil {
		t.Fatalf("createNewPage: %v", err)
	}
	if len(created) != 2 {
		t.Fatalf("created %v, want index.html and starter post", created)
	}

	indexPath := filepath.Join(root, "fieldnotes", "index.html")
	index, err := os.ReadFile(indexPath)
	if err != nil {
		t.Fatalf("reading index.html: %v", err)
	}
	for _, want := range []string{"{{ range .Posts }}", "{{ .Title }}", "{{ .Name }}", "{{ range .Topics }}", "{{ if .Topic }}"} {
		if !strings.Contains(string(index), want) {
			t.Errorf("index.html missing %q", want)
		}
	}

	contentDir := filepath.Join(root, "fieldnotes", "content")
	entries, err := os.ReadDir(contentDir)
	if err != nil {
		t.Fatalf("reading content dir: %v", err)
	}
	if len(entries) != 1 || !strings.HasSuffix(entries[0].Name(), ".md") {
		t.Fatalf("content dir entries = %v, want one starter .md", entries)
	}
	starter, err := os.ReadFile(filepath.Join(contentDir, entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"title:", "date:", "tags:"} {
		if !strings.Contains(string(starter), want) {
			t.Errorf("starter post missing %q:\n%s", want, starter)
		}
	}
}

func TestCreateNewPageRefusesExisting(t *testing.T) {
	root := t.TempDir()
	if _, err := createNewPage(root, "fieldnotes"); err != nil {
		t.Fatal(err)
	}
	if _, err := createNewPage(root, "fieldnotes"); err == nil {
		t.Fatal("second createNewPage succeeded, want error")
	}
}

func TestCreateNewPageRejectsBadNames(t *testing.T) {
	for _, name := range []string{"", ".", "..", "../escape", "a/b", ".hidden", "has space"} {
		if _, err := createNewPage(t.TempDir(), name); err == nil {
			t.Errorf("createNewPage(%q) succeeded, want error", name)
		}
	}
}
