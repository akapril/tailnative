//go:build tailnative_web

package tailnative

import (
	"fmt"
	"strings"

	"github.com/akapril/tailnative/canvas"
)

// The opt-in browser preview only emits validated numbers and constant SVG
// elements. The original command string is never interpreted as markup.
func webCanvas(b *strings.Builder, id, style, value string) {
	scene, err := canvas.Decode(value)
	if err != nil {
		scene = canvas.Scene{Width: 240, Height: 144}
	}
	fmt.Fprintf(b, `<svg data-tn-id="%s" style="%s" viewBox="0 0 %d %d">`, id, style, scene.Width, scene.Height)
	for _, o := range scene.Ops {
		switch o.Kind {
		case 'L':
			fmt.Fprintf(b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#%06x" stroke-width="%d"/>`, o.X, o.Y, o.A, o.B, o.RGB, o.Width)
		case 'R':
			fmt.Fprintf(b, `<rect x="%d" y="%d" width="%d" height="%d" fill="#%06x"/>`, o.X, o.Y, o.A, o.B, o.RGB)
		case 'E':
			rx, ry := float64(o.A)/2, float64(o.B)/2
			fmt.Fprintf(b, `<ellipse cx="%g" cy="%g" rx="%g" ry="%g" fill="#%06x"/>`, float64(o.X)+rx, float64(o.Y)+ry, rx, ry, o.RGB)
		}
	}
	b.WriteString("</svg>")
}
