package mobile_test

import (
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/codeeditor"
	"github.com/akapril/tailnative/markdown"
	"github.com/akapril/tailnative/richtext"
	"github.com/akapril/tailnative/widgets"
)

func TestDocumentEditorProtocol(t *testing.T) {
	const ui = `<div><ui-rich-text id="caption" on:link="open"/><ui-markdown id="post" on:link="open"/><ui-code-editor id="src" on:change="edit" on:action="tools" on:query="query" on:replacement="replace" on:line="line"/></div>`
	for _, dark := range []bool{false, true} {
		article, err := markdown.Layout("# 标题\n\n[资料](ink:data) and **bold**", 500)
		if err != nil {
			t.Fatal(err)
		}
		caption, err := richtext.Layout([]richtext.Block{{Runs: []richtext.Run{{Text: "Summary", Bold: true}}}}, 500)
		if err != nil {
			t.Fatal(err)
		}
		e := codeeditor.New("package main")
		v := struct {
			Rich, Markdown richtext.View
			Editor         codeeditor.View
		}{caption, article, e.View()}
		app := tn.New("mobile", 560, 820).TemplateCompiler(widgets.All().Compile)
		h, err := app.Headless(ui, &v, dark)
		if err != nil {
			t.Fatal(err)
		}
		frame := mobileFrames(t, h)
		nodes := frame()
		old := nodes["src-input"]
		if !old.Mono || old.Tag != "textarea" || old.Value != "package main" || nodes["caption-text-1"].FontWeight < 600 || nodes["post-link-1"].Events["click"] != "open" || nodes["post-link-1"].Value != "ink:data" {
			t.Fatal("protocol", old)
		}
		e.Input("package main\n// 文稿 <b> &")
		v.Editor = e.View()
		if n := frame()["src-input"]; n.Value != e.Text() || n.ID != old.ID {
			t.Fatal("ordinary edit replaced control")
		}
		e.Action("undo")
		v.Editor = e.View()
		if n := frame()["src-input"]; n.ID == old.ID || n.Value != old.Value {
			t.Fatal("undo kept stale text")
		}
		e.Action("preview")
		v.Editor = e.View()
		if n := frame(); n["src-input"].ID != 0 || n["src-rows"].ID == 0 {
			t.Fatal("preview")
		}
	}
}
