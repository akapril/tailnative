package mobile_test

import (
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/mobile"
	"github.com/akapril/tailnative/tabs"
	"github.com/akapril/tailnative/treeview"
	"github.com/akapril/tailnative/widgets"
)

func TestNavigationKeepsMobileBindings(t *testing.T) {
	tree, err := treeview.New([]treeview.Node{
		{ID: "r", Label: "Root"}, {ID: "c", Parent: "r", Label: "Child"},
		{ID: "d", Label: "Other"},
	}, 4)
	if err != nil {
		t.Fatal(err)
	}
	tree.Toggle("r")
	bar, err := tabs.New([]tabs.Tab{
		{ID: "home", Label: "Home"}, {ID: "c", Label: "Child", Closable: true}, {ID: "d", Label: "Other"},
	}, 2)
	if err != nil {
		t.Fatal(err)
	}
	data := struct {
		Tree treeview.View
		Tabs tabs.View
	}{tree.View(), bar.View()}
	app := tn.New("Files", 390, 740).TemplateCompiler(widgets.All().Compile)
	app.On("toggle", func(e tn.Event) { tree.Toggle(e.Value); data.Tree = tree.View() })
	app.On("activate", func(e tn.Event) { bar.Activate(e.Value); data.Tabs = bar.View() })
	app.On("right", func(e tn.Event) { bar.Move(1); data.Tabs = bar.View() })
	h, err := app.Headless(`<div>
        <ui-tabs id="docs" on:change="activate" on:close="close" on:prev="left" on:next="right"/>
        <ui-tree-view id="nav" on:select="pick" on:toggle="toggle" on:prev="prev" on:next="next"/>
    </div>`, &data, false)
	if err != nil {
		t.Fatal(err)
	}

	var rec tn.Reconciler
	frame := func(click string) map[string]uint32 {
		t.Helper()
		if click != "" {
			if err := h.Send(click, "click", tn.Event{}); err != nil {
				t.Fatal(err)
			}
		}
		_, root := rec.Reconcile(h.Root())
		ids := map[string]uint32{}
		var visit func(mobile.RenderNode)
		visit = func(n mobile.RenderNode) {
			if event := n.Events["click"]; event != "" {
				ids[event+"/"+n.Value] = n.ID
			}
			for _, child := range n.Children {
				visit(child)
			}
		}
		visit(mobile.ConvertReconciled(root))
		return ids
	}

	before := frame("")
	active := frame("docs-activate-c")
	shifted := frame("docs-next")
	folded := frame("nav-toggle-r")
	if before["activate/d"] != 0 || active["activate/home"] == 0 || shifted["activate/home"] != 0 || shifted["activate/d"] == 0 || bar.Active() != "d" {
		t.Fatal("tab changes did not shift the mobile window")
	}
	if shifted["pick/c"] == 0 || folded["pick/c"] != 0 {
		t.Fatal("collapsing a branch did not remove its child binding")
	}
	for _, key := range []string{"toggle/r", "pick/d", "activate/c", "close/c"} {
		id := before[key]
		if id == 0 || active[key] != id || shifted[key] != id || folded[key] != id {
			t.Fatalf("lost native ID or binding for %q", key)
		}
	}
}
