package build

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// The copy button is deliberately quiet: it fades in on hover, presses in with
// a 0.96 scale, and confirms with a check icon instead of a toast. The motion
// is CSS transitions only (interruptible, compositor-friendly) and collapses
// to a plain state change when the user prefers reduced motion.

const codeCopyStyle = `<style>
.kite-code{position:relative}
.kite-copy{position:absolute;top:.55rem;right:.55rem;z-index:2;display:inline-flex;align-items:center;justify-content:center;width:1.75rem;height:1.75rem;padding:0;font:inherit;color:var(--text,currentColor);background:var(--code-bg,transparent);border:1px solid var(--border,color-mix(in srgb,currentColor 22%,transparent));border-radius:.45rem;cursor:pointer;opacity:.5;transition:opacity 150ms var(--ease-out,ease-out),transform 160ms var(--ease-out,ease-out),background-color 150ms var(--ease-out,ease-out),border-color 150ms var(--ease-out,ease-out)}
.kite-copy:active{transform:scale(.96)}
.kite-copy:focus-visible{opacity:1;outline:2px solid currentColor;outline-offset:2px}
.kite-copy[data-copied]{opacity:1}
.kite-copy-icons{position:relative;display:block;width:.9rem;height:.9rem}
.kite-copy-icons svg{position:absolute;inset:0;width:100%;height:100%;transition:opacity 150ms var(--ease-out,ease-out),transform 150ms var(--ease-out,ease-out)}
.kite-copy-check{opacity:0;transform:scale(.9)}
.kite-copy[data-copied] .kite-copy-icon{opacity:0;transform:scale(.9)}
.kite-copy[data-copied] .kite-copy-check{opacity:1;transform:scale(1)}
.kite-copy-live{position:absolute;width:1px;height:1px;overflow:hidden;clip-path:inset(50%);white-space:nowrap}
@media (hover:hover) and (pointer:fine){
.kite-code:hover .kite-copy{opacity:1}
.kite-copy:hover{background:color-mix(in srgb,currentColor 8%,var(--code-bg,transparent));border-color:color-mix(in srgb,currentColor 32%,transparent)}
}
@media (hover:none){.kite-copy{opacity:.8}}
@media (prefers-reduced-motion:reduce){
.kite-copy,.kite-copy-icons svg{transition:none}
.kite-copy:active{transform:none}
}
</style>`

const codeCopyScript = `<script>
(function(){
  function copyText(text){
    function fallback(){
      return new Promise(function(resolve, reject){
        var ta = document.createElement('textarea');
        ta.value = text;
        ta.setAttribute('readonly', '');
        ta.style.cssText = 'position:fixed;top:0;left:0;opacity:0;pointer-events:none';
        document.body.appendChild(ta);
        ta.select();
        var ok = false;
        try { ok = document.execCommand('copy'); } catch(e) {}
        ta.remove();
        if (ok) resolve(); else reject(new Error('copy failed'));
      });
    }
    if (navigator.clipboard && navigator.clipboard.writeText) {
      return navigator.clipboard.writeText(text).catch(fallback);
    }
    return fallback();
  }
  document.addEventListener('click', function(e){
    var btn = e.target && e.target.closest ? e.target.closest('.kite-copy') : null;
    if (!btn) return;
    var box = btn.closest('.kite-code');
    var code = box && box.querySelector('pre code');
    if (!code) return;
    var live = btn.querySelector('.kite-copy-live');
    clearTimeout(btn._copyTimer);
    copyText(code.textContent).then(function(){
      btn.setAttribute('data-copied', '');
      if (live) live.textContent = 'Copied';
      btn._copyTimer = setTimeout(function(){
        btn.removeAttribute('data-copied');
        if (live) live.textContent = '';
      }, 1600);
    }, function(){});
  });
})();
</script>`

const codeCopyButton = `<button type="button" class="kite-copy" aria-label="Copy code"><span class="kite-copy-icons"><svg class="kite-copy-icon" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><rect x="9" y="9" width="13" height="13" rx="2"/><path d="M5 15H4a2 2 0 0 1-2-2V4a2 2 0 0 1 2-2h9a2 2 0 0 1 2 2v1"/></svg><svg class="kite-copy-check" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M20 6 9 17l-5-5"/></svg></span><span class="kite-copy-live" aria-live="polite"></span></button>`

var (
	codeBlockPattern = regexp.MustCompile(`(?s)<pre>(<code[^>]*>.*?</code>)</pre>`)
	diagramCodeTag   = regexp.MustCompile(`^<code[^>]*\blanguage-(?:tikz|mermaid)\b`)
)

// InjectCodeCopy wraps every fenced code block in the built HTML pages with a
// copy button. Themes keep their own look: the button reads their CSS
// variables and falls back to neutral colours. Diagram blocks (tikz, mermaid)
// are skipped because themes replace them with rendered figures at runtime.
// Pages that already carry a .kite-code container are left untouched, so the
// step is idempotent across rebuilds.
func InjectCodeCopy(outputDir string) (int, error) {
	pages := 0

	err := filepath.Walk(outputDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(strings.ToLower(info.Name()), ".html") {
			return nil
		}
		raw, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		page := string(raw)
		if strings.Contains(page, `class="kite-code"`) || !strings.Contains(page, "<pre>") {
			return nil
		}

		blocks := 0
		page = codeBlockPattern.ReplaceAllStringFunc(page, func(block string) string {
			m := codeBlockPattern.FindStringSubmatch(block)
			if m == nil || diagramCodeTag.MatchString(m[1]) {
				return block
			}
			blocks++
			return `<div class="kite-code"><pre>` + m[1] + `</pre>` + codeCopyButton + `</div>`
		})
		if blocks == 0 {
			return nil
		}

		if i := strings.Index(page, "</head>"); i != -1 {
			page = page[:i] + codeCopyStyle + page[i:]
		}
		if i := strings.LastIndex(page, "</body>"); i != -1 {
			page = page[:i] + codeCopyScript + page[i:]
		}

		if err := os.WriteFile(path, []byte(page), info.Mode().Perm()); err != nil {
			return fmt.Errorf("writing code copy buttons: %w", err)
		}
		pages++
		return nil
	})

	return pages, err
}
