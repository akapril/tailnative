package mobile_test

import (
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/sidebar"
	"github.com/akapril/tailnative/splitpane"
	"github.com/akapril/tailnative/toolbar"
	"github.com/akapril/tailnative/treeview"
	"github.com/akapril/tailnative/widgets"
)

// Exercise the compact shell on a portrait viewport. Both sidebar widths
// must preserve editor identities while the divider adapts to the free space.
func TestMobileShellBindings(t *testing.T) {
	const ui = `<ui-app-shell id="desk">
	  <slot name="header">
	    <ui-toolbar id="tools" on:action="invoke"/>
	  </slot>
	  <slot name="sidebar">
	    <ui-sidebar id="side" title="目录" class="w-32 h-full" collapsed-class="w-16 h-full"
	      on:select="select" on:toggle="collapse"/>
	  </slot>
	  <ui-split-pane id="pane" on:drag="resize">
	    <slot name="first"><input id="draft" value="A &amp; B" on:change="edit"/></slot>
	    <slot name="second"><span id="content" class="truncate">{{.Nav.Label}}</span></slot>
	  </ui-split-pane>
	  <slot name="footer"><ui-breadcrumb id="trail" on:select="select"/></slot>
	</ui-app-shell>`
	nav, err := sidebar.New([]treeview.Node{
		{ID: "all", Label: "全部"},
		{ID: "books", Label: "书籍", Parent: "all"},
		{ID: "lock", Label: "锁定", Parent: "books", Disabled: true},
		{ID: "a&b", Label: "甲 <乙>", Parent: "lock"},
	}, "a&b")
	if err != nil {
		t.Fatal(err)
	}
	pane, err := splitpane.New(splitpane.Config{Initial: 140, Min: 80, MinSecond: 140})
	if err != nil {
		t.Fatal(err)
	}
	bar, err := toolbar.New([]toolbar.Action{
		{ID: "toggle-second", Label: "预览", Toggle: true},
		{ID: "remove", Label: "删除", Disabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	data := struct {
		Nav     sidebar.View
		Split   splitpane.View
		Toolbar toolbar.View
	}{nav.View(), pane.View(), bar.View()}
	a := tn.New("Library", 360, 740).TemplateCompiler(widgets.All().Compile)
	a.On("select", func(e tn.Event) {
		if !nav.Select(e.Value) {
			t.Fatal("invalid destination", e.Value)
		}
		data.Nav = nav.View()
	})
	a.On("collapse", func(tn.Event) { nav.Toggle(); data.Nav = nav.View() })
	a.On("resize", func(e tn.Event) { pane.Action(e.Value); data.Split = pane.View() })
	a.On("invoke", func(e tn.Event) {
		if !bar.Invoke(e.Value) {
			t.Fatal("disabled command", e.Value)
		}
		pane.Action(e.Value)
		data.Toolbar, data.Split = bar.View(), pane.View()
	})
	h, err := a.Headless(ui, &data, true)
	if err != nil {
		t.Fatal(err)
	}
	render := mobileFrames(t, h)
	click := func(id string) {
		t.Helper()
		if err := h.Send(id, "click", tn.Event{}); err != nil {
			t.Fatal(id, err)
		}
	}
	first := render()
	if first["tools"].H != 56 || first["desk-body"].Y != 56 || first["desk-body"].H != 648 || first["trail"].Y != 704 || first["desk-main"].W != 232 {
		t.Fatal("shell slots overlap or leave the viewport")
	}
	if !first["side-list"].ScrollY || !first["side-item-lock"].Disabled || first["side-item-a&b"].Value != "a&b" || first["side-item-a&b"].Events["click"] != "select" || first["side-toggle"].Events["click"] != "collapse" {
		t.Fatal("missing sidebar bindings")
	}
	if first["trail-current"].Text != "甲 <乙>" || first["trail-gap"].ID == 0 || first["trail-item-all"].Value != "all" || first["trail-item-all"].Events["click"] != "select" || !first["trail-item-lock"].Disabled {
		t.Fatal("breadcrumb state")
	}
	g := first["pane-divider"]
	if g.Type != "split-x" || g.Value != "140" || g.Events["drag"] != "resize" || g.X != 80 || g.W != 12 || first["pane-second"].W != 140 {
		t.Fatal("divider lost its preferred size or drag binding", g)
	}
	tool := first["tools-action-toggle-second"]
	if tool.Value != "toggle-second" || tool.Events["click"] != "invoke" || !first["tools-action-remove"].Disabled {
		t.Fatal("toolbar actions")
	}
	click("side-toggle")
	compact := render()
	if compact["desk-main"].W != 296 || compact["side-item-a&b"].Text != "4" || compact["pane-divider"].X != 140 || compact["pane-divider"].ID != g.ID {
		t.Fatal("preferred size was lost after collapsing the sidebar")
	}
	if err := h.Send("pane-divider", "drag", tn.Event{Value: "96"}); err != nil {
		t.Fatal(err)
	}
	moved := render()
	if moved["pane-divider"].X != 96 || moved["pane-second"].W != 188 || moved["pane-divider"].ID != g.ID {
		t.Fatal("drag did not update the mobile frame")
	}
	click("trail-item-all")
	home := render()
	if home["trail-current"].Text != "全部" || home["content"].Text != "全部" || home["trail-gap"].ID != 0 {
		t.Fatal("breadcrumb action lost navigation state")
	}
	click("side-item-a&b")
	click("tools-action-toggle-second")
	hidden := render()
	if hidden["pane-divider"].ID != 0 || hidden["content"].ID != 0 || hidden["pane-first"].W != 296 || hidden["tools-action-toggle-second"].Bg == tool.Bg {
		t.Fatal("toolbar toggle failed to collapse second pane")
	}
	click("tools-action-toggle-second")
	last := render()
	if last["content"].Text != "甲 <乙>" || last["pane-divider"].X != 96 || last["draft"].Value != "A & B" || last["draft"].Events["change"] != "edit" {
		t.Fatal("restore lost size, content or editor binding")
	}
	for _, id := range []string{"desk-main", "side-list", "side-toggle", "side-item-a&b", "trail-current", "tools-action-toggle-second", "pane-first", "draft"} {
		if first[id].ID == 0 || first[id].ID != last[id].ID {
			t.Fatalf("mobile patch remounted %q", id)
		}
	}
}
