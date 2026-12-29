package graph

import (
	"errors"
	"math"
	"unicode/utf8"

	"github.com/akapril/tailnative/canvas"
)

// Layout distributes nodes in declaration order on an ellipse. A regular
// grid gives a compact fallback when a ring would collide or block a lane.
func Layout(n Network, width, height int, selected string) (View, error) {
	if err := n.Validate(); err != nil {
		return View{}, err
	}
	if width <= 0 || height <= 0 || width > canvas.MaxSize || height > canvas.MaxSize {
		return View{}, errors.New("graph: invalid viewport")
	}
	count := len(n.Nodes)
	nodes := make([]PlacedNode, count)
	if count == 0 {
		return Draw(n, width, height, nil, selected)
	}
	for _, size := range [][2]int{{116, 44}, {104, 40}, {90, 36}, {76, 32}} {
		w, h := size[0], size[1]
		if width < w+28 || height < h+28 {
			continue
		}
		ok := true
		for i := range nodes {
			x, y := float64(width)/2, float64(height)/2
			if count > 1 {
				a := 2 * math.Pi * float64(i) / float64(count)
				if count > 2 {
					a -= math.Pi / 2
				} else {
					a += math.Pi
				}
				x += math.Cos(a) * float64(width-w-28) / 2
				y += math.Sin(a) * float64(height-h-28) / 2
			}
			p := PlacedNode{X: int(math.Round(x)) - w/2, Y: int(math.Round(y)) - h/2, W: w, H: h}
			for _, q := range nodes[:i] {
				if abs(p.X-q.X) < w+24 && abs(p.Y-q.Y) < h+24 {
					ok = false
					break
				}
			}
			nodes[i] = p
		}
		if ok {
			if v, err := Draw(n, width, height, nodes, selected); err == nil {
				return v, nil
			}
		}
	}
	// Compact rows preserve input order and leave a lane around each node.
	best := 0
	for cols := 1; cols <= count; cols++ {
		rows := (count + cols - 1) / cols
		sx, sy := width/cols, height/rows
		w, h := min(116, sx-28), min(44, sy-28)
		if w < 48 || h < 26 || w*h <= best {
			continue
		}
		best = w * h
		for i := range nodes {
			row := i / cols
			x := (width-min(cols, count-row*cols)*sx)/2 + (i%cols)*sx
			nodes[i] = PlacedNode{X: x + (sx-w)/2, Y: (height-rows*sy)/2 + row*sy + (sy-h)/2, W: w, H: h}
		}
	}
	if best == 0 {
		return View{}, errors.New("graph: viewport too small for this network")
	}
	return Draw(n, width, height, nodes, selected)
}

// Caption shortens the display label for compact nodes. The original Label
// and ID remain intact for selection and application details.
func Caption(label string, w int) string {
	budget := max(1, w-16)
	for i, r := range label {
		d := 8
		if r > 127 {
			d = 14
		}
		budget -= d
		if budget < 0 {
			if i == 0 {
				return "…"
			}
			_, size := utf8.DecodeLastRuneInString(label[:i])
			return label[:i-size] + "…"
		}
	}
	return label
}
