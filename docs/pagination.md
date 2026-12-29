# Pagination

The optional `pagination.Pager` computes the record range and page numbers for a result set. It needs only the total count and page size. Use `widgets.Pagination()` for numbered buttons, ellipses and an optional jump field. The simpler [Pager component](components.md) still accepts a label and previous and next handlers.

## Working example

Select a page or type `12` into **Go to** and press Enter. The last page has just two items. Changing pages updates the displayed range and keeps the source slice intact.

```go
package main

import (
    "fmt"
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/pagination"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    records := make([]string, 197)
    for i := range records {
        records[i] = fmt.Sprintf("Record %d", i+1)
    }
    p, err := pagination.New(len(records), 5)
    if err != nil { log.Fatal(err) }
    var data struct {
        Pagination pagination.View
        Rows []string
        Summary string
    }
    refresh := func() {
        v := p.View()
        data.Pagination = v
        data.Rows = records[v.Start:v.End]
        data.Summary = fmt.Sprintf("Page %d of %d", v.Page, v.Pages)
    }
    refresh()
    lib := component.Library{widgets.Pagination()}
    app := tn.New("Records", 480, 320).TemplateCompiler(lib.Compile)
    app.On("page", func(e tn.Event) {
        if p.Action(e.Value) {
            refresh()
        } else {
            data.Summary = fmt.Sprintf("Enter a page from 1 to %d", p.Pages())
        }
    })
    const ui = `<div class="p-5 gap-2 bg-white dark:bg-slate-900">
      <span id="summary" class="h-7 font-bold text-indigo-700 dark:text-indigo-100">{{.Summary}}</span>
      <div class="flex-1">
        {{range .Rows}}
          <span class="h-9 text-slate-900 dark:text-slate-100">{{.}}</span>
        {{end}}
      </div>
      <ui-pagination id="pages" on:action="page" jump="true"/>
    </div>`
    if err := app.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

## Page changes

- `New(total, size)` requires a nonnegative count and a positive page size. Use one pager per result set. Serialize changes on the UI goroutine.
- `Page()` and `Pages()` are one-based. `View().Start` is zero-based and `End` is exclusive. Empty results have page 1 of 1 with the range `[0, 0)` and no numbered buttons.
- `Action(value)` accepts `prev`, `next` and decimal page numbers. Numeric text can have outer whitespace and leading zeros. Invalid input leaves the page unchanged and returns false. `GoTo(page)` accepts an integer.
- `SetTotal(n)` clamps the page when records disappear. After a new search, call `GoTo(1)` to restart at the beginning. `SetSize(n)` keeps the previous page's first record visible. Both setters return false for invalid arguments.
- Refresh the snapshot after changes. For a remote data source request offset `Start` and limit `End-Start`. Use `app.Dispatch` to apply results and ignore replies for outdated pages or queries.

## Template and tests

Set `data=".Results"` to bind another view path. The default is `.Pagination`. Bind one `on:action` handler for buttons and submissions. The optional `jump="true"` editor appears when there is more than one page. Override its placeholder with `jump-label`, or set `empty-label` to localize the empty message. Style overrides include `class`, `button-class`, `active-class`, `label-class` and `input-class`.

The model emits at most seven items. A zero `Number` marks a gap. The widget keeps both ends accessible and highlights the active page. Above 99,999 pages, it shows first and last controls with a current page indicator. Allow 320 logical units for up to 999 pages, 420 for five-digit page counts, and 84 extra for the jump editor. Reserve more room if you customize the spacing.

For narrow layouts set `v.Compact = true` after each `v := p.View()`. The short strip fits in 320 units even with the jump editor. Very long page counts truncate inside the available space. Give the component a full row or use `class="flex-1 flex-row h-9 items-center gap-1"` beside another control.

For `id="pages"` target `pages-prev`, `pages-next` and `pages-page-12` with `click` in a [Headless test](../widgets/pagination_test.go). Send `submit` and the page number in `Event.Value` to `pages-jump`.
