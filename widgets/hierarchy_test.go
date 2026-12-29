package widgets_test

import (
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/cascader"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/treeselect"
	"github.com/akapril/tailnative/treeview"
	"github.com/akapril/tailnative/widgets"
)

func TestHierarchyWidgets(t *testing.T) {
	nodes := []treeview.Node{
		{ID: "north", Label: "North & West"},
		{ID: "port", Parent: "north", Label: "Port <A>"},
		{ID: "hall", Parent: "north", Label: "Hall"},
		{ID: "closed", Label: "Closed", Disabled: true},
		{ID: "online", Label: "Online"},
	}
	tree, _ := treeselect.New(nodes, 2)
	cascade, _ := cascader.New(nodes, 2)
	v := struct {
		TreeSelect treeselect.View
		Place      cascader.View
		Blocked    bool
	}{TreeSelect: tree.View(), Place: cascade.View()}
	lib := component.Library{widgets.TreeSelect(), widgets.Cascader()}
	a := tn.New("Choose", 360, 690).TemplateCompiler(lib.Compile)
	sync := func() { v.TreeSelect, v.Place = tree.View(), cascade.View() }
	a.On("tree", func(e tn.Event) { tree.Action(e.Value); sync() })
	a.On("toggle", func(e tn.Event) { tree.Toggle(e.Value); sync() })
	a.On("pick", func(e tn.Event) { tree.Choose(e.Value); sync() })
	a.On("query", func(e tn.Event) { tree.Input(e.Value); sync() })
	a.On("up", func(tn.Event) { tree.Action("up"); sync() })
	a.On("down", func(tn.Event) { tree.Action("down"); sync() })
	a.On("select", func(tn.Event) { tree.Action("submit"); sync() })
	a.On("cancel", func(tn.Event) { tree.Close(); sync() })
	a.On("place", func(e tn.Event) { cascade.Action(e.Value); sync() })
	a.On("drill", func(e tn.Event) { cascade.Choose(e.Value); sync() })
	const ui = `<div><button id="outside"/>
	<div overlay="dialog" class="w-80 h-96 p-3 gap-3">
	 <ui-tree-select id="where" placeholder="选择地点" search-label="查找" clear-label="清空" close-label="完成" empty-label="没有匹配" disabled="{{.Blocked}}"
	 on:action="tree" on:select="pick" on:toggle="toggle" on:query="query" on:up="up" on:down="down" on:submit="select" on:escape="cancel"/>
	 <ui-cascader id="place" data=".Place" root-label="全部" back-label="上一级" disabled="{{.Blocked}}" on:action="place" on:select="drill"/>
	</div></div>`
	h, err := a.Headless(ui, &v, true)
	if err != nil {
		t.Fatal(err)
	}
	send := func(id, key, value string) {
		t.Helper()
		if err := h.Send(id, key, tn.Event{Value: value}); err != nil {
			t.Fatal(id, key, err)
		}
	}
	click := func(id string) { t.Helper(); send(id, "click", "") }
	if !strings.Contains(h.Find("where").Text, "选择地点") || h.Find("outside") != nil {
		t.Fatal("placeholder or modality")
	}
	click("where")
	if h.Find("where-panel") == nil || h.Find("where-opt-closed") != nil || h.Find("where-query").Placeholder != "查找" || h.Find("where-clear").Text != "清空" {
		t.Fatal("open")
	}
	click("where-next")
	click("where-prev")
	click("where-toggle-north")
	click("where-opt-port")
	if tree.Selected() != "port" || h.Find("where-panel") != nil || !strings.Contains(h.Find("where").Text, "North & West / Port <A>") {
		t.Fatal("path or selection")
	}
	click("where")
	send("where-query", "change", "Hall")
	send("where-query", "up", "Hall")
	if h.Find("where-toggle-north") != nil {
		t.Fatal("filter must lock disclosure")
	}
	send("where-query", "down", "Hall")
	send("where-query", "submit", "Hall")
	if tree.Selected() != "hall" {
		t.Fatal("submit")
	}
	click("where")
	send("where-query", "change", "unmatched")
	if h.Find("where-empty").Text != "没有匹配" {
		t.Fatal("empty")
	}
	send("where-query", "escape", "")
	click("where")
	click("where-clear")
	click("place")
	if h.Find("place-opt-closed") != nil || h.Find("place-back") != nil {
		t.Fatal("disabled")
	}
	click("place-next")
	click("place-prev")
	click("place-opt-north")
	if h.Find("place-back").Text != "上一级" || h.Find("place-panel") == nil {
		t.Fatal("drill", cascade.View())
	}
	click("place-back")
	click("place-opt-north")
	click("place-opt-port")
	if cascade.Selected() != "port" || h.Find("place-panel") != nil {
		t.Fatal("commit")
	}
	click("place")
	click("place-close")
	tree.Open()
	cascade.Open()
	v.Blocked = true
	sync()
	if err := h.Render(); err != nil || h.Find("where-panel") != nil || h.Find("place-panel") != nil || h.Find("where") != nil || h.Find("place") != nil {
		t.Fatal("disabled panels", err)
	}
}
