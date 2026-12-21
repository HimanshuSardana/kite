package build

import (
	"html"
	"regexp"
	"strings"
)

// audioBlock matches a fenced code block whose language is "audio":
//
//	```audio
//	/audio/clip.mp3
//	```
var audioBlock = regexp.MustCompile(`(?s)<pre><code class="language-audio">(.*?)</code></pre>`)

// RenderAudio rewrites ```audio fenced blocks into an <audio> element.
// The first line inside the block is the audio source.
func RenderAudio(input []byte) []byte {
	return audioBlock.ReplaceAllFunc(input, func(match []byte) []byte {
		body := audioBlock.FindSubmatch(match)[1]
		src := strings.TrimSpace(html.UnescapeString(string(body)))
		if nl := strings.IndexByte(src, '\n'); nl >= 0 {
			src = strings.TrimSpace(src[:nl])
		}
		if src == "" {
			return match
		}

		escaped := html.EscapeString(src)
		return []byte(`<figure class="kite-audio"><audio controls preload="metadata" src="` + escaped + `"></audio></figure>`)
	})
}
