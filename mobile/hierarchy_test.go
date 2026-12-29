package mobile_test

import (
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/cascader"
	"github.com/akapril/tailnative/mobile"
	"github.com/akapril/tailnative/pagination"
	"github.com/akapril/tailnative/treeselect"
	"github.com/akapril/tailnative/treeview"
	"github.com/akapril/tailnative/virtuallist"
	"github.com/akapril/tailnative/widgets"
)

// Capture the protocol nodes after each render, retaining wire IDs and
// indexing by the original template IDs for assertions.
func mobileFrames(t *testing.T, h *tn.Headless) func() map[string]mobile.RenderNode {
	var rec tn.Reconciler
	return func() map[string]mobile.RenderNode {
		t.Helper()
		if err := h.Render(); err != nil {
			t.Fatal(err)
		}
		first := rec.Prev() == nil
		ops, root := rec.Reconcile(h.Root())
		for _, op := range ops {
			if !first && op.Op == tn.PatchReplace {
				t.Fatal("patch replaced the entire document")
			}
		}
		nodes := map[string]mobile.RenderNode{}
		var visit func(*tn.ReconciledNode, mobile.RenderNode)
		visit = func(r *tn.ReconciledNode, n mobile.RenderNode) {
			if n.ID == 0 || n.ID != r.ID || len(n.Children) != len(r.Children) {
				t.Fatalf("invalid wire tree at %q", r.Node.ID)
			}
			if r.Node.ID != "" {
				nodes[r.Node.ID] = n
			}
			for i, child := range n.Children {
				visit(r.Children[i], child)
			}
		}
		visit(root, mobile.ConvertReconciled(root))
		return nodes
	}
}

func TestMobileHierarchy(t *testing.T) {
	const page = `<div id="root"><button id="behind">Outside</button>
	<ui-dialog id="form" title="Places" on:cancel="dismiss" on:confirm="save">
	 <ui-tree-select id="area" on:action="area" on:select="selectArea" on:toggle="toggle" on:query="search" on:submit="enter" on:up="up" on:down="down" on:escape="escape"/>
	 <ui-cascader id="venue" on:action="venue" on:select="drill"/>
	</ui-dialog></div>`
	nodes := []treeview.Node{
		{ID: "city", Label: "华东"},
		{ID: "a&b", Parent: "city", Label: "上海 <A>"},
		{ID: "off", Parent: "city", Label: "Closed", Disabled: true},
		{ID: "other", Label: "Remote"},
		{ID: "next", Label: "Other"},
	}
	tree, err := treeselect.New(nodes, 4)
	if err != nil {
		t.Fatal(err)
	}
	venue, err := cascader.New(nodes, 4)
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		TreeSelect treeselect.View
		Cascader   cascader.View
	}
	h, err := tn.New("Places", 360, 740).TemplateCompiler(widgets.All().Compile).Headless(page, &data, true)
	if err != nil {
		t.Fatal(err)
	}
	render := mobileFrames(t, h)
	frame := func(panel string) map[string]mobile.RenderNode {
		t.Helper()
		data.TreeSelect, data.Cascader = tree.View(), venue.View()
		n := render()
		if !n["behind"].Disabled || n["form"].Overlay != "dialog" || n["area"].Disabled || n["venue"].Disabled {
			t.Fatal("broken modal state")
		}
		layers := n["root"].Children
		if panel == "" {
			if len(layers) != 2 {
				t.Fatal("open panel after dismissal")
			}
		} else {
			p := n[panel+"-panel"]
			if len(layers) != 3 || layers[2].ID != p.ID || p.Disabled || p.Overlay != "popover" || p.W <= 0 || p.H <= 0 || p.X < 0 || p.Y < 0 || p.X+p.W > 360 || p.Y+p.H > 740 {
				t.Fatalf("panel %s hidden or outside portrait viewport", panel)
			}
		}
		return n
	}
	initial := frame("")
	tree.Action(initial["area"].Value)
	open := frame("area")
	q := open["area-query"]
	if q.Events["change"] != "search" || q.Events["submit"] != "enter" || !tree.Toggle(open["area-toggle-city"].Value) {
		t.Fatal("tree bindings")
	}
	expanded := frame("area")
	leaf := expanded["area-opt-a&b"]
	if leaf.Events["click"] != "selectArea" || leaf.Value != "a&b" || !expanded["area-opt-off"].Disabled || expanded["area-next"].Value != "next" {
		t.Fatal("expanded tree bindings")
	}
	tree.Input("上海")
	filtered := frame("area")
	if filtered["area-query"].ID != q.ID || filtered["area-query"].Value != "上海" || filtered["area-opt-a&b"].ID != leaf.ID || !filtered["area-toggle-city"].Disabled || !tree.Choose(leaf.Value) {
		t.Fatal("filtering replaced the editor or retained leaf")
	}
	after := frame("")
	if after["area"].ID != initial["area"].ID || !strings.Contains(after["area"].Text, "华东 / 上海 <A>") || after["venue"].ID != initial["venue"].ID {
		t.Fatal("field commit")
	}
	venue.Action(after["venue"].Value)
	top := frame("venue")
	if top["venue-opt-city"].Events["click"] != "drill" || !venue.Choose(top["venue-opt-city"].Value) {
		t.Fatal("missing branch action")
	}
	level := frame("venue")
	if !level["venue-opt-off"].Disabled || level["venue-back"].Value != "back" || level["venue-trail"].Text != "华东" || !venue.Choose(level["venue-opt-a&b"].Value) {
		t.Fatal("drilling lost leaf state")
	}
	if item := frame("")["venue"]; item.ID != initial["venue"].ID || !strings.Contains(item.Text, "华东 / 上海 <A>") {
		t.Fatal("missing venue")
	}
}

