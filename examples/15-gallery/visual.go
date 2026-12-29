package main

import (
	"fmt"
	"os"
	"slices"
	"strconv"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/canvas"
	"github.com/akapril/tailnative/chart"
	"github.com/akapril/tailnative/codeeditor"
	"github.com/akapril/tailnative/diagram"
	"github.com/akapril/tailnative/graph"
	"github.com/akapril/tailnative/markdown"
	"github.com/akapril/tailnative/nodeeditor"
	"github.com/akapril/tailnative/richtext"
)

// visual owns the eight drawing, document and network demos.
// Keep bindings on this address when replacing the example data.
type visual struct {
	Canvas, Source, Note, Focus          string
	Night, Invalid, Bars, NoUndo, NoRedo bool
	Rich, Markdown                       richtext.View
	Editor                               codeeditor.View
	Chart                                chart.View
	Graph, Diagram                       graph.View
	Board                                nodeeditor.View
	code                                 *codeeditor.Editor
	nodes                                *nodeeditor.Editor
	series                               chart.Spec
}

const galleryMarkdown = "# 北岸手记\n\n**清晨六点**，潮水正从堤岸退去。\n\n" +
	"- 沿岸步行 `2.4 km`\n- 记录第一班渡轮\n\n" +
	"> 看见白色灯塔，向东转。\n\n[查看出发地点](pier)"

func (c *visual) reset() {
	*c = visual{
		Source: galleryMarkdown,
		Note:   "点击文中的地点，查看路线提示。",
		code:   codeeditor.New("package main\n\n// 统计本周的渡轮班次\nfunc main() {\n\tweek := []int{12, 15, 13, 17, 16, 20, 21}\n\ttotal := 0\n\tfor _, trips := range week {\n\t\ttotal += trips\n\t}\n\tprintln(total)\n}"),
		series: chart.Spec{
			Kind: chart.Line, Width: 752, Height: 380, Selected: 5, Dark: c.series.Dark,
			Labels: []string{"周一", "周二", "周三", "周四", "周五", "周六", "周日"},
			Series: []chart.Series{
				{Name: "北岸码头", Values: []float64{124, 165, 142, 201, 181, 267, 220}},
				{Name: "南岸码头", Values: []float64{98, 117, 110, 146, 172, 193, 158}},
			},
		},
	}
	c.Editor = c.code.View()
	c.Rich = visualExample(richtext.Layout([]richtext.Block{
		{Kind: richtext.Heading, Level: 1, Runs: []richtext.Run{{Text: "北岸步行指南"}}},
		{Runs: []richtext.Run{{Text: "周末特辑   ", Bold: true}, {Text: "07:30", Code: true}, {Text: "   从码头出发，向东走到白色灯塔。"}}},
		{Kind: richtext.Quote, Runs: []richtext.Run{{Text: "沿堤岸向东，清晨的海风会带来松木的气息。", Emphasis: true}}},
		{Kind: richtext.Rule},
		{Kind: richtext.ListItem, Marker: "01", Runs: []richtext.Run{{Text: "集合地点   ", Bold: true}, {Text: "北岸码头", Link: "pier"}, {Text: "   领取路线卡，等待第一班渡轮。"}}},
		{Kind: richtext.ListItem, Marker: "02", Runs: []richtext.Run{{Text: "终点地标   ", Bold: true}, {Text: "白色灯塔", Link: "tower"}, {Text: "   沿螺旋楼梯登顶，俯瞰海湾。"}}},
	}, 680))
	c.Markdown = visualExample(markdown.Layout(c.Source, 316))
	c.Canvas = coastline(false)
	c.Chart = visualExample(chart.Layout(c.series))
	c.nodes = visualExample(nodeeditor.New(nodeeditor.Document{
		Network: graph.Network{
			Nodes: []graph.Node{{ID: "brief", Label: "选题"}, {ID: "copy", Label: "撰稿"}, {ID: "proof", Label: "校对"}, {ID: "publish", Label: "发布"}, {ID: "art", Label: "配图"}},
			Edges: []graph.Edge{{From: "brief", To: "copy"}, {From: "brief", To: "art"}, {From: "copy", To: "proof"}, {From: "proof", To: "publish"}, {From: "art", To: "publish"}},
		},
		Slots: map[string]int{"brief": 4, "copy": 1, "proof": 2, "art": 9, "publish": 7},
	}, 4, 3))
	c.nodes.Select("copy")
	c.refreshNetwork()
}

// A malformed built-in fixture is a programming error. User input in the
// Markdown and source editors is handled separately from these fixtures.
func visualExample[T any](v T, err error) T {
	if err != nil {
		panic(err)
	}
	return v
}

func (c *visual) refreshNetwork() {
	n, id := c.nodes.Snapshot().Network, c.nodes.Selected()
	c.Graph = visualExample(graph.Layout(n, 752, 380, id))
	c.Diagram = visualExample(diagram.Layout(n, 752, 380, id))
	c.Board = visualExample(c.nodes.View(752, 380))
	c.NoUndo, c.NoRedo = !c.nodes.CanUndo(), !c.nodes.CanRedo()
	for _, p := range c.Graph.Nodes {
		if p.Selected {
			c.Focus = fmt.Sprintf("%s　·　上游 %d　下游 %d", p.Label, p.In, p.Out)
			break
		}
	}
}

