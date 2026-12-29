package widgets_test

import (
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/toolbar"
	"github.com/akapril/tailnative/widgets"
)

func shellID(n *tn.ReconciledNode, id string) uint32 {
	if n.Node.ID == id {
		return n.ID
	}
	for _, c := range n.Children {
		if found := shellID(c, id); found != 0 {
			return found
		}
	}
	return 0
}

func TestAppShellSlotsAndContentIdentity(t *testing.T) {
	const tpl = `<ui-app-shell id="work" body-class="gap-4" main-class="p-2">
		<slot name="header">{{if .Header}}<div id="top" class="h-12"/>{{end}}</slot>
		<slot name="sidebar">{{if .Side}}<div id="nav" class="h-full w-44"/>{{end}}</slot>
		<input id="query" value="abc"/>
		<slot name="footer">{{if .Footer}}<span id="bottom" class="h-7">Status</span>{{end}}</slot>
		<slot name="overlays">{{if .Dialog}}<div id="dialog" overlay="dialog" class="w-56 h-28"><button id="ok">OK</button></div>{{end}}</slot>
	</ui-app-shell>`
	s := struct{ Header, Side, Footer, Dialog bool }{true, true, true, false}
	app := tn.New("Shell", 800, 600).TemplateCompiler(component.Library{widgets.AppShell()}.Compile)
	h, err := app.Headless(tpl, &s, false)
	if err != nil {
		t.Fatal(err)
	}
	body, main, nav := h.Find("work-body"), h.Find("work-main"), h.Find("nav")
	if h.Root().ID != "work" || body.Y != 48 || body.H != 524 || nav.H != body.H || main.H != body.H || main.X != 192 || main.W != 608 || h.Find("bottom").Y != 572 || h.Find("query").W != 592 {
		t.Fatalf("shell layout %v, %v, %v", body, main, nav)
	}
	var rec tn.Reconciler
	_, initial := rec.Reconcile(h.Root())
	s.Header, s.Side, s.Footer = false, false, false
	if err := h.Render(); err != nil {
		t.Fatal(err)
	}
	_, next := rec.Reconcile(h.Root())
	if main = h.Find("work-main"); main.W != 800 || main.H != 600 || main.X != 0 || len(h.Root().Children) != 1 || len(h.Find("work-body").Children) != 1 {
		t.Fatal("optional slots consumed space")
	}
	if id := shellID(initial, "query"); id == 0 || id != shellID(next, "query") {
		t.Fatal("removing chrome replaced editor")
	}
	s.Dialog = true
	if err := h.Render(); err != nil {
		t.Fatal(err)
	}
	if h.Find("ok") == nil || h.Find("query") != nil || h.Find("dialog").X != 288 || h.Root().Children[0].H != 600 {
		t.Fatal("dialog did not overlay and block the body")
	}
}

func TestAppShellDefaultsAndToolbarSlots(t *testing.T) {
	const tpl = `<ui-app-shell>
	 <slot name="header">
	  <ui-toolbar id="bar" on:action="tool">
	   <slot name="left"><span id="brand">{{.Title}}</span></slot>
	   <div class="flex-1"/>
	   <slot name="right"><button id="help" key="help" on:click="help">Help</button></slot>
	  </ui-toolbar>
	 </slot>
	 <span id="content">{{.Title}}</span>
	</ui-app-shell>`
	items := []toolbar.Action{{ID: "a", Label: "Save", Disabled: true}, {ID: "b", Label: "A & B <1>", Toggle: true}}
	bar, err := toolbar.New(items)
	if err != nil {
		t.Fatal(err)
	}
	s := struct {
		Title   string
		Toolbar toolbar.View
	}{"Desk", bar.View()}
	app := tn.New("Desk", 640, 440).TemplateCompiler(component.Library{widgets.AppShell(), widgets.Toolbar()}.Compile)
	var called string
	app.On("tool", func(e tn.Event) {
		if bar.Invoke(e.Value) {
			called = e.Value
		}
		s.Toolbar = bar.View()
	})
	app.On("help", func(e tn.Event) { called = e.Name })
	h, err := app.Headless(tpl, &s, false)
	if err != nil {
		t.Fatal(err)
	}
	if h.Find("brand").Text != "Desk" || h.Find("shell-main").W != 640 || h.Find("shell-main").H != 440-h.Find("bar").H || h.Find("bar-action-a") != nil {
		t.Fatal("slots or disabled state")
	}
	b := h.Find("bar-action-b")
	if b.Text != "A & B <1>" || b.X <= h.Find("brand").X || b.X >= h.Find("help").X || b.Value != "b" {
		t.Fatal("label, ID or placement")
	}
	if err := h.Send("bar-action-a", "click", tn.Event{}); err == nil || called != "" {
		t.Fatal("disabled command")
	}
	if err := h.Send("bar-action-b", "click", tn.Event{}); err != nil || called != "b" || !bar.Active("b") || b.Style.Bg == h.Find("bar-action-b").Style.Bg {
		t.Fatal("toggle action", err)
	}
	if err := h.Send("help", "click", tn.Event{}); err != nil || called != "help" {
		t.Fatal("right slot handler", err)
	}
	var rec tn.Reconciler
	_, initial := rec.Reconcile(h.Root())
	if err := bar.SetActions([]toolbar.Action{items[1], items[0]}); err != nil {
		t.Fatal(err)
	}
	bar.SetDisabled("a", false)
	s.Toolbar = bar.View()
	if err := h.Render(); err != nil {
		t.Fatal(err)
	}
	_, next := rec.Reconcile(h.Root())
	for _, id := range []string{"bar-action-a", "bar-action-b", "help", "content"} {
		if old := shellID(initial, id); old == 0 || old != shellID(next, id) {
			t.Fatal("reordering replaced", id)
		}
	}
	if err := h.Send("bar-action-a", "click", tn.Event{}); err != nil || called != "a" {
		t.Fatal("rebound action", err)
	}
}

func TestToolbarCustomDataAndTheme(t *testing.T) {
	s := struct{ Tools toolbar.View }{toolbar.View{Actions: []toolbar.Action{{ID: "edit", Label: "Edit"}}}}
	compile := component.Library{widgets.AppShell(), widgets.Toolbar()}.Compile
	const ui = `<ui-app-shell><ui-toolbar id="tools" data=".Tools" on:action="edit" action-class="w-20 h-9"/></ui-app-shell>`
	var lightRoot, lightItem tn.Color
	for _, dark := range []bool{false, true} {
		h, err := tn.New("Shell", 360, 440).TemplateCompiler(compile).Headless(ui, &s, dark)
		if err != nil {
			t.Fatal(err)
		}
		b := h.Find("tools-action-edit")
		if b == nil || b.W != 80 || b.H != 36 || b.Style.Bg == lightItem || h.Root().Style.Bg == lightRoot {
			t.Fatal("size or dark palette", dark)
		}
		lightRoot, lightItem = h.Root().Style.Bg, b.Style.Bg
	}
}
