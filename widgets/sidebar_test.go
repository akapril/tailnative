package widgets_test

import (
	"strconv"
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/sidebar"
	"github.com/akapril/tailnative/treeview"
	"github.com/akapril/tailnative/widgets"
)

func TestSidebarAndBreadcrumb(t *testing.T) {
	nodes := []treeview.Node{
		{ID: "home", Label: "Home"},
		{ID: "locked", Label: "Locked", Disabled: true, Parent: "home"},
		{ID: "group", Label: "Topics", Parent: "locked"},
		{ID: "a&b", Label: "<Draft>", Parent: "group"},
		{ID: "other", Label: "<Draft>"},
	}
	nav, err := sidebar.New(nodes, "a&b")
	if err != nil {
		t.Fatal(err)
	}
	if err := nav.SetShortcuts(map[string]string{"a&b": "草"}); err != nil {
		t.Fatal(err)
	}
	data := struct{ Nav sidebar.View }{nav.View()}
	lib := component.Library{widgets.Sidebar(), widgets.Breadcrumb()}
	app := tn.New("Library", 760, 480).TemplateCompiler(lib.Compile)
	app.On("select", func(e tn.Event) {
		if !nav.Select(e.Value) {
			t.Fatal("rejected", e.Value)
		}
		data.Nav = nav.View()
	})
	app.On("toggle", func(tn.Event) { nav.Toggle(); data.Nav = nav.View() })
	const page = `<div class="flex-row">
	  <ui-sidebar id="side" title="资料" collapse-label="‹" expand-label="›" on:toggle="toggle" on:select="select"/>
	  <div id="main" class="flex-1 h-full">
	    <ui-breadcrumb id="trail" on:select="select" separator="/"/>
	  </div>
	</div>`
	h, err := app.Headless(page, &data, false)
	if err != nil {
		t.Fatal(err)
	}
	click := func(id string) {
		t.Helper()
		if err := h.Send(id, "click", tn.Event{}); err != nil {
			t.Fatal(id, err)
		}
	}
	if h.Find("side").W != 224 || h.Find("main").X != 224 || h.Find("side-title").Text != "资料" || h.Find("side-item-locked") != nil || h.Find("side-toggle").Text != "‹" {
		t.Fatal("initial layout")
	}
	if h.Find("trail-current").Text != "<Draft>" || h.Find("trail-item-a&b") != nil || h.Find("trail-gap") == nil || h.Find("trail-item-group").Value != "group" {
		t.Fatal("initial breadcrumb")
	}
	if h.Send("trail-current", "click", tn.Event{}) == nil || h.Send("side-item-locked", "click", tn.Event{}) == nil {
		t.Fatal("current segment or disabled row was clickable")
	}
	var rec tn.Reconciler
	_, before := rec.Reconcile(h.Root())
	click("side-toggle")
	if h.Find("side").W != 80 || h.Find("main").X != 80 || h.Find("side-title") != nil || h.Find("side-toggle").Text != "›" || h.Find("side-item-a&b").Text != "草" || nav.Selected() != "a&b" {
		t.Fatal("collapsed layout")
	}
	list := h.Find("side-list")
	if row := list.Children[0]; row.X+row.W/2 != list.W/2 {
		t.Fatal("collapsed buttons should align with the toggle")
	}
	_, after := rec.Reconcile(h.Root())
	for _, id := range []string{"side-toggle", "side-list", "side-item-a&b", "trail-current"} {
		if prev := shellID(before, id); prev == 0 || prev != shellID(after, id) {
			t.Fatal("remounted", id)
		}
	}
	click("trail-item-group")
	if nav.Selected() != "group" || h.Find("trail-gap") != nil || h.Find("trail-item-locked") != nil || h.Find("trail-current").Text != "Topics" {
		t.Fatal("ancestor switch")
	}
	click("trail-item-home")
	click("side-item-other")
	click("side-toggle")
	click("side-item-a&b")
	if !nav.View().Rows[3].Selected || h.Find("side-item-a&b").Text != "<Draft>" || h.Find("trail-gap") == nil {
		t.Fatal("duplicate labels")
	}
}

func TestSidebarSizingAndEmptyState(t *testing.T) {
	nav, err := sidebar.New(nil, "")
	if err != nil {
		t.Fatal(err)
	}
	data := struct{ Area sidebar.View }{nav.View()}
	lib := component.Library{widgets.Sidebar(), widgets.Breadcrumb()}
	const ui = `<div class="flex-row">
	<ui-sidebar id="nav" data=".Area" class="w-44 h-full" collapsed-class="w-16 h-full" active-class="bg-amber-400" empty-label="空" on:select="select" on:toggle="toggle"/>
	<div class="flex-1 h-full"><ui-breadcrumb id="path" data=".Area" empty-label="空" on:select="select"/></div>
	</div>`
	h, err := tn.New("Browse", 360, 740).TemplateCompiler(lib.Compile).Headless(ui, &data, true)
	if err != nil {
		t.Fatal(err)
	}
	if h.Find("nav").W != 176 || h.Find("nav-empty").Text != "空" || h.Find("path-empty").Text != "空" {
		t.Fatal("custom width or empty labels")
	}
	nodes := make([]treeview.Node, 42)
	for i := range nodes {
		nodes[i] = treeview.Node{ID: strconv.Itoa(i), Label: strings.Repeat("栏目", 80)}
		if i > 0 {
			nodes[i].Parent = nodes[i-1].ID
		}
	}
	if err := nav.SetNodes(nodes); err != nil || !nav.Select("41") {
		t.Fatal(err)
	}
	nav.Toggle()
	data.Area = nav.View()
	if err := h.Render(); err != nil {
		t.Fatal(err)
	}
	list := h.Find("nav-list")
	if h.Find("nav").W != 64 || !list.Style.ScrollY || list.H <= 0 || len(list.Children) != 42 || list.Children[41].Y <= list.H {
		t.Fatal("scroll geometry")
	}
	if !h.Find("nav-item-41").Style.Bg.Set || !strings.Contains(h.Find("nav-item-41").Class, "bg-amber-400") || h.Find("nav-item-41").Text != "42" || h.Find("nav-item-41").W <= 0 {
		t.Fatal("deep selected row")
	}
	trail := h.Find("path")
	for _, n := range trail.Children {
		if n.W <= 0 || n.X+n.W > trail.W+0.01 {
			t.Fatalf("breadcrumb overflow %.2f + %.2f in %.2f", n.X, n.W, trail.W)
		}
	}
	if !h.Find("path-current").Style.Truncate || !strings.HasSuffix(h.Find("path-item-40").Text, "…") {
		t.Fatal("unbounded labels")
	}
}
