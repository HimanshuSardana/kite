package build

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRenderAudioBlock(t *testing.T) {
	in := `<p>Listen:</p>
<pre><code class="language-audio">/audio/clip.mp3
</code></pre>
<pre><code class="language-go">fmt.Println("hi")
</code></pre>`

	out := string(RenderAudio([]byte(in)))

	if want := `<figure class="kite-audio"><audio controls preload="metadata" src="/audio/clip.mp3"></audio></figure>`; !strings.Contains(out, want) {
		t.Errorf("audio block not rewritten; missing %q\n---\n%s", want, out)
	}
	if strings.Contains(out, `language-audio`) {
		t.Errorf("audio code block left behind:\n%s", out)
	}
	if !strings.Contains(out, `language-go`) {
		t.Errorf("non-audio code block was changed:\n%s", out)
	}
}

func TestRenderAudioEscapesQueryString(t *testing.T) {
	in := "<pre><code class=\"language-audio\">/audio/clip.mp3?a=1&amp;b=2\n</code></pre>"
	out := string(RenderAudio([]byte(in)))

	want := `src="/audio/clip.mp3?a=1&amp;b=2"`
	if !strings.Contains(out, want) {
		t.Errorf("query string not escaped correctly; want %q in:\n%s", want, out)
	}
}

func TestRenderAudioEmptyBlockUnchanged(t *testing.T) {
	in := "<pre><code class=\"language-audio\">\n</code></pre>"
	out := string(RenderAudio([]byte(in)))
	if out != in {
		t.Errorf("empty audio block changed:\nwant: %s\ngot:  %s", in, out)
	}
}

func TestParseMarkdownAudio(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "post.md")
	src := `---
title: Audio
date: 2026-01-02
---

Listen to this:

` + "```audio\n/audio/clip.mp3\n```\n"
	if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
		t.Fatal(err)
	}

	page, err := ParseMarkdown(path)
	if err != nil {
		t.Fatalf("ParseMarkdown: %v", err)
	}
	content := string(page.Content)
	if !strings.Contains(content, `<figure class="kite-audio"><audio controls preload="metadata" src="/audio/clip.mp3"></audio></figure>`) {
		t.Errorf("audio block not rendered:\n%s", content)
	}
	if strings.Contains(content, `language-audio`) {
		t.Errorf("audio code block left behind:\n%s", content)
	}
}
