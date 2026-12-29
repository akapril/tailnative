//go:build tailnative_web

package tailnative

import (
	"strings"
	"testing"
)

func TestCanvasPreview(t *testing.T) {
	for _, value := range []string{"C1 10 10\nE 1 2 3 4 0 ff0011\nR 1 1 5 5 0 00ff00\nL 1 2 3 4 2 112244", "<script>bad()</script>"} {
		var b strings.Builder
		count := 0
		renderNodeHTML(&b, &Node{Tag: "canvas", Value: value}, &count)
		text := b.String()
		if !strings.Contains(text, "<svg") || strings.Contains(text, "script") {
			t.Fatal(text)
		}
		if value[0] == 'C' && !(strings.Contains(text, `cx="2.5"`) && strings.Contains(text, "<rect") && strings.Contains(text, "<line")) {
			t.Fatal(text)
		}
	}
}
