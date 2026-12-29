package main

import (
	_ "embed"
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/canvas"
	"github.com/akapril/tailnative/widgets"
)

//go:embed visual.html
var visualTestTemplate string

func TestVisualPages(t *testing.T) {
	for _, dark := range []bool{false, true} {
		page := struct {
			Tag    string
			Visual visual
		}{Tag: "ui-canvas"}
		app := tn.New("visual", 760, 440).TemplateCompiler(widgets.All().Compile)
		v := &page.Visual
		v.bind(app)
		app.TriggerThemeChange(dark)
		v.reset()
		h, err := app.Headless(visualTestTemplate, &page, dark)
		if err != nil {
			t.Fatal(err)
		}
		show := func(tag string) {
			t.Helper()
			page.Tag = tag
			v.reset()
			if err := h.Render(); err != nil {
				t.Fatal(tag, err)
			}
		}
		send := func(id, key, value string) {
			t.Helper()
			if err := h.Send(id, key, tn.Event{Value: value}); err != nil {
				t.Fatal(id, err)
			}
		}
		click := func(id string) { t.Helper(); send(id, "click", "") }
		coast := h.Find("vis-art").Value
		click("vis-sky")
		if _, err := canvas.Decode(v.Canvas); err != nil || v.Canvas == coast {
			t.Fatal("no sunset", err)
		}
		show("ui-rich-text")
		click("vis-rich-link-1")
		if !strings.Contains(v.Note, "北岸") {
			t.Fatal(v.Note)
		}
		click("vis-rich-link-2")
		if !strings.Contains(v.Note, "白色灯塔") {
			t.Fatal(v.Note)
		}
		show("ui-markdown")
		click("vis-mark-link-1")
		if !strings.Contains(v.Note, "北岸") {
			t.Fatal(v.Note)
		}
		send("vis-source", "change", "# 新标题")
		if h.Find("vis-mark-text-1").Text != "新标题" {
			t.Fatal("stale preview")
		}
		send("vis-source", "change", strings.Repeat("x", 65537))
		if !v.Invalid || h.Find("vis-mark-text-1").Text != "新标题" {
			t.Fatal("lost preview")
		}
		send("vis-source", "change", "[链接](other)")
		click("vis-mark-link-1")
		if v.Invalid || !strings.Contains(v.Note, "演示") {
			t.Fatal("link recovery")
		}
		show("ui-code-editor")
		original := v.Editor.Text
		send("vis-code-input", "change", "package test")
		click("vis-code-undo")
		click("vis-code-preview")
		if !v.Editor.Preview || v.Editor.Text != original {
			t.Fatal("editor history")
		}
		click("vis-code-search")
		send("vis-code-query", "change", "total")
		send("vis-code-replacement", "change", "sum")
		click("vis-code-replace-all")
		if v.Editor.Text != strings.ReplaceAll(original, "total", "sum") {
			t.Fatal("replace all")
		}
		send("vis-code-line", "submit", "3")
		if v.Editor.Line != 3 {
			t.Fatal("jump to line")
		}
		show("ui-chart")
		if v.series.Dark != dark {
			t.Fatal("theme lost on reset")
		}
		oldPlot := v.Chart.Plot
		app.TriggerThemeChange(!dark)
		if oldPlot == v.Chart.Plot {
			t.Fatal("theme did not refresh chart")
		}
		app.TriggerThemeChange(dark)
		plot := v.Chart.Plot
		click("vis-kind")
		if v.Chart.Plot == plot {
			t.Fatal("shape")
		}
		click("vis-chart-point-2")
		if v.Chart.Label != "周三" {
			t.Fatal("point")
		}
		show("ui-graph")
		click("vis-graph-node-proof")
		if !strings.Contains(v.Focus, "校对") {
			t.Fatal("graph")
		}
		show("ui-diagram")
		click("vis-diagram-node-proof")
		if !strings.Contains(v.Focus, "校对") {
			t.Fatal("diagram")
		}
		show("ui-node-editor")
		before := v.Board.Scene
		if err := h.Drop("vis-board-drag-copy", "vis-board-cell-5"); err != nil {
			t.Fatal(err)
		}
		if before == v.Board.Scene {
			t.Fatal("no redraw")
		}
		click("vis-undo")
		if v.Board.Scene != before {
			t.Fatal("undo")
		}
		click("vis-redo")
		if v.Board.Scene == before {
			t.Fatal("redo")
		}
		click("vis-board-node-proof")
		click("vis-board-move-3")
		if h.Find("vis-board-move-3") != nil {
			t.Fatal("move")
		}
		show("ui-node-editor")
		if h.Find("vis-board-move-3") == nil || h.Find("vis-undo") != nil {
			t.Fatal("reset")
		}
	}
}
