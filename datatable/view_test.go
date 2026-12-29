package datatable_test

import (
	"cmp"
	"fmt"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/datatable"
	"github.com/akapril/tailnative/widgets"
)

func TestTableViewRendersOnlyCurrentPage(t *testing.T) {
	var formatted int
	grid, err := datatable.New([]datatable.Column[int]{
		{Key: "id", Title: "ID", Width: 87, Text: func(i int) string { formatted++; return fmt.Sprint(i) }, Compare: cmp.Compare[int]},
		{Key: "name", Title: "Name", Class: func(i int) string {
			if i == 1 {
				return "font-bold"
			}
			return ""
		}, Text: func(i int) string { return `<&"item">` }},
	}, func(i int) string { return fmt.Sprintf("x&%d", i) }, 2)
	if err != nil {
		t.Fatal(err)
	}
	rows := make([]int, 10000)
	for i := range rows {
		rows[i] = len(rows) - i
	}
	if err := grid.SetRows(rows); err != nil {
		t.Fatal(err)
	}
	a := tn.New("items", 500, 264).TemplateCompiler(widgets.All().Compile)
	data := struct{ Grid datatable.View }{grid.View()}
	if formatted != 2 {
		t.Fatalf("formatted %d rows", formatted)
	}
	a.On("sort", func(e tn.Event) { grid.Sort(e.Value); data.Grid = grid.View() })
	a.On("toggle", func(e tn.Event) { grid.Toggle(e.Value); data.Grid = grid.View() })
	a.On("open", func(e tn.Event) { grid.Activate(e.Value); data.Grid = grid.View() })
	a.On("all", func(e tn.Event) { grid.TogglePage(); data.Grid = grid.View() })
	a.On("next", func(e tn.Event) { grid.GoTo(grid.Page() + 1); data.Grid = grid.View() })
	a.On("prev", func(e tn.Event) { grid.GoTo(grid.Page() - 1); data.Grid = grid.View() })
	h, err := a.Headless(`<ui-data-table id="r" data=".Grid" on:sort="sort" on:toggle="toggle" on:open="open" on:all="all" on:prev="prev" on:next="next"/>`, &data, true)
	if err != nil {
		t.Fatal(err)
	}
	click := func(id string) {
		t.Helper()
		if err := h.Send("r-"+id, "click", tn.Event{}); err != nil {
			t.Fatal(err)
		}
	}
	if h.Find("r-open-x&9998") != nil || h.Find("r-prev") != nil || h.Find("r-sort-name") != nil {
		t.Fatal("off-page row or invalid action")
	}
	click("sort-id")
	header, row := h.Find("r-sort-id"), h.Find("r-row-x&1")
	if header == nil || header.W != 87 || header.Text != "ID ↑" || row == nil || row.Key != "x&1" || len(row.Children) != 4 || row.Children[1].W != header.W || row.Children[2].Text != `<&"item">` || row.Children[2].Style.FontWeight != 700 || row.Children[2].W < 100 {
		t.Fatalf("column width, text escaping, sorting or key lost: header=%+v row=%+v", header, row)
	}
	click("toggle-x&1")
	click("open-x&1")
	if grid.Active() != "x&1" || !grid.Selected("x&1") || h.Find("r-row-x&1").Style.Bg == row.Style.Bg {
		t.Fatal("row events or active style lost")
	}
	click("next")
	click("all")
	click("prev")
	if grid.SelectedCount() != 3 || h.Find("r-toggle-x&1").Text != "✓" || h.Find("r-open-x&3") != nil {
		t.Fatal("selection must survive paging")
	}
	click("sort-id")
	if h.Find("r-sort-id").Text != "ID ↓" || h.Find("r-open-x&10000") == nil {
		t.Fatal("descending view missing")
	}
}