func TestMobileVirtualPages(t *testing.T) {
	const page = `<div><ui-virtual-list id="feed" on:scroll="scroll">
	 <button id="cell-{{.Data}}" value="{{.Data}}" class="h-full" on:click="open">{{.Data}}</button>
	</ui-virtual-list><ui-pagination id="pages" on:action="page"/></div>`
	pages, err := pagination.New(100000, 1000)
	if err != nil {
		t.Fatal(err)
	}
	var data struct {
		List       virtuallist.View[int]
		Pagination pagination.View
	}
	list, err := virtuallist.New(1000, 40, 240, 2, func(i int) int { return data.Pagination.Start + i })
	if err != nil {
		t.Fatal(err)
	}
	h, err := tn.New("Browse", 320, 640).TemplateCompiler(widgets.All().Compile).Headless(page, &data, false)
	if err != nil {
		t.Fatal(err)
	}
	render := mobileFrames(t, h)
	frame := func() map[string]mobile.RenderNode {
		data.Pagination = pages.View()
		data.List = list.View()
		return render()
	}
	start := frame()
	feed := start["feed"]
	if !feed.ScrollY || feed.Events["scroll"] != "scroll" || len(feed.Children) > 10 || start["cell-5"].ID == 0 || start["pages-next"].Events["click"] != "page" || !start["pages-prev"].Disabled || start["pages-jump"].ID != 0 {
		t.Fatal("initial rows or bindings")
	}
	for _, c := range start["pages"].Children {
		if c.X < 0 || c.X+c.W > 320 {
			t.Fatalf("pagination spills outside the screen at %.1f + %.1f", c.X, c.W)
		}
	}
	list.Scroll("120")
	next := frame()
	if next["feed"].ID != feed.ID || next["cell-5"].ID != start["cell-5"].ID || next["cell-0"].ID != 0 || len(next["feed"].Children) > 12 || next["pages-next"].ID != start["pages-next"].ID {
		t.Fatal("scroll recycled retained cells or lost pagination")
	}
	if !pages.Action(next["pages-page-100"].Value) || list.Reset(1000) != nil {
		t.Fatal("page action")
	}
	last := frame()
	if last["feed"].ID == 0 || last["feed"].ID == feed.ID || last["pages-next"].ID != start["pages-next"].ID || !last["pages-next"].Disabled || last["pages-prev"].Disabled || last["cell-99000"].Events["click"] != "open" {
		t.Fatal("page reset lost bindings")
	}
	list.Scroll("39760")
	end := frame()
	if end["cell-99999"].Value != "99999" || end["feed"].ID != last["feed"].ID || len(end["feed"].Children) > 10 {
		t.Fatal("last row")
	}
}
