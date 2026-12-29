package widgets_test

import (
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/sortablelist"
	"github.com/akapril/tailnative/widgets"
)

func TestSortableListBindings(t *testing.T) {
	l, _ := sortablelist.New([]sortablelist.Item{{ID: "a", Label: "Alpha"}, {ID: "b", Label: "B < C"}, {ID: "c", Label: "Locked", Disabled: true}})
	v := struct{ List sortablelist.View }{l.View()}
	lib := component.Library{widgets.SortableList(), widgets.DropTarget(), widgets.DragHandle()}
	app := tn.New("order", 600, 450).TemplateCompiler(lib.Compile)
	got := ""
	app.On("move", func(e tn.Event) { got = e.Value; l.Drop(e.Value); v.List = l.View() })
	const ui = `<div><ui-sortable-list id="sort" on:select="choose" on:up="up" on:down="down" on:drop="move"><span id="num-{{.ID}}">{{.Number}}</span></ui-sortable-list>
	<ui-drag-handle id="from" value="文档" on:drop="move"/>
	<ui-drop-target id="ok" value="归档" on:drop="move"><span>Archive</span></ui-drop-target>
	<ui-drop-target id="other" value="?" on:drop="different"/>
	<ui-drop-target id="off" value="?" disabled="true" on:drop="move"/>
	</div>`
	for _, dark := range []bool{false, true} {
		h, err := app.Headless(ui, &v, dark)
		if err != nil {
			t.Fatal(err)
		}
		if h.Find("sort-select-b").Text != "B < C" || h.Find("sort-drag-c") != nil || h.Find("sort-down-b") != nil {
			t.Fatal("labels or limits")
		}
		if err = h.Drop("sort-drag-a", "sort-row-b"); err != nil || h.Find("num-a").Text != "2" || got != "a\nb" {
			t.Fatal("move", err, got)
		}
		if h.Drop("sort-drag-a", "sort-row-c") == nil || h.Drop("from", "other") == nil || h.Drop("from", "off") == nil || h.Drop("none", "ok") == nil {
			t.Fatal("invalid target")
		}
		if err = h.Drop("from", "ok"); err != nil || got != "文档\n归档" {
			t.Fatal("generic drop", err, got)
		}
		if err = h.Drop("sort-drag-a", "sort-row-b"); err != nil {
			t.Fatal(err)
		}
	}
}
