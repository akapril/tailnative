package widgets_test

import (
	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/diagram"
	"github.com/akapril/tailnative/graph"
	"github.com/akapril/tailnative/widgets"
	"testing"
)

func TestNetworkWidgets(t *testing.T) {
	const ui = `<div><ui-graph id="map" on:select="pick"/><ui-diagram id="flow" on:select="pick"/></div>`
	n := graph.Network{Nodes: []graph.Node{{ID: "a&b", Label: "One <A>"}, {ID: "end", Label: "结束"}}, Edges: []graph.Edge{{From: "a&b", To: "end"}}}
	lib := component.Library{widgets.Graph(), widgets.Diagram()}
	for _, dark := range []bool{false, true} {
		var data struct{ Graph, Diagram graph.View }
		update := func(id string) {
			var err error
			data.Graph, err = graph.Layout(n, 360, 210, id)
			if err != nil {
				t.Fatal(err)
			}
			data.Diagram, err = diagram.Layout(n, 360, 210, id)
			if err != nil {
				t.Fatal(err)
			}
		}
		update("")
		app := tn.New("Network", 360, 450).TemplateCompiler(lib.Compile)
		app.On("pick", func(e tn.Event) { update(e.Value) })
		h, err := app.Headless(ui, &data, dark)
		if err != nil {
			t.Fatal(err)
		}
		edges := h.Find("map-edges")
		if edges.W != 360 || edges.H != 210 || h.Find("map-node-a&b").Text != "One <A>" || h.Find("flow-node-end").X != float64(data.Diagram.Nodes[1].X) {
			t.Fatal("bounds or escaping")
		}
		if err := h.Send("flow-node-a&b", "click", tn.Event{Value: "other"}); err != nil || !data.Graph.Nodes[0].Selected || !data.Diagram.Nodes[1].Adjacent || edges.Value == h.Find("map-edges").Value {
			t.Fatal("selection", err)
		}
		if err := h.Send("map-node-end", "click", tn.Event{}); err != nil || !data.Diagram.Nodes[1].Selected {
			t.Fatal("reverse selection", err)
		}
	}
}
