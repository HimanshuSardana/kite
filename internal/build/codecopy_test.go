package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeHTML(t *testing.T, path, body string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func readHTML(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func TestInjectCodeCopyWrapsCodeBlocks(t *testing.T) {
	dir := t.TempDir()
	page := `<!doctype html><html><head><title>x</title></head><body>` +
		`<pre><code class="language-go">fmt.Println(&#34;hi&#34;)</code></pre>` +
		`<pre><code>plain</code></pre>` +
		`</body></html>`
	path := filepath.Join(dir, "post", "index.html")
	writeHTML(t, path, page)

	n, err := InjectCodeCopy(dir)
	if err != nil {
		t.Fatalf("InjectCodeCopy: %v", err)
	}
	if n != 1 {
		t.Fatalf("pages modified = %d, want 1", n)
	}

	got := readHTML(t, path)
	if strings.Count(got, `class="kite-code"`) != 2 {
		t.Errorf("want both code blocks wrapped, got:\n%s", got)
	}
	if !strings.Contains(got, `<div class="kite-code"><pre><code class="language-go">fmt.Println(&#34;hi&#34;)</code></pre><button`) {
		t.Errorf("code block not wrapped with button:\n%s", got)
	}
	if strings.Count(got, `class="kite-copy"`) != 2 {
		t.Errorf("want a copy button per block")
	}
	if !strings.Contains(got, `class="kite-copy-live" aria-live="polite"`) {
		t.Errorf("copy button is missing its live region")
	}
	if !strings.Contains(got, ".kite-copy{position:absolute") {
		t.Errorf("style not injected")
	}
	if !strings.Contains(got, "navigator.clipboard") {
		t.Errorf("script not injected")
	}
	// Style belongs in the head, script at the end of the body.
	if strings.Index(got, ".kite-copy{position:absolute") > strings.Index(got, "</head>") {
		t.Errorf("style injected after </head>")
	}
	if strings.LastIndex(got, "navigator.clipboard") > strings.Index(got, "</body>") {
		t.Errorf("script injected after </body>")
	}
}

func TestInjectCodeCopyIsIdempotent(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	writeHTML(t, path, `<html><head></head><body><pre><code class="language-go">x</code></pre></body></html>`)

	if _, err := InjectCodeCopy(dir); err != nil {
		t.Fatalf("first pass: %v", err)
	}
	first := readHTML(t, path)

	n, err := InjectCodeCopy(dir)
	if err != nil {
		t.Fatalf("second pass: %v", err)
	}
	if n != 0 {
		t.Errorf("second pass modified %d pages, want 0", n)
	}
	if got := readHTML(t, path); got != first {
		t.Errorf("second pass changed the page")
	}
	if strings.Count(first, `class="kite-copy"`) != 1 {
		t.Errorf("button duplicated across passes")
	}
}

func TestInjectCodeCopySkipsDiagramBlocks(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	page := `<html><head></head><body>` +
		`<pre><code class="language-tikz">\draw (0,0) -- (1,1);</code></pre>` +
		`<pre><code class="language-mermaid">graph TD; A--&gt;B;</code></pre>` +
		`</body></html>`
	writeHTML(t, path, page)

	n, err := InjectCodeCopy(dir)
	if err != nil {
		t.Fatalf("InjectCodeCopy: %v", err)
	}
	if n != 0 {
		t.Errorf("pages modified = %d, want 0 for diagram-only page", n)
	}
	if got := readHTML(t, path); got != page {
		t.Errorf("diagram page changed:\n%s", got)
	}
}

func TestInjectCodeCopyLeavesPagesWithoutCode(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "index.html")
	page := `<html><head></head><body><p>no code here</p></body></html>`
	writeHTML(t, path, page)

	n, err := InjectCodeCopy(dir)
	if err != nil {
		t.Fatalf("InjectCodeCopy: %v", err)
	}
	if n != 0 {
		t.Errorf("pages modified = %d, want 0", n)
	}
	if got := readHTML(t, path); got != page {
		t.Errorf("page without code changed:\n%s", got)
	}
}

func TestInjectCodeCopyIgnoresNonHTML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "feed.xml")
	xml := `<pre><code class="language-go">x</code></pre>`
	writeHTML(t, path, xml)

	if _, err := InjectCodeCopy(dir); err != nil {
		t.Fatalf("InjectCodeCopy: %v", err)
	}
	if got := readHTML(t, path); got != xml {
		t.Errorf("non-HTML file changed:\n%s", got)
	}
}
