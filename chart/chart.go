// Package chart lays out a bounded line or grouped bar chart. It produces a
// native canvas scene plus the labels and controls that surround the plot.
package chart

import (
	"errors"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/akapril/tailnative/canvas"
)

type Kind string

const (
	Line      Kind = "line"
	Bar       Kind = "bar"
	MaxSeries      = 4
	MaxLabels      = 24
	MinWidth       = 600
	MinHeight      = 280
)

type Series struct {
	Name   string
	Values []float64
	Color  uint32 // opaque RGB, zero selects the theme palette
}

type Spec struct {
	Kind          Kind
	Labels        []string
	Series        []Series
	Width, Height int // total logical size including controls
	Selected      int // zero-based category, -1 clears the selection
	Dark          bool
}

type View struct {
	Width, Height, PlotWidth, PlotHeight int
	Plot                                 string
	Ticks                                []Tick
	Points                               []Point
	Legend                               []Entry
	Chosen                               bool
	Label                                string
}

type Tick struct {
	Label  string
	Height int // distance to the next label
}

type Point struct {
	Index, Width int
	Label        string
	Active       bool
}

type Entry struct {
	Name, Color, Value string
}

var (
	ErrSize  = errors.New("chart: require 600..8192 by 280..8192 points and 40 points per category")
	ErrData  = errors.New("chart: invalid kind, categories, series or selection")
	ErrValue = errors.New("chart: invalid value or RGB color")
)

func validLabel(s string) bool {
	if len(s) > 256 || strings.TrimSpace(s) == "" || !utf8.ValidString(s) {
		return false
	}
	for _, r := range s {
		if r < ' ' || r == 0x7f || r == 0xfffe || r == 0xffff {
			return false
		}
	}
	return true
}

// Layout returns a detached frame. Recompute after changing data, size, kind,
// selection or theme. The caller may reuse the same source slices afterwards.
func Layout(s Spec) (View, error) {
	n := len(s.Labels)
	if (s.Kind != Line && s.Kind != Bar) || n == 0 || n > MaxLabels || len(s.Series) == 0 ||
		len(s.Series) > MaxSeries || s.Selected < -1 || s.Selected >= n {
		return View{}, ErrData
	}
	// The template reserves two 16-point insets and a 72-point y axis.
	if s.Width < MinWidth || s.Height < MinHeight || s.Width > canvas.MaxSize ||
		s.Height > canvas.MaxSize || (s.Width-104)/n < 40 {
		return View{}, ErrSize
	}
	for _, label := range s.Labels {
		if !validLabel(label) {
			return View{}, ErrData
		}
	}
	lo, hi := 0.0, 0.0
	for _, series := range s.Series {
		if !validLabel(series.Name) || len(series.Values) != n {
			return View{}, ErrData
		}
		if series.Color > 0xffffff {
			return View{}, ErrValue
		}
		for _, v := range series.Values {
			if math.IsNaN(v) || math.Abs(v) > 1e300 || v != 0 && math.Abs(v) < 1e-300 {
				return View{}, ErrValue
			}
			lo, hi = min(lo, v), max(hi, v)
		}
	}
	v := View{Width: s.Width, Height: s.Height, PlotWidth: s.Width - 104, PlotHeight: s.Height - 136, Chosen: s.Selected >= 0}
	if v.Chosen {
		v.Label = s.Labels[s.Selected]
	}
	for i, label := range s.Labels {
		w := (i+1)*v.PlotWidth/n - i*v.PlotWidth/n
		v.Points = append(v.Points, Point{i, w, shortLabel(label, w-10), i == s.Selected})
	}
	p := light
	if s.Dark {
		p = dark
	}
	for i, series := range s.Series {
		if series.Color != 0 {
			p.colors[i] = series.Color
		}
		hex := strconv.FormatUint(uint64(p.colors[i])|0x1000000, 16)[1:]
		entry := Entry{Name: series.Name, Color: hex}
		if v.Chosen {
			entry.Value = format(series.Values[s.Selected], 6)
		}
		v.Legend = append(v.Legend, entry)
	}
	scene := canvas.Scene{Width: v.PlotWidth, Height: v.PlotHeight}
	a := axisFor(lo, hi, scene.Height)
	if v.Chosen {
		i := s.Selected
		scene.Rect(i*scene.Width/n+1, 0, v.Points[i].Width-2, scene.Height, p.band)
	}
	for i := 0; i <= 4; i++ {
		value := float64(a.top-i) * a.step
		y := a.tick(i)
		h := 20
		if i != 4 {
			h = a.tick(i+1) - y
		}
		v.Ticks = append(v.Ticks, Tick{format(value, 3), h})
		color, stroke := p.grid, 1
		if i == a.top {
			color, stroke = p.zero, 2
		}
		scene.Line(0, y, scene.Width, y, stroke, color)
	}
	if s.Kind == Bar {
		bars(&scene, s, a, p)
	} else {
		lines(&scene, s, a, p)
	}
	plot, err := scene.Encode()
	if err != nil {
		return View{}, err
	}
	v.Plot = plot
	return v, nil
}

func format(value float64, precision int) string {
	if value == 0 {
		return "0"
	}
	return strconv.FormatFloat(value, 'g', precision, 64)
}

func shortLabel(s string, width int) string {
	remaining := width
	end := 0
	for i, r := range s {
		if remaining >= 12 {
			end = i
		}
		remaining -= 8
		if r > 127 {
			remaining -= 4
		}
		if remaining < 0 {
			return s[:end] + "…"
		}
	}
	return s
}
