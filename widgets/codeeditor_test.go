package widgets_test

import (
	"strconv"
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/codeeditor"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/widgets"
)

func TestCodeEditorWorkflow(t *testing.T) {
	for _, dark := range []bool{false, true} {
		const tpl = `<div><ui-code-editor id="code" data=".Doc" on:change="edit" on:action="act" on:query="query" on:replacement="rep" on:line="jump" preview-label="Read"/></div>`
		const start = "\t  package main\nfunc main() { println(\"<br/>& \\\" {{.X}}\") }\n"
		doc := codeeditor.New(start)
		data := struct{ Doc codeeditor.View }{doc.View()}
		app := tn.New("Code", 500, 440).TemplateCompiler(component.Library{widgets.CodeEditor()}.Compile)
		app.On("edit", func(e tn.Event) { doc.Input(e.Value); data.Doc = doc.View() })
		app.On("query", func(e tn.Event) { doc.SetQuery(e.Value); data.Doc = doc.View() })
		app.On("rep", func(e tn.Event) { doc.SetReplacement(e.Value); data.Doc = doc.View() })
		app.On("jump", func(e tn.Event) { i, _ := strconv.Atoi(e.Value); doc.GoTo(i); data.Doc = doc.View() })
		app.On("act", func(e tn.Event) {
			if !doc.Action(e.Value) {
				t.Fatalf("action %q refused", e.Value)
			}
			data.Doc = doc.View()
		})
		h, err := app.Headless(tpl, &data, dark)
		if err != nil {
			t.Fatal(err)
		}
		if n := h.Find("code-input"); n == nil || n.Tag != "textarea" || n.Value != start || !n.Style.Mono || n.H < 320 || h.Find("code-preview").Text != "Read" {
			t.Fatalf("native field %#v", n)
		}
		if h.Find("code-undo") != nil || h.Find("code-redo") != nil || h.Find("code-query") != nil {
			t.Fatal("incorrect initial actions")
		}
		var check func(*tn.Node)
		check = func(n *tn.Node) {
			if n.X < 0 || n.Y < 0 || n.X+n.W > 500 || n.Y+n.H > 440 {
				t.Fatalf("%s %q out of bounds x=%v y=%v w=%v h=%v", n.ID, n.Text, n.X, n.Y, n.W, n.H)
			}
			for _, kid := range n.Children {
				check(kid)
			}
		}
		send := func(id, kind, value string) {
			t.Helper()
			if err := h.Send("code-"+id, kind, tn.Event{Value: value}); err != nil {
				t.Fatal(err)
			}
			check(h.Root())
		}
		click := func(id string) { t.Helper(); send(id, "click", "") }
		key := h.Find("code-input").Key
		long := start + strings.Repeat(strings.Repeat("中", 90)+"\n", 10)
		send("input", "change", long)
		if h.Find("code-input").Key != key || doc.Text() != long {
			t.Fatal("typing reset the field")
		}
		click("undo")
		if h.Find("code-input").Key == key || doc.Text() != start {
			t.Fatal("programmatic edit left stale editor")
		}
		click("redo")
		click("search")
		send("query", "change", "main")
		send("replacement", "change", "test")
		click("next")
		if h.Find("code-input") != nil || h.Find("code-row-2") == nil || data.Doc.Match != 2 {
			t.Fatal("missing hit")
		}
		line := h.Find("code-line-2")
		if len(line.Children) < 4 || line.Children[1].Style.TextColor == line.Children[2].Style.TextColor || !line.Children[3].Style.Bg.Set {
			t.Fatal("missing token colors")
		}
		click("replace")
		if !strings.Contains(doc.Text(), "func test") {
			t.Fatal("single replace", doc.Text())
		}
		click("replace-all")
		if strings.Contains(doc.Text(), "main") || h.Find("code-replace-all") != nil {
			t.Fatal("stale search state")
		}
		send("line", "submit", "13")
		if h.Find("code-row-13") == nil || h.Find("code-row-2") != nil {
			t.Fatal("wrong preview page")
		}
		click("page-prev")
		click("row-3")
		click("indent")
		if data.Doc.Line != 3 || data.Doc.Column != 2 {
			t.Fatal("line edit position", data.Doc.Line, data.Doc.Column)
		}
		click("outdent")
		click("preview")
		if h.Find("code-input").Value != doc.Text() {
			t.Fatal("field lost changes")
		}
	}
}
