package commandpalette_test

import (
	"reflect"
	"testing"

	"github.com/akapril/tailnative/commandpalette"
)

type command = commandpalette.Command

func items() []command {
	return []command{
		{ID: "close", Label: "Close", Keywords: "关闭", Disabled: true},
		{ID: "restore", Label: "Restore", Keywords: "reopen"},
		{ID: "new", Label: "新建笔记", Keywords: "new create note", Shortcut: "Ctrl+N"},
		{ID: "export", Label: "导出文件", Keywords: "export pdf"},
		{ID: "copy", Label: "Open copy", Keywords: "打开"},
		{ID: "open", Label: "Open", Shortcut: "Ctrl+O"},
	}
}

func newPalette(t *testing.T) *commandpalette.Palette {
	t.Helper()
	p, err := commandpalette.New(items(), 2)
	if err != nil {
		t.Fatal(err)
	}
	return p
}

func TestPalette(t *testing.T) {
	p := newPalette(t)
	if p.IsOpen() || p.View().Rows != nil || p.Action("down") || p.Choose("new") || p.Action("bad") {
		t.Fatal("closed command")
	}
	p.Open()
	if p.Current() != "restore" || p.Choose("new") || p.Choose("close") || p.Action("up") || p.Action("prev") {
		t.Fatal("disabled or hidden command")
	}
	if !p.Action("down") || p.Current() != "new" || p.View().Page != 2 || p.View().Rows[0].Shortcut != "Ctrl+N" || !p.Action("up") {
		t.Fatal("paging", p.View())
	}
	if !p.Action("next") || !p.Action("next") || p.Action("next") || !p.Action("prev") {
		t.Fatal("page actions")
	}
	if !p.Choose("new") || p.IsOpen() || p.Current() != "" || p.Choose("new") {
		t.Fatal("duplicate dispatch")
	}
	if !p.Action("toggle") || p.Current() != "restore" || p.Action("bogus") || !p.Action("submit") || p.IsOpen() {
		t.Fatal("reopen")
	}
	p.Action("toggle")
	p.Action("toggle")
	if p.IsOpen() || !p.Action("close") {
		t.Fatal("dismiss")
	}
}

func TestSearch(t *testing.T) {
	p := newPalette(t)
	p.Input("  OPen  ")
	p.Open()
	v := p.View()
	if v.Query != "  OPen  " || v.Total != 3 || !v.HasNext || v.HasPrev || v.Rows[0].ID != "open" || !v.Rows[0].Active || v.Rows[1].ID != "copy" {
		t.Fatal("exact and prefix priority", v)
	}
	p.Input("建 CREATE")
	if p.Current() != "new" || p.View().Total != 1 {
		t.Fatal("keyword and Chinese search")
	}
	p.Input("文件 pDf")
	if !p.Choose("export") || p.View().Query != "" {
		t.Fatal("cross-field search")
	}
	p.Input("关闭")
	if p.Current() != "" || p.Action("submit") || !p.IsOpen() {
		t.Fatal("disabled match")
	}
	p.Input("No results")
	if p.View().Total != 0 || p.View().Pages != 1 || p.Action("down") || p.Choose("restore") || !p.Action("clear") || p.View().Total != 6 || !p.IsOpen() {
		t.Fatal("empty search and clear")
	}
	p.Action("close")
	if p.IsOpen() || p.View().Query != "" {
		t.Fatal("close")
	}
}

func TestReplacement(t *testing.T) {
	if _, err := commandpalette.New(nil, 0); err == nil {
		t.Fatal("page size")
	}
	if _, err := commandpalette.New([]command{{ID: "bad", Label: " "}}, 1); err == nil {
		t.Fatal("invalid label")
	}
	p := newPalette(t)
	if p.SetDisabled("unknown", true) || !p.SetDisabled("restore", true) {
		t.Fatal("disabled state")
	}
	p.Open()
	if p.Current() != "new" || p.View().Page != 2 {
		t.Fatal("disabled page")
	}
	p.Input("pen")
	before := p.View()
	for _, bad := range [][]command{{{ID: " ", Label: "A"}}, {{ID: "a", Label: "X"}, {ID: "a", Label: "Y"}}} {
		if p.SetCommands(bad) == nil || !reflect.DeepEqual(p.View(), before) {
			t.Fatal("invalid replacement")
		}
	}
	next := []command{{ID: "a", Label: "Pen"}, {ID: "b", Label: "Pen"}}
	if err := p.SetCommands(next); err != nil {
		t.Fatal(err)
	}
	next[0].Label = "changed"
	v := p.View()
	v.Rows[0].ID = "renamed"
	if p.View().Rows[0].Label != "Pen" || p.Current() != "a" || !p.SetDisabled("a", true) || p.Choose("a") || p.Current() != "b" {
		t.Fatal("stale or disabled command", p.View())
	}
	if !p.SetDisabled("a", false) || p.Current() != "b" {
		t.Fatal("cursor lost")
	}
	if err := p.SetCommands(nil); err != nil || p.Current() != "" || p.View().Query != "pen" {
		t.Fatal("cleared commands")
	}
}
