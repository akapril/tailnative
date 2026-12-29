package richtext_test

import (
	"strconv"
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/richtext"
)

func TestLayout(t *testing.T) {
	doc := []richtext.Block{
		{Kind: richtext.Heading, Level: 1, Runs: []richtext.Run{{Text: "Collections"}}},
		{Runs: []richtext.Run{{Text: "New "}, {Text: "地图", Bold: true}, {Text: " and "}, {Text: "tools", Link: "tools"}}},
		{Kind: richtext.ListItem, Marker: "12.", Runs: []richtext.Run{{Text: strings.Repeat("汉字", 50)}}},
		{Kind: richtext.CodeBlock, Runs: []richtext.Run{{Text: "\tcmd()\n\nexit"}}},
		{Kind: richtext.Image, Src: "assets/icon.png", Height: 52},
		{Kind: richtext.Rule},
	}
	v, err := richtext.Layout(doc, 160)
	if err != nil {
		t.Fatal(err)
	}
	checkBounds(t, v)
	wide, err := richtext.Layout(doc, 512)
	if err != nil || len(wide.Lines) >= len(v.Lines) || wide.Height >= v.Height {
		t.Fatal("wrap", err, v, wide)
	}
	if !v.Lines[0].Parts[0].Bold || v.Lines[len(v.Lines)-2].Src != "assets/icon.png" || !v.Lines[len(v.Lines)-1].Rule {
		t.Fatal("structure")
	}
	var markers, links, code int
	for _, l := range v.Lines {
		if l.Marker != "" {
			markers++
		}
		if l.Pre {
			code++
		}
		for _, r := range l.Parts {
			if r.Link == "tools" {
				links++
			}
		}
	}
	if markers != 1 || links != 1 || code != 3 {
		t.Fatalf("markers=%d links=%d code=%d", markers, links, code)
	}
}

func checkBounds(t *testing.T, v richtext.View) {
	t.Helper()
	var height int
	for i, l := range v.Lines {
		height += l.Before + l.Height
		w := l.Inset
		for _, r := range l.Parts {
			if r.Width <= 0 || r.Height > l.Height {
				t.Fatalf("part %v in %v", r, l)
			}
			w += r.Indent + r.Width
		}
		if w > v.Width || l.Index != i+1 {
			t.Fatalf("line %d width %d of %d", i, w, v.Width)
		}
	}
	if v.Height != height {
		t.Errorf("height %d, want %d", v.Height, height)
	}
}

func TestUnicodeAndLongTokens(t *testing.T) {
	for _, cluster := range []string{"你", "A", "e\u0301", "👩🏽‍💻", "🇬🇧", "각", "✈️"} {
		text := strings.Repeat(cluster, 60)
		v, err := richtext.Layout([]richtext.Block{{Runs: []richtext.Run{{Text: text, Link: "doc"}}}}, 96)
		if err != nil {
			t.Fatal(err)
		}
		checkBounds(t, v)
		var got strings.Builder
		for _, l := range v.Lines {
			for _, r := range l.Parts {
				if r.Text != strings.Repeat(cluster, strings.Count(r.Text, cluster)) || r.Link != "doc" {
					t.Fatalf("split %q into %q", cluster, r.Text)
				}
				got.WriteString(r.Text)
			}
		}
		if got.String() != text {
			t.Fatal("lost content", cluster)
		}
	}
}

func TestLimitsAndValidation(t *testing.T) {
	for _, w := range []int{0, 95, 4097} {
		if _, err := richtext.Layout(nil, w); err == nil {
			t.Errorf("width %d", w)
		}
	}
	for _, b := range []richtext.Block{
		{Kind: "unknown"}, {Kind: richtext.Heading, Level: 7},
		{Kind: richtext.Image, Src: "https://example.org/any"}, {Kind: richtext.Image, Src: "//example.org/a"}, {Kind: richtext.Image, Src: "file:///tmp/test"},
		{Kind: richtext.Image, Src: "pic", Height: -1},
		{Runs: []richtext.Run{{Text: "\x00"}}}, {Runs: []richtext.Run{{Text: "\xff"}}},
		{Runs: []richtext.Run{{Text: strings.Repeat("a", richtext.MaxBytes+1)}}},
		{Runs: []richtext.Run{{Text: strings.Repeat("\n", richtext.MaxLines+1)}}},
		{Runs: make([]richtext.Run, richtext.MaxRuns+1)},
	} {
		if _, err := richtext.Layout([]richtext.Block{b}, 240); err == nil {
			t.Errorf("accepted invalid %q", b.Kind)
		}
	}
	if _, err := richtext.Layout(make([]richtext.Block, richtext.MaxBlocks+1), 300); err == nil {
		t.Fatal("block limit")
	}
}

type probe struct{ bytes int }

func (m *probe) MeasureText(s string, size float64, weight int, mono bool, limit float64) tn.TextMetrics {
	m.bytes += len(s)
	return tn.TextMetrics{Width: float64(len(s)) * 8, Height: 20}
}

func TestLongTokenMeasurementCost(t *testing.T) {
	// Repeatedly measuring the whole unconsumed suffix would examine
	// several megabytes for this one token.
	m := new(probe)
	tn.SetTextMeasurer(m)
	defer tn.SetTextMeasurer(nil)
	var token strings.Builder
	for i := 0; i < 4000; i++ {
		token.WriteString(strconv.Itoa(i))
	}
	view, err := richtext.Layout([]richtext.Block{{Runs: []richtext.Run{{Text: token.String()}}}}, 256)
	if err != nil {
		t.Fatal(err)
	}
	checkBounds(t, view)
	if len(view.Lines) < 300 || m.bytes > token.Len()*20 {
		t.Fatalf("measured %d bytes for %d input bytes in %d lines", m.bytes, token.Len(), len(view.Lines))
	}
}
