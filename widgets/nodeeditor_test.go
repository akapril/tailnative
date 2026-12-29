package widgets_test

import (
	"strconv"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/graph"
	"github.com/akapril/tailnative/nodeeditor"
	"github.com/akapril/tailnative/widgets"
)

func TestNodeEditorBindings(t *testing.T) {
	e, err := nodeeditor.New(nodeeditor.Document{Network: graph.Network{Nodes: []graph.Node{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}}, Edges: []graph.Edge{{From: "a", To: "b"}}}}, 3, 2)
	if err != nil {
		t.Fatal(err)
	}
	v := struct{ Editor nodeeditor.View }{}
	refresh := func() {
		v.Editor, err = e.View(600, 280)
		if err != nil {
			t.Fatal(err)
		}
	}
	refresh()
	a := tn.New("nodes", 620, 300).TemplateCompiler(widgets.All().Compile)
	a.On("node", func(ev tn.Event) { e.Select(ev.Value); refresh() })
	a.On("place", func(ev tn.Event) { i, _ := strconv.Atoi(ev.Value); e.Move(e.Selected(), i); refresh() })
	a.On("drop", func(ev tn.Event) { e.Drop(ev.Value); refresh() })
	h, err := a.Headless(`<div class="p-2"><ui-node-editor id="ed" on:select="node" on:move="place" on:drop="drop"/></div>`, &v, false)
	if err != nil {
		t.Fatal(err)
	}
	scene := h.Find("ed-edges").Value
	if h.Find("ed-cell-0").X != 28 || h.Find("ed-edges").W != 600 || h.Find("ed-edges").H != 280 {
		t.Fatal("bounds")
	}
	if err = h.Drop("ed-drag-a", "ed-cell-4"); err != nil {
		t.Fatal(err)
	}
	if h.Find("ed-edges").Value == scene || h.Find("ed-cell-4").X != 228 || h.Find("ed-cell-4").Y != 186 || e.Snapshot().Slots["a"] != 4 {
		t.Fatal("move")
	}
	if err = h.Drop("ed-drag-a", "ed-cell-1"); err != nil || e.Snapshot().Slots["b"] != 4 {
		t.Fatal(err, "swap")
	}
	for _, id := range []string{"ed-node-b", "ed-move-2"} {
		if err = h.Send(id, "click", tn.Event{}); err != nil {
			t.Fatal(err)
		}
	}
	if e.Selected() != "b" || e.Snapshot().Slots["b"] != 2 {
		t.Fatal("button alternative")
	}
}
