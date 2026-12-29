package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strconv"
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/graph"
)

func start(t *testing.T, path string, dark bool) (*flow, *tn.Headless, func(...string)) {
	t.Helper()
	f, err := openFlow(path)
	if err != nil {
		t.Fatal(err)
	}
	f.app.TriggerThemeChange(dark)
	h, err := f.app.Headless(ui, &f.v, dark)
	if err != nil {
		t.Fatal(err)
	}
	return f, h, func(ids ...string) {
		t.Helper()
		for _, id := range ids {
			if err := h.Send(id, "click", tn.Event{}); err != nil {
				t.Fatalf("%s: %v", id, err)
			}
			if f.v.Nodes > 0 && f.v.Problem != "" {
				t.Fatalf("%s: %s", id, f.v.Problem)
			}
		}
	}
}

func TestEditingAcrossViews(t *testing.T) {
	path := filepath.Join(t.TempDir(), "network.json")
	f, h, click := start(t, path, false)
	if !f.v.Clean || f.v.Name != "文稿编辑" || f.v.In != 1 || f.v.Out != 2 || h.Find("save") != nil {
		t.Fatal("startup")
	}
	initial := h.Find("board-edges").Value
	if err := h.Drop("board-drag-copy", "board-cell-5"); err != nil {
		t.Fatal(err)
	}
	if f.v.Clean || h.Find("board-move-5") != nil || h.Find("board-edges").Value == initial {
		t.Fatal("move")
	}
	click("undo")
	if !f.v.Clean || h.Find("board-edges").Value != initial {
		t.Fatal("undo")
	}
	click("redo", "graph", "network-node-brief", "diagram", "pipeline-node-design", "chart")
	if f.v.Name != "版面设计" || f.v.Chart.Label != f.v.Name || f.v.Chart.Legend[0].Value != "2" {
		t.Fatal("shared selection", f.v.Chart.Legend)
	}
	before := f.v.Chart.Plot
	click("kind")
	if before == f.v.Chart.Plot {
		t.Fatal("chart mode")
	}
	click("counts-point-1", "link", "board-node-brief")
	if !f.v.Alert || f.v.Edges != 7 || f.v.Mode != "edit" {
		t.Fatal("cycle")
	}
	click("link", "board-node-art", "chart")
	if f.v.Chart.Legend[1].Value != "3" || f.v.Edges != 8 {
		t.Fatal("counts")
	}
	click("edit", "link", "out-art")
	if f.v.Edges != 7 || h.Find("out-art") != nil {
		t.Fatal("disconnect")
	}
	click("undo", "add", "remove", "board-node-copy")
	if err := h.Send("label", "change", tn.Event{Value: "编辑 & <审阅>"}); err != nil {
		t.Fatal(err)
	}
	click("chart")
	if !f.v.Alert || f.v.Mode != "edit" || !f.v.Pending {
		t.Fatal("unconfirmed title")
	}
	click("rename")
	if !strings.Contains(h.Find("board-node-copy").Text, "编辑 &") {
		t.Fatal("label escaped incorrectly")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("premature write")
	}
	click("save")
	q, hh, next := start(t, path, true)
	if !reflect.DeepEqual(f.saved, q.saved) || !q.v.Clean || q.saved.Slots["copy"] != 5 || hh.Find("out-art") == nil {
		t.Fatal("reload")
	}
	next("board-move-1", "link", "link", "undo")
	if !q.v.Clean {
		t.Fatal("undo to saved")
	}
}
func TestRenameAndConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.json")
	f, h, click := start(t, path, true)
	g, _, other := start(t, path, false)
	for _, name := range []string{" ", strings.Repeat("m", 129)} {
		if err := h.Send("label", "change", tn.Event{Value: name}); err != nil {
			t.Fatal(err)
		}
		click("rename")
		if !f.v.Pending || !f.v.Alert {
			t.Fatal("invalid name")
		}
		click("link")
		if f.v.Pending || f.v.Draft != f.v.Name {
			t.Fatal("cancel")
		}
	}
	click("add", "save")
	other("remove", "save")
	q, err := openFlow(path)
	if err != nil || !reflect.DeepEqual(q.saved, f.saved) || g.v.Clean || !g.v.Alert {
		t.Fatal("conflict", err)
	}
}
func TestCapacityAndEmpty(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.json")
	f, h, click := start(t, path, true)
	for f.v.Nodes < 12 {
		click("add")
	}
	if h.Find("add") != nil {
		t.Fatal("grid full")
	}
	click("graph", "diagram", "chart", "edit")
	for i := 12; i > 0; i-- {
		click("remove")
		if f.v.Nodes != i-1 {
			t.Fatal("remove", strconv.Itoa(i))
		}
	}
	click("save")
	q, hh, next := start(t, path, false)
	if q.v.Nodes != 0 || hh.Find("remove") != nil {
		t.Fatal("empty")
	}
	next("chart", "add", "diagram", "graph", "chart")
}
func TestInvalidFiles(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.json")
	d := starter()
	d.Network.Edges = append(d.Network.Edges, graph.Edge{From: "publish", To: "brief"})
	raw, _ := json.Marshal(d)
	for _, src := range []string{"{", "{}", string(raw), `{"Slots":{"unknown":1}}`} {
		if err := os.WriteFile(path, []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := openFlow(path); err == nil {
			t.Fatal(src)
		}
	}
}
