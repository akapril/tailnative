package widgets_test

import (
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/tabs"
	"github.com/akapril/tailnative/treeview"
	"github.com/akapril/tailnative/widgets"
)

func TestNavigationEmptyAndSlots(t *testing.T) {
	const src = `<div>
 <ui-tabs id="docs" data=".Strip" on:change="change" on:close="close" on:prev="prev" on:next="next" empty-label="Closed">
  <button id="new" on:click="new">New</button>
 </ui-tabs>
 <ui-tree-view id="nav" data=".Folders" on:select="select" on:toggle="toggle" on:prev="prev" on:next="next" empty-label="No match">
  <button id="clear" on:click="clear">Clear</button>
 </ui-tree-view>
 </div>`
	a := tn.New("Empty", 460, 400).TemplateCompiler(widgets.All().Compile)
	h, err := a.Headless(src, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	for id, want := range map[string]string{"docs-empty": "Closed", "nav-empty": "No match", "new": "New", "clear": "Clear"} {
		if n := h.Find(id); n == nil || n.Text != want || n.W <= 0 || n.H <= 0 {
			t.Fatalf("missing %s: %+v", id, n)
		}
	}
	for _, id := range []string{"nav-next", "nav-prev", "docs-prev", "docs-next"} {
		if h.Find(id) != nil {
			t.Fatalf("empty view allows %s", id)
		}
	}
}

func TestNavigationTemplateRequiresBindings(t *testing.T) {
	for src, want := range map[string]string{
		`<ui-tabs id="t" on:change="open" on:prev="back" on:next="forward"/>`:        "on:close",
		`<ui-tree-view id="f" on:select="select" on:prev="back" on:next="forward"/>`: "on:toggle",
	} {
		if _, err := widgets.All().Compile(src); err == nil || !strings.Contains(err.Error(), want) {
			t.Fatalf("want missing %s in %s, got %v", want, src, err)
		}
	}
}

func TestNavigationActionsAndDisabledNodes(t *testing.T) {
	data := struct {
		Outline   treeview.View
		Documents tabs.View
	}{
		Outline: treeview.View{Page: 1, Pages: 2, Rows: []treeview.Row{
			{ID: "r", Label: "Root", Branch: true, Expanded: true, Indent: "pl-[0px]"},
			{ID: "a&b", Label: "A < B", Depth: 1, Selected: true, Indent: "pl-[16px]"},
			{ID: "lock", Label: "Locked", Disabled: true},
		}},
		Documents: tabs.View{Overflow: true, HasPrev: true, HasNext: true, Items: []tabs.Item{
			{ID: "pinned", Label: "Home"},
			{ID: "a&b", Label: "My <file>", Active: true, Dirty: true, Closable: true},
			{ID: "lock", Label: "Locked", Disabled: true, Closable: true},
		}},
	}
	const src = `<div>
  <ui-tabs id="docs" data=".Documents" on:change="open" on:close="close" on:prev="left" on:next="right"/>
  <ui-tree-view id="nav" label-width="w-28" data=".Outline" on:select="select" on:toggle="toggle" on:prev="back" on:next="more"/>
 </div>`
	a := tn.New("nav", 600, 420).TemplateCompiler(widgets.All().Compile)
	var last tn.Event
	for _, name := range []string{"open", "close", "left", "right", "toggle", "select", "back", "more"} {
		a.On(name, func(e tn.Event) { last = e })
	}
	h, err := a.Headless(src, &data, true)
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"docs-close-pinned", "docs-activate-lock", "docs-close-lock", "nav-prev", "nav-select-lock", "nav-toggle-a&b"} {
		if h.Find(id) != nil {
			t.Fatalf("unexpected action %s", id)
		}
	}
	if n := h.Find("nav-select-a&b"); n == nil || n.W != 112 {
		t.Fatalf("configured label width lost: %+v", n)
	}
	if n := h.Find("nav-row-a&b"); n == nil || n.Style.PadLeft != 16 || n.Key != "node-a&b" || !n.Style.Bg.Set {
		t.Fatalf("lost indentation or identity: %+v", n)
	}
	if n := h.Find("docs-activate-a&b"); n == nil || n.Text != "●  My <file>" || n.W <= 0 || n.H <= 0 {
		t.Fatalf("lost tab text or layout: %+v", n)
	}
	for _, act := range []struct{ id, handler, value string }{
		{"nav-toggle-r", "toggle", "r"}, {"nav-select-a&b", "select", "a&b"}, {"nav-next", "more", ""},
		{"docs-activate-pinned", "open", "pinned"}, {"docs-close-a&b", "close", "a&b"}, {"docs-prev", "left", ""}, {"docs-next", "right", ""},
	} {
		if err := h.Send(act.id, "click", tn.Event{}); err != nil || last.Name != act.handler || last.Value != act.value {
			t.Fatalf("%s: got %+v %v", act.id, last, err)
		}
	}
	data.Outline.Rows[0].Filtering = true
	data.Documents.Overflow = false
	data.Documents.Items[1].Dirty = false
	if err := h.Render(); err != nil {
		t.Fatal(err)
	}
	if h.Find("nav-toggle-r") != nil || h.Find("docs-next") != nil || h.Find("docs-activate-a&b").Text != "My <file>" {
		t.Fatal("stale controls after update")
	}
}
