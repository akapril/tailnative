package chart

import (
	"math"

	"github.com/akapril/tailnative/canvas"
)

type palette struct {
	grid, zero, band, marker uint32
	colors                   [MaxSeries]uint32
}

var (
	light = palette{0xe2e8f0, 0x94a3b8, 0xeef2ff, 0xffffff, [MaxSeries]uint32{0x4f46e5, 0x0d9488, 0xe77923, 0xd94677}}
	dark  = palette{0x334155, 0x64748b, 0x253459, 0x0f172a, [MaxSeries]uint32{0x9994ff, 0x2dd4bf, 0xfbb65d, 0xfb7198}}
)

// Four equal intervals, with zero on a grid line even for mixed signs.
type axis struct {
	top, height int
	step        float64
}

func axisFor(lo, hi float64, height int) axis {
	if lo == hi {
		return axis{4, height, 1}
	}
	top := 4
	if hi == 0 {
		top = 0
	} else if lo < 0 {
		top = max(1, min(3, int(math.Round(4*hi/(hi-lo)))))
	}
	raw := max(hi/float64(max(1, top)), -lo/float64(max(1, 4-top)))
	base := math.Pow10(int(math.Floor(math.Log10(raw))))
	for _, n := range [...]float64{1, 1.25, 1.5, 2, 2.5, 3, 4, 5, 6, 8, 10, 12.5} {
		if n*base >= raw {
			return axis{top, height, n * base}
		}
	}
	return axis{top, height, raw}
}

func (a axis) tick(i int) int { return 10 + (i*(a.height-20)+2)/4 }

func (a axis) y(value float64) int {
	return 10 + int(math.Round((float64(a.top)-value/a.step)*float64(a.height-20)/4))
}

func center(w, n, i int) int { return (i*w/n + (i+1)*w/n) / 2 }

func bars(scene *canvas.Scene, s Spec, a axis, p palette) {
	n, m := len(s.Labels), len(s.Series)
	w := min(42, (scene.Width/n*3/4-(m-1)*3)/m)
	zero := a.y(0)
	for j, series := range s.Series {
		for i, value := range series.Values {
			x := center(scene.Width, n, i) - (m*w+(m-1)*3)/2 + j*(w+3)
			y := a.y(value)
			// A zero-height bar is represented by the baseline alone.
			if y != zero {
				scene.Rect(x, min(zero, y), w, max(zero, y)-min(zero, y), p.colors[j])
			}
		}
	}
}

func lines(scene *canvas.Scene, s Spec, a axis, p palette) {
	n := len(s.Labels)
	for j, series := range s.Series {
		for i := 1; i < n; i++ {
			scene.Line(center(scene.Width, n, i-1), a.y(series.Values[i-1]), center(scene.Width, n, i), a.y(series.Values[i]), 3, p.colors[j])
		}
	}
	for j, series := range s.Series {
		for i, value := range series.Values {
			x, y := center(scene.Width, n, i), a.y(value)
			r := 4
			if i == s.Selected {
				r = 7
			}
			scene.Ellipse(x-r, y-r, r*2, r*2, p.colors[j])
			if i == s.Selected {
				scene.Ellipse(x-3, y-3, 6, 6, p.marker)
			}
		}
	}
}
