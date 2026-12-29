package widgets_test

import (
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/commandpalette"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/widgets"
)

func TestCommandPalette(t *testing.T) {
	const tpl = `<div>
	<button id="open" on:click="open">Commands</button>
	<ui-command-palette id="cmd" title="命令" placeholder="搜索命令" empty-label="无结果" close-label="关闭"
	   on:query="query" on:select="select" on:action="action"
	   on:up="up" on:down="down" on:submit="submit" on:escape="escape"/>
	</div>`
	p, err := commandpalette.New([]commandpalette.Command{
		{ID: "draft", Label: "Draft <A> & B", Keywords: "草稿", Shortcut: "Ctrl+D"},
		{ID: "erase", Label: "Erase draft", Disabled: true},
		{ID: "next", Label: "Next draft"},
	}, 2)
	if err != nil {
		t.Fatal(err)
	}
	v := struct{ Palette commandpalette.View }{p.View()}
	app := tn.New("Palette", 360, 740).TemplateCompiler(component.Library{widgets.CommandPalette()}.Compile)
	var ran []string
	refresh := func() { v.Palette = p.View() }
	choose := func(id string) {
		if p.Choose(id) {
			ran = append(ran, id)
		}
		refresh()
	}
	app.On("open", func(tn.Event) { p.Open(); refresh() })
	app.On("select", func(e tn.Event) { choose(e.Value) })
	app.On("query", func(e tn.Event) { p.Input(e.Value); refresh() })
	app.On("action", func(e tn.Event) { p.Action(e.Value); refresh() })
	app.On("up", func(tn.Event) { p.Action("up"); refresh() })
	app.On("down", func(tn.Event) { p.Action("down"); refresh() })
	app.On("submit", func(tn.Event) { choose(p.Current()) })
	app.On("escape", func(tn.Event) { p.Close(); refresh() })
	h, err := app.Headless(tpl, &v, true)
	if err != nil {
		t.Fatal(err)
	}
	send := func(id, event, value string) {
		t.Helper()
		if err := h.Send(id, event, tn.Event{Value: value}); err != nil {
			t.Fatal(id, event, err)
		}
	}
	click := func(id string) { t.Helper(); send(id, "click", "") }
	click("open")
	panel, q := h.Find("cmd"), h.Find("cmd-query")
	if panel == nil || panel.W != 344 || panel.X != 8 || h.Find("open") != nil || q.Type != "search-command" || q.Placeholder != "搜索命令" {
		t.Fatalf("size or modality: %+v, %+v", panel, q)
	}
	if h.Find("cmd-opt-erase") != nil || h.Find("cmd-prev") != nil || h.Find("cmd-opt-draft").Text != "Draft <A> & B" || h.Find("cmd-close").Text != "关闭" {
		t.Fatal("disabled entry, localization or escaping")
	}
	var r tn.Reconciler
	_, first := r.Reconcile(h.Root())
	queryID := shellID(first, "cmd-query")
	click("cmd-next")
	if h.Find("cmd-next") != nil || h.Find("cmd-opt-next") == nil {
		t.Fatal("last page")
	}
	click("cmd-prev")
	send("cmd-query", "change", "draft")
	send("cmd-query", "down", "draft")
	if p.Current() != "next" {
		t.Fatal("disabled item must be skipped")
	}
	send("cmd-query", "up", "draft")
	send("cmd-query", "change", "none")
	send("cmd-query", "submit", "none")
	if h.Find("cmd-empty").Text != "无结果" || h.Find("cmd").Y != panel.Y || len(ran) != 0 {
		t.Fatal("empty submission or panel movement")
	}
	send("cmd-query", "change", "草稿")
	_, last := r.Reconcile(h.Root())
	if queryID == 0 || shellID(last, "cmd-query") != queryID {
		t.Fatal("editor replaced")
	}
	send("cmd-query", "submit", "草稿")
	click("open")
	click("cmd-next")
	click("cmd-opt-next")
	click("open")
	click("cmd-close")
	click("open")
	send("cmd-query", "escape", "")
	if len(ran) != 2 || ran[0] != "draft" || ran[1] != "next" || p.IsOpen() || h.Find("cmd") != nil || h.Find("open") == nil {
		t.Fatal("dispatch or dismissal", ran)
	}
}

func TestPaletteDesktopSize(t *testing.T) {
	cmds := make([]commandpalette.Command, 5)
	for i, id := range []string{"a", "b", "c", "d", "e"} {
		cmds[i] = commandpalette.Command{ID: id, Label: id, Shortcut: "Cmd+Shift+K"}
	}
	p, err := commandpalette.New(cmds, 5)
	if err != nil {
		t.Fatal(err)
	}
	p.Open()
	const tpl = `<div><ui-command-palette id="search" data=".Commands" on:query="query" on:select="select" on:action="action" on:up="up" on:down="down" on:submit="submit" on:escape="escape"/></div>`
	app := tn.New("Desktop", 1024, 768).TemplateCompiler(component.Library{widgets.CommandPalette()}.Compile)
	h, err := app.Headless(tpl, struct{ Commands commandpalette.View }{p.View()}, false)
	if err != nil {
		t.Fatal(err)
	}
	panel := h.Find("search")
	if panel.W != 480 || panel.H != 388 || h.Find("search-opt-e").W < 260 || h.Find("search-next") != nil {
		t.Fatalf("desktop dimensions: %v", panel)
	}
}
