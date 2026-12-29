package chart

import (
	"math"
	"strconv"
	"strings"
	"testing"

	"github.com/akapril/tailnative/canvas"
)

func example() Spec {
	return Spec{
		Kind: Line, Width: 600, Height: 321, Selected: 1, Labels: []string{"Mon", "Tue", "Wed"},
		Series: []Series{
			{Name: "A", Values: []float64{0, -5, 20}, Color: 0x000123},
			{Name: "B", Values: []float64{16, 7, 11}},
		},
	}
}

func layout(t *testing.T, s Spec) (View, canvas.Scene) {
	t.Helper()
	v, err := Layout(s)
	if err != nil {
		t.Fatal(err)
	}
	plot, err := canvas.Decode(v.Plot)
	if err != nil || plot.Width != v.PlotWidth || plot.Height != v.PlotHeight {
		t.Fatal(err, plot.Width, plot.Height)
	}
	if len(v.Ticks) != 5 || len(v.Points) != len(s.Labels) || len(v.Legend) != len(s.Series) {
		t.Fatal("incomplete frame")
	}
	width := 0
	for i, p := range v.Points {
		if p.Index != i || p.Active != (i == s.Selected) || p.Width < 40 {
			t.Fatal(p)
		}
		width += p.Width
	}
	if width != v.PlotWidth {
		t.Fatal("category alignment")
	}
	offset := 0
	if v.Chosen {
		offset = 1
	}
	y := 10
	for i, tick := range v.Ticks {
		grid := plot.Ops[i+offset]
		if grid.Kind != 'L' || grid.Y != y || grid.B != y || grid.X != 0 || grid.A != plot.Width || (grid.Width == 2) != (tick.Label == "0") {
			t.Fatal(i, tick, grid, y)
		}
		y += tick.Height
	}
	if y != v.PlotHeight+10 {
		t.Fatal("axis height", y)
	}
	return v, plot
}

func TestSelectionAndMarks(t *testing.T) {
	s := example()
	v, plot := layout(t, s)
	if !v.Chosen || v.Label != "Tue" || v.Legend[0] != (Entry{"A", "000123", "-5"}) || v.Legend[1].Value != "7" {
		t.Fatal(v)
	}
	if band := plot.Ops[0]; band.Kind != 'R' || band.X != 1+v.Points[0].Width || band.A != v.Points[1].Width-2 || band.B != plot.Height {
		t.Fatal(band)
	}
	segments, markers, rings := 0, 0, 0
	for _, op := range plot.Ops {
		if op.Kind == 'L' && op.Width == 3 {
			segments++
		}
		if op.Kind == 'E' && op.A >= 8 {
			markers++
		}
		if op.Kind == 'E' && op.A == 14 {
			rings++
		}
	}
	if segments != 4 || markers != 6 || rings != 2 {
		t.Fatal(segments, markers, rings)
	}
	s.Kind = Bar
	bar, bp := layout(t, s)
	if bar.Plot == v.Plot || len(bp.Ops) != 11 {
		t.Fatal("bar count", len(bp.Ops))
	}
	zero := bp.Ops[4].Y
	neg, pos := bp.Ops[6], bp.Ops[7]
	if neg.Kind != 'R' || neg.Y != zero || neg.B <= 0 || pos.Y+pos.B != zero || pos.Y >= zero || neg.X+neg.A >= bp.Ops[9].X {
		t.Fatal(neg, pos, zero)
	}
	s.Dark = true
	dark, _ := layout(t, s)
	if dark.Plot == bar.Plot || dark.Legend[0].Color != bar.Legend[0].Color || dark.Legend[1].Color == bar.Legend[1].Color {
		t.Fatal("palette")
	}
	s.Selected = -1
	none, p := layout(t, s)
	if none.Chosen || none.Label != "" || none.Legend[0].Value != "" || len(p.Ops) != 10 {
		t.Fatal("selection remained")
	}
	s.Labels[1] = "changed"
	s.Series[0].Values[1] = 100
	if v.Points[1].Label != "Tue" || v.Legend[0].Value != "-5" {
		t.Fatal("frame alias")
	}
}

