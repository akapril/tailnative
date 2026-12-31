# VirtualList

`widgets.VirtualList()` renders a fixed-height list from a Go data source. `virtuallist.New(total, rowHeight, height, overscan, at)` takes sizes in logical units. Overscan is the number of extra rows to keep on **each** side of the viewport. `View()` calls `at` once per returned row, so a large dataset can keep a small rendered tree.

## Working example

Scroll down and click a row. The label displays the selected record even after its button leaves the window.

```go
package main

import (
    "fmt"
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/virtuallist"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    list, err := virtuallist.New(250, 40, 320, 2, func(i int) string {
        return fmt.Sprintf("Issue %04d", i+1)
    })
    if err != nil { log.Fatal(err) }
    data := struct {
        List virtuallist.View[string]
        Selection string
    }{list.View(), "Choose an issue"}
    lib := component.Library{widgets.VirtualList()}
    app := tn.New("Issues", 400, 400).TemplateCompiler(lib.Compile)
    app.On("scroll", func(e tn.Event) {
        if list.Scroll(e.Value) { data.List = list.View() }
    })
    app.On("choose", func(e tn.Event) { data.Selection = e.Value })
    const ui = `<div class="p-4 gap-2 bg-white dark:bg-slate-900">
      <span class="h-8 text-slate-800 dark:text-white">{{.Selection}}</span>
      <ui-virtual-list id="issues" on:scroll="scroll">
        <button id="issue-{{.Index}}" class="h-full" value="{{.Data}}" on:click="choose">{{.Data}}</button>
      </ui-virtual-list>
    </div>`
    if err := app.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

## Window and identity

- Bind the default `.List` or supply a path through `data`. In the row slot, `.Index` is zero-based, `.Height` is the row height and `.Data` is the value from the source. A custom `empty-label` or `empty-class` controls the empty state.
- `View.Start` and `View.End` delimit a half-open interval that includes overscan and partially visible rows. Top and bottom spacers keep the full scroll height. Put gaps and padding **inside** the row. Let the widget own the outer height and spacing.
- Each index has a stable key until `Reset(count)`. Overlapping rows keep their mounted controls. Rows leaving the window are unmounted. Store durable selections and edits in the application model using record IDs.
- After filtering, reordering or changing pages, switch the data source, call `Reset` and refresh the view. Reset changes the container key and returns to the top even when the new count equals the old count. Keep the widget inside a stable root.
- The source runs on the UI thread. Cache expensive reads and deliver background data through `app.Dispatch`. `View` copies data values by assignment.

## Native row recycling

For a main-window list with more than 24 rows, omit `on:scroll` and put a unique, stable record key on each direct child. Keep the list key stable across edits. Use a database ID or similar record identity, since array positions change after an insertion.

```html
<div key="inbox" class="overflow-y-auto h-[320px]">
  {{range .Messages}}
    <button key="{{.ID}}" class="h-10" value="{{.ID}}" on:click="open">{{.Subject}}</button>
  {{end}}
</div>
```

The native viewport includes 160 logical units of overscan on either side. When the user has scrolled, inserting or removing rows above the viewport preserves the screen position of the first surviving visible key, including partial rows. At the top, new records appear immediately. If no visible key survives, the host keeps the previous offset within the new scroll range. Changing the list key resets the viewport.

- AppKit keeps up to 32 detached rows per list. Android keeps up to 32 detached controls per list. Both reuse compatible views and exclude editable controls from cross-record reuse.
- Win32, GTK and UIKit reuse compatible slots from the outgoing window. For this path, all non-hidden rows need distinct keys and positive heights. Use plain containers, labels and buttons with optional click handlers. Lists containing editors, nested scrolling or gesture state keep their ordinary mounting behavior.
- The template still builds and lays out the complete source on data changes. Use `ui-virtual-list` above when the cost of generating rows also needs a bound.

## Native scrolling and limits

A container with `overflow-y-auto` and `on:scroll` sends the vertical offset as a nonnegative integer string in `Event.Value`. Drivers may combine intermediate events. `Scroll` rejects invalid input and clamps the offset to the document. A bound container leaves windowing and scroll changes to the application.

Use a fixed viewport and uniform row heights in the main window. Native coordinate ranges, display scale and toolkit limits still apply. [Folio](../examples/10-folio/) splits 100,000 issues into 400 [pages](pagination.md) with 250 rows of height 48 per page. The scroll document stays at 12,000 logical units and a 384-unit viewport needs at most 13 rows with overscan 2. Filtering still scans the source.

Use `Headless.Send("issues", "scroll", tn.Event{Value: "400"})` to test the binding. [Widget tests](../widgets/virtual_test.go) check retained IDs, end-of-list clicks, reset and empty results. [Mobile tests](../mobile/hierarchy_test.go) inspect the serialized window and its patches.
