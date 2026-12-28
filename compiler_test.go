package tailnative

import (
	"testing"

	"github.com/akapril/tailnative/component"
)

var cards = component.Library{{
	Name: "ui-card", Template: `<div id="card"><span>{{@title}}</span>{{@slot}}</div>`,
}}

func TestCompilerRunsAtLoadAndKeepsDynamicData(t *testing.T) {
	count := 0
	a := New("test", 240, 120).TemplateCompiler(func(src string) (string, error) { count++; return cards.Compile(src) })
	data := struct{ Title string }{"first"}
	h, err := a.Headless(`<ui-card title="{{.Title}}"/>`, &data, false)
	if err != nil || h.Find("card") == nil {
		t.Fatalf("missing compiled card: %v", err)
	}
	data.Title = "second"
	if err = h.Render(); err != nil || h.Find("card").Children[0].Text != "second" || count != 1 {
		t.Fatalf("render: err=%v count=%d", err, count)
	}
	if _, err = a.Headless("<ui-card/>", nil, false); err == nil {
		t.Fatal("missing prop accepted")
	}
}

func TestCompilerReloadKeepsLastGoodTemplate(t *testing.T) {
	a := New("test", 240, 120).TemplateCompiler(cards.Compile)
	a.data = "book"
	root, err := a.tryReloadTemplate(`<ui-card title="{{.}}"/>`, true)
	if err != nil || root.ID != "card" || root.Children[0].Text != "book" {
		t.Fatalf("reload: %+v %v", root, err)
	}
	if _, err = a.tryReloadTemplate("<ui-invalid/>", true); err == nil {
		t.Fatal("unknown component replaced template")
	}
	a.data = "index"
	root, err = a.renderTree(false)
	if err != nil || root.ID != "card" || root.Children[0].Text != "index" {
		t.Fatal("lost compiled template")
	}
}

func TestCompilerSecondaryWindow(t *testing.T) {
	a := New("test", 240, 120).TemplateCompiler(cards.Compile)
	if a.OpenWindow("broken", 200, 120, "<ui-card/>", nil) != nil {
		t.Fatal("invalid template opened")
	}
	if a.OpenWindow("ok", 200, 120, `<ui-card title="{{.}}"/>`, "title") == nil {
		t.Fatal("missing window")
	}
	wins := a.takePendingWins()
	if len(wins) != 1 || wins[0].tpl != `<div id="card"><span>{{.}}</span></div>` {
		t.Fatalf("unexpected queue: %v", wins)
	}
}
