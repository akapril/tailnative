package nodeeditor

import (
	"github.com/akapril/tailnative/graph"
	"reflect"
	"testing"
)

func sample() Document {
	return Document{Network: graph.Network{Nodes: []graph.Node{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "Beta"}, {ID: "c", Label: "C"}}, Edges: []graph.Edge{{From: "a", To: "b"}}}}
}
func TestEditsAndHistory(t *testing.T) {
	d := sample()
	e, err := New(d, 2, 2)
	if err != nil {
		t.Fatal(err)
	}
	d.Network.Nodes[0].ID = "x"
	first := e.Snapshot()
	if e.Selected() != "a" || e.Select("x") || !e.Select("b") || e.CanUndo() {
		t.Fatal("selection")
	}
	if !e.Hover("b\n3") || !e.Drop("b\n3") || e.Snapshot().Slots["b"] != 3 {
		t.Fatal("drop")
	}
	if !e.Move("a", 2) || e.Snapshot().Slots["c"] != 0 || e.Selected() != "a" {
		t.Fatal("swap")
	}
	if !e.Rename("a", "A") || !e.Connect("b", "c") || !e.Disconnect("a", "b") || !e.Add(graph.Node{ID: "d", Label: "D"}) {
		t.Fatal("updates")
	}
	if e.Selected() != "d" || e.Snapshot().Slots["d"] != 1 || e.Add(graph.Node{ID: "e", Label: "E"}) {
		t.Fatal("capacity")
	}
	if !e.Remove("b") || len(e.Snapshot().Network.Edges) != 0 {
		t.Fatal("cascade")
	}
	last := e.Snapshot()
	for i := 0; i < 7; i++ {
		if !e.Undo() {
			t.Fatal("missing undo", i)
		}
	}
	if e.Undo() || !reflect.DeepEqual(first, e.Snapshot()) {
		t.Fatal("history")
	}
	for e.Redo() {
	}
	if !reflect.DeepEqual(last, e.Snapshot()) {
		t.Fatal("redo")
	}
	if !e.Undo() || !e.Rename("b", " new ") || e.CanRedo() {
		t.Fatal("branch")
	}
}
func TestRejectedChangesAreAtomic(t *testing.T) {
	for _, bad := range [][2]int{{0, 1}, {2, 1}, {100000000, 100000000}, {-1, 4}} {
		if _, err := New(sample(), bad[0], bad[1]); err == nil {
			t.Fatal(bad)
		}
	}
	for _, m := range []map[string]int{{}, {"a": 0, "b": 0, "c": 2}, {"a": 0, "b": 5, "c": 2}, {"x": 0, "b": 1, "c": 2}} {
		doc := sample()
		doc.Slots = m
		if _, err := New(doc, 2, 2); err == nil {
			t.Fatal(m)
		}
	}
	e, _ := New(sample(), 2, 2)
	a := e.Snapshot()
	a.Network.Nodes[0].Label = "bad"
	a.Slots["a"] = 3
	if e.Snapshot().Network.Nodes[0].Label != "Alpha" || e.Snapshot().Slots["a"] != 0 {
		t.Fatal("aliased state")
	}
	if e.Rename("z", "x") || e.Rename("a", " ") || e.Remove("") || e.Move("a", 0) || e.Move("a", -1) || e.Move("z", 2) || e.Add(graph.Node{ID: "a", Label: "1"}) || e.Connect("a", "a") || e.Connect("a", "b") || e.Connect("a", "z") || e.Disconnect("b", "c") || e.Drop("a\n-1") || e.Drop("a\n2\n") || e.Drop("a\n03") || e.CanUndo() {
		t.Fatal("invalid changes")
	}
	for _, id := range []string{"a", "b", "c"} {
		if !e.Remove(id) {
			t.Fatal(id)
		}
	}
	if e.Selected() != "" || !e.Add(graph.Node{ID: "d", Label: "D"}) || !e.Undo() || e.Selected() != "" {
		t.Fatal("empty")
	}
	for i := 0; i < 70; i++ {
		e.Add(graph.Node{ID: "x", Label: "X"})
		e.Remove("x")
	}
	count := 0
	for e.Undo() {
		count++
	}
	if count != 32 {
		t.Fatal("history bound", count)
	}
}

func TestViewAndHover(t *testing.T) {
	e, _ := New(sample(), 2, 2)
	if _, err := e.View(340, 400); err == nil {
		t.Fatal("undersized")
	}
	if _, err := e.View(400, 9000); err == nil {
		t.Fatal("oversized")
	}
	e.Hover("a\n3")
	v, err := e.View(400, 220)
	if err != nil || len(v.Cards) != 3 || len(v.Empty) != 1 || v.Empty[0].Slot != 3 || !v.Empty[0].Hover || !v.Cards[0].Selected || !v.Cards[1].Adjacent || v.Cards[0].Out != 1 || v.Scene == "" {
		t.Fatal(v, err)
	}
	e.Hover("a\n")
	if e.Hover("a\n1") == false || e.CanUndo() {
		t.Fatal("preview")
	}
	v, _ = e.View(400, 220)
	if !v.Cards[1].Hover || v.Empty[0].Hover {
		t.Fatal("wrong target")
	}
}