func (c *visual) bind(app *tn.App) {
	c.series.Dark = slices.Contains(os.Args, "--dark")
	app.OnThemeChange(func(dark bool) {
		c.series.Dark = dark
		// The first visited page may belong to a different gallery section.
		if len(c.series.Labels) != 0 {
			c.Chart = visualExample(chart.Layout(c.series))
		}
	})
	app.On("vis-sky", func(tn.Event) { c.Night = !c.Night; c.Canvas = coastline(c.Night) })
	app.On("vis-note", func(e tn.Event) {
		switch e.Value {
		case "pier":
			c.Note = "北岸码头　·　沿滨海路入港，在 2 号栈桥集合。"
		case "tower":
			c.Note = "白色灯塔　·　沿堤岸向东 2.4 公里，经过松林后左转。"
		default:
			c.Note = "这里只演示文稿内的地点链接。"
		}
	})
	app.On("vis-markdown", func(e tn.Event) {
		c.Source = e.Value
		doc, err := markdown.Layout(c.Source, 316)
		c.Invalid = err != nil
		if !c.Invalid {
			c.Markdown = doc
		}
		app.Update()
	})
	update := func() { c.Editor = c.code.View(); app.Update() }
	app.On("vis-edit", func(e tn.Event) { c.code.Input(e.Value); update() })
	app.On("vis-query", func(e tn.Event) { c.code.SetQuery(e.Value); update() })
	app.On("vis-replace", func(e tn.Event) { c.code.SetReplacement(e.Value); update() })
	app.On("vis-action", func(e tn.Event) { c.code.Action(e.Value); update() })
	app.On("vis-line", func(e tn.Event) {
		if n, err := strconv.Atoi(e.Value); err == nil && c.code.GoTo(n) {
			update()
		}
	})
	app.On("vis-point", func(e tn.Event) {
		i, err := strconv.Atoi(e.Value)
		if err == nil && i >= 0 && i < len(c.series.Labels) {
			c.series.Selected = i
			c.Chart = visualExample(chart.Layout(c.series))
		}
	})
	app.On("vis-kind", func(tn.Event) {
		c.Bars = !c.Bars
		c.series.Kind = chart.Line
		if c.Bars {
			c.series.Kind = chart.Bar
		}
		c.Chart = visualExample(chart.Layout(c.series))
	})
	app.On("vis-select", func(e tn.Event) {
		if c.nodes.Select(e.Value) {
			c.refreshNetwork()
		}
	})
	app.On("vis-move", func(e tn.Event) {
		if i, err := strconv.Atoi(e.Value); err == nil && c.nodes.Move(c.nodes.Selected(), i) {
			c.refreshNetwork()
		}
	})
	app.On("vis-hover", func(e tn.Event) {
		if c.nodes.Hover(e.Value) {
			c.Board = visualExample(c.nodes.View(752, 380))
		}
	})
	app.On("vis-drop", func(e tn.Event) { c.nodes.Drop(e.Value); c.refreshNetwork() })
	app.On("vis-undo", func(tn.Event) { c.nodes.Undo(); c.refreshNetwork() })
	app.On("vis-redo", func(tn.Event) { c.nodes.Redo(); c.refreshNetwork() })
}

// Draw a harbor in the same logical coordinates for both palettes.
func coastline(night bool) string {
	s := canvas.Scene{Width: 752, Height: 364}
	sky, sea, far, near, light := uint32(0xfed8ad), uint32(0x5ba5b1), uint32(0xc0847d), uint32(0x334968), uint32(0xfffbcd)
	if night {
		sky, sea, far, near, light = 0x1e305a, 0x255584, 0x455580, 0x13233f, 0xb2eae6
	}
	s.Rect(0, 0, 752, 364, sky)
	if night {
		for i := 0; i < 32; i++ {
			s.Ellipse(14+i*83%727, 13+i*13%126, 3, 3, light)
		}
	}
	s.Ellipse(460, 44, 124, 124, light)
	if night {
		s.Ellipse(497, 27, 111, 111, sky)
	}
	for i, h := range []int{100, 120, 75, 140, 96, 54, 80, 43, 58, 25, 30, 51, 33, 67, 84, 101} {
		x := i * 47
		s.Rect(x, 214-h, 47, h, far)
		if night {
			for j := 0; j < 3; j++ {
				s.Rect(x+7+j*12, 224-h, 5, 8, light)
			}
		}
	}
	s.Rect(0, 214, 752, 150, sea)
	for i := 0; i < 26; i++ {
		x, y := 20+i*149%655, 228+i*27%120
		s.Line(x, y, x+18+i%5*8, y, 2, light)
	}
	for i := 0; i < 9; i++ {
		y := 225 + i*10
		s.Line(457+i*4, y, 588-i*4, y, 3, light)
	}
	s.Rect(0, 272, 306, 15, near)
	for i := 0; i < 7; i++ {
		s.Rect(14+44*i, 286, 10, 50, near)
	}
	s.Rect(177, 116, 48, 156, 0xfff1ce)
	for i := 0; i < 3; i++ {
		s.Rect(177, 126+i*52, 48, 23, 0xe66746)
	}
	s.Rect(166, 108, 70, 10, near)
	s.Rect(182, 75, 38, 33, near)
	s.Rect(189, 82, 24, 20, light)
	s.Ellipse(176, 55, 50, 36, near)
	s.Line(201, 41, 201, 61, 4, near)
	return visualExample(s.Encode())
}
