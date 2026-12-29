# Data tables

Use [`datatable.Table[T]`](../datatable/table.go) to keep typed rows, sort order, selection and keyboard navigation in Go. [`widgets.DataTable()`](../widgets/data.go) renders a `datatable.View` as native controls. The [inventory example](../examples/06-inventory/) pairs the table with a [validated editor](form.md).

## Run a two-column table

Save this as `main.go` in a new directory inside the module and run `go run .`. Click the Stock header to sort numbers, select rows on both pages, and press `j` or `k` to move the active row.

```go
package main

import (
	"cmp"
	"log"
	"strconv"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/datatable"
	"github.com/akapril/tailnative/widgets"
)

type item struct {
	ID, Name string
	Stock    int
}

func main() {
	columns := []datatable.Column[item]{
		{Key: "name", Title: "Item", Text: func(r item) string { return r.Name }},
		{Key: "stock", Title: "Stock", Width: 96,
			Text:    func(r item) string { return strconv.Itoa(r.Stock) },
			Compare: func(a, b item) int { return cmp.Compare(a.Stock, b.Stock) }},
	}
	table, err := datatable.New(columns, func(r item) string { return r.ID }, 2)
	if err != nil {
		log.Fatal(err)
	}
	if err := table.SetRows([]item{{"p1", "Pencil", 12}, {"p2", "Pen", 3}, {"p3", "Pad", 7}}); err != nil {
		log.Fatal(err)
	}

	lib := component.Library{widgets.DataTable()}
	app := tn.New("Supplies", 460, 240).TemplateCompiler(lib.Compile)
	data := struct {
		Table    datatable.View
		Selected int
	}{}
	refresh := func() {
		data.Table = table.View()
		data.Selected = table.SelectedCount()
	}
	refresh()
	app.On("sort", func(e tn.Event) { table.Sort(e.Value); refresh() })
	app.On("toggle", func(e tn.Event) { table.Toggle(e.Value); refresh() })
	app.On("open", func(e tn.Event) { table.Activate(e.Value); refresh() })
	app.On("all", func(tn.Event) { table.TogglePage(); refresh() })
	app.On("prev", func(tn.Event) { table.GoTo(table.Page() - 1); refresh() })
	app.On("next", func(tn.Event) { table.GoTo(table.Page() + 1); refresh() })
	app.OnKey("j", func(tn.Event) { table.Move(1); refresh() })
	app.OnKey("k", func(tn.Event) { table.Move(-1); refresh() })

	const ui = `<div class="p-4 bg-white dark:bg-slate-950">
	  <ui-data-table id="supplies" data=".Table" open-label="Focus"
	        on:sort="sort" on:toggle="toggle" on:open="open"
	        on:all="all" on:prev="prev" on:next="next">
	    <span class="text-sm text-slate-600 dark:text-slate-200">{{.Selected}} selected</span>
	  </ui-data-table>
	</div>`
	if err := app.Run(ui, &data); err != nil {
		log.Fatal(err)
	}
}
```

Give each table a unique `id` and a data path such as `.Table` (the default). Use the default slot for leading actions and the optional `navigation` slot for a page number input, as in [Inventory](../examples/06-inventory/ui.html). Regenerate the view after mutations. Buttons and desktop shortcuts trigger a render after their handlers return. For asynchronous loads, use `app.Dispatch` to update the table and view together on the UI thread.

## Identity, sorting and filtering

- Give each column a unique nonblank `Key` and a `Text` function. A nil `Compare` makes its header a label. `Sort(key)` starts ascending and reverses on a second click. Ties keep input order in both directions. `SortState()` returns the key and a descending flag.
- `SetRows` takes a shallow copy. Provide stable, unique, nonblank IDs and keep nested data immutable. A bad ID returns an error and leaves the old table intact. On success it reapplies the filter and sort, drops selection and active IDs missing from the new data, and clamps the page number.
- `table.Filter(func(r item) bool { return r.Stock < 10 })` shows low stock. `table.Filter(nil)` restores all rows. Filtering and sorting return to page one. `Count()` counts all matches, `Rows()` returns a copy of the current page, and `GoTo` rejects out-of-range pages. An empty result has one empty page.

## Selection and navigation

`Toggle(id)` selects or deselects an existing row. `TogglePage()` selects the whole current page unless it is already fully selected, in which case it clears that page. `AllSelected()` is false for an empty page. Selection survives page, sort and filter changes. `SelectedIDs()` follows input order and **includes hidden selections**. Show `SelectedCount()` before applying a bulk action and use `ClearSelection()` to reset it.

The active row is independent of selection. `Activate(id)` jumps to the row's page if it passes the filter. `Activate("")` clears the active ID. Filtering can hide the active row while preserving its ID. `Move(1)` and `Move(-1)` cross pages and stop at the ends. If the active row is outside the current page, movement starts at the first or last row on that page. This changes the row highlight. The OS keeps control of keyboard focus. Desktop shortcuts are ignored during text editing. Keep the on-screen buttons available for touch.

## Layout and capacity

A positive `Width` reserves logical pixels. Columns with `Width: 0` share remaining space equally. Leave room for selection, row actions and gaps. Long values truncate. An optional `Column.Class` callback can highlight a cell based on its row. Return trusted styles such as `"font-bold text-rose-600 dark:text-rose-300"` and keep dimensions in `Width`.

Choose a page size that fits the available height. The default layout uses a 40-unit header, a 36-unit footer, two 8-unit section gaps, and 44 units per row with 4-unit gaps.

The complete dataset and its indices live in memory. `View()` formats only the current page and the widget mounts those rows. Page size bounds the control count while sorting and filtering still operate on the dataset. For remote data, the application owns fetching, server-side ordering and pagination. Feeding one remote page to `SetRows` makes that page the entire local dataset, so keep cross-request selection in the application when using that approach.