func TestScaleAndLimits(t *testing.T) {
	for _, value := range []float64{-1e300, -0.003, -1e-300, 0, 1e-300, 12, 1e300} {
		s := Spec{Kind: Bar, Width: 600, Height: 280, Selected: -1, Labels: []string{"single"}, Series: []Series{{Name: "a", Values: []float64{value}}}}
		v, p := layout(t, s)
		if value < 0 && v.Ticks[0].Label != "0" || value >= 0 && v.Ticks[4].Label != "0" {
			t.Fatal(value, v.Ticks)
		}
		if value == 0 && len(p.Ops) != 5 || value != 0 && len(p.Ops) != 6 {
			t.Fatal(value, p)
		}
		s.Kind = Line
		_, p = layout(t, s)
		if len(p.Ops) != 6 || p.Ops[5].Kind != 'E' {
			t.Fatal(value, p)
		}
	}
	s := Spec{Kind: Line, Width: 1064, Height: 8192, Selected: 23, Labels: make([]string, 24)}
	for i := range s.Labels {
		s.Labels[i] = strings.Repeat("日期", 8)
	}
	for i := 0; i < 4; i++ {
		values := make([]float64, 24)
		for j := range values {
			values[j] = float64(i*j - 12)
		}
		s.Series = append(s.Series, Series{Name: strconv.Itoa(i), Values: values})
	}
	v, p := layout(t, s)
	if len(p.Ops) > canvas.MaxOps || !strings.HasSuffix(v.Points[1].Label, "…") || v.Label != s.Labels[23] {
		t.Fatal("limit")
	}
	s.Kind = Bar
	layout(t, s)
}

func TestValidation(t *testing.T) {
	for _, tc := range []struct {
		err    error
		change func(*Spec)
	}{
		{ErrData, func(s *Spec) { s.Kind = "pie" }},
		{ErrData, func(s *Spec) { s.Labels = nil }},
		{ErrData, func(s *Spec) { s.Labels = make([]string, MaxLabels+1) }},
		{ErrData, func(s *Spec) { s.Selected = -2 }},
		{ErrData, func(s *Spec) { s.Selected = len(s.Labels) }},
		{ErrData, func(s *Spec) { s.Series = nil }},
		{ErrData, func(s *Spec) { s.Series = make([]Series, MaxSeries+1) }},
		{ErrData, func(s *Spec) { s.Series[0].Values = nil }},
		{ErrData, func(s *Spec) { s.Labels[0] = "\xff" }},
		{ErrData, func(s *Spec) { s.Labels[0] = "a\nb" }},
		{ErrData, func(s *Spec) { s.Series[0].Name = "   " }},
		{ErrSize, func(s *Spec) { s.Width = 599 }},
		{ErrSize, func(s *Spec) { s.Height = 8193 }},
		{ErrSize, func(s *Spec) { s.Labels = make([]string, 13) }},
		{ErrValue, func(s *Spec) { s.Series[0].Color = 0xfaffffff }},
		{ErrValue, func(s *Spec) { s.Series[0].Values[2] = math.Inf(1) }},
		{ErrValue, func(s *Spec) { s.Series[0].Values[2] = math.NaN() }},
		{ErrValue, func(s *Spec) { s.Series[0].Values[2] = math.SmallestNonzeroFloat64 }},
	} {
		s := example()
		tc.change(&s)
		if v, err := Layout(s); err != tc.err || v.Plot != "" || v.Legend != nil {
			t.Fatal(s, v, err)
		}
	}
}

func TestRepeatedLabelsAreIndependent(t *testing.T) {
	s := Spec{Kind: Bar, Width: 700, Height: 400, Selected: 10, Labels: make([]string, 12),
		Series: []Series{{Name: "上游连接", Values: make([]float64, 12)}, {Name: "下游连接", Values: make([]float64, 12)}},
	}
	for i := range s.Labels {
		s.Labels[i] = "重复节点"
		s.Series[0].Values[i] = float64(i)
	}
	v, _ := layout(t, s)
	if v.Label != "重复节点" || v.Points[10].Label != "重复…" || v.Points[9].Active || !v.Points[10].Active || v.Legend[0].Value != "10" {
		t.Fatal("incorrect duplicate label selection", v.Points)
	}
}
