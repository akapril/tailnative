package mobile_test

import (
	"strconv"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/canvas"
	"github.com/akapril/tailnative/chart"
	"github.com/akapril/tailnative/diagram"
	"github.com/akapril/tailnative/graph"
	"github.com/akapril/tailnative/nodeeditor"
	"github.com/akapril/tailnative/widgets"
)

func TestMobileVisualizationFrames(t *testing.T) {
	const ui = `<div>
		<ui-chart id="chart" on:select="point"/>
		<ui-graph id="map" on:select="pick"/>
		<ui-diagram id="flow" on:select="pick"/>
		<ui-node-editor id="board" on:select="pick" on:move="move" on:drop="place" on:dragover="hover"/>
	</div>`
	for _, dark := range []bool{false, true} {
		s := chart.Spec{Width: 600, Height: 280, Kind: chart.Line, Selected: -1, Dark: dark,
			Labels: []string{"A <B>", "结束"},
			Series: []chart.Series{{Name: "Edges", Values: []float64{1, -1}}},
		}
		n := graph.Network{Nodes: []graph.Node{{ID: "a&b", Label: s.Labels[0]}, {ID: "end", Label: s.Labels[1]}}, Edges: []graph.Edge{{From: "a&b", To: "end"}}}
		ed, err := nodeeditor.New(nodeeditor.Document{Network: n}, 2, 2)
		if err != nil {
			t.Fatal(err)
		}
		var data struct {
			Chart          chart.View
			Graph, Diagram graph.View
			Editor         nodeeditor.View
		}
		refresh := func() {
			var err error
			data.Chart, err = chart.Layout(s)
			if err != nil {
				t.Fatal(err)
			}
			selected := ""
			if s.Selected >= 0 {
				selected = n.Nodes[s.Selected].ID
			}
			data.Graph, err = graph.Layout(n, 600, 200, selected)
			if err != nil {
				t.Fatal(err)
			}
			data.Diagram, err = diagram.Layout(n, 600, 200, selected)
			if err != nil {
				t.Fatal(err)
			}
			data.Editor, err = ed.View(600, 200)
			if err != nil {
				t.Fatal(err)
			}
		}
		refresh()
		app := tn.New("Visualization", 600, 880).TemplateCompiler(widgets.All().Compile)
		app.On("point", func(e tn.Event) {
			i, err := strconv.Atoi(e.Value)
			if err != nil || i < 0 || i >= len(n.Nodes) || !ed.Select(n.Nodes[i].ID) {
				t.Fatal("bad category", e.Value)
			}
			s.Selected = i
			refresh()
		})
		app.On("pick", func(e tn.Event) {
			if !ed.Select(e.Value) {
				t.Fatal("bad node", e.Value)
			}
			for i, node := range n.Nodes {
				if node.ID == e.Value {
					s.Selected = i
				}
			}
			refresh()
		})
		app.On("place", func(e tn.Event) {
			if !ed.Drop(e.Value) {
				t.Fatal("failed drop", e.Value)
			}
			refresh()
		})
		h, err := app.Headless(ui, &data, dark)
		if err != nil {
			t.Fatal(err)
		}
		frame := mobileFrames(t, h)
		first := frame()
		plots := []string{"chart-plot", "map-edges", "flow-edges", "board-edges"}
		for _, id := range plots {
			p := first[id]
			scene, err := canvas.Decode(p.Value)
			if err != nil || p.Tag != "canvas" || len(scene.Ops) == 0 || p.W != float64(scene.Width) || p.H != float64(scene.Height) {
				t.Fatalf("incorrect dimensions or invalid scene for %s", id)
			}
		}
		for _, id := range []string{"map", "flow", "board"} {
			b := first[id+"-node-a&b"]
			if b.Tag != "button" || b.Value != "a&b" || b.Events["click"] != "pick" || first[id].Type != "stage" {
				t.Fatal("bad node", id, b)
			}
		}
		if x := first["map-node-a&b"].X; x != float64(data.Graph.Nodes[0].X) {
			t.Fatal("lost stage coordinates", x)
		}
		if b := first["chart-point-1"]; b.Value != "1" || b.Events["click"] != "point" {
			t.Fatal(b)
		}
		if err := h.Send("chart-point-1", "click", tn.Event{}); err != nil {
			t.Fatal(err)
		}
		second := frame()
		if second["chart-label"].Text != "结束" || second["flow-node-end"].Bg == first["flow-node-end"].Bg || !data.Editor.Cards[1].Selected {
			t.Fatal("selection did not propagate")
		}
		for _, id := range plots {
			if second[id].ID != first[id].ID || second[id].Value == first[id].Value && id != "board-edges" {
				t.Fatal("unexpected scene patch", id)
			}
		}
		s.Kind = chart.Bar
		if err := h.Send("map-node-a&b", "click", tn.Event{}); err != nil {
			t.Fatal(err)
		}
		third := frame()
		if third["chart-label"].Text != "A <B>" || third["chart-plot"].ID != first["chart-plot"].ID || third["chart-plot"].Value == second["chart-plot"].Value || third["chart-plot"].Value != data.Chart.Plot {
			t.Fatal("bad chart refresh")
		}
		drag := third["board-drag-a&b"]
		if drag.Events["dragover"] != "hover" || drag.Events["drop"] != "place" || third["board-cell-2"].Value != "2" || third["board-move-2"].Events["click"] != "move" {
			t.Fatal("bad mobile drag bindings")
		}
		if err := h.Drop("board-drag-a&b", "board-cell-2"); err != nil {
			t.Fatal(err)
		}
		last := frame()
		if last["board-cell-2"].ID != third["board-cell-0"].ID || last["board-drag-a&b"].ID != drag.ID || last["board-cell-2"].Y <= third["board-cell-0"].Y || last["board-edges"].Value == third["board-edges"].Value || last["board-edges"].ID != third["board-edges"].ID {
			t.Fatal("moving a card must retain its native identity and reroute its edge")
		}
	}
}
