# DragDrop and SortableList

Use a [drag handle](../widgets/drag.go) and a drop target to move items within one window. [Queue](../examples/12-queue/) shows a conference schedule with two destinations and an ordered list. A release carries stable application IDs, so a handler can check the current collection before changing anything.

## Reorder a list

Save this program as `main.go` in a directory inside the module. Run `go run .`, drag the two bars on a row onto another row, then use the arrow buttons to move it back.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/sortablelist"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    list, err := sortablelist.New([]sortablelist.Item{
        {ID: "brief", Label: "Briefing"},
        {ID: "tour", Label: "Tour"},
        {ID: "qa", Label: "Questions"},
    })
    if err != nil {
        log.Fatal(err)
    }
    data := struct{ List sortablelist.View }{list.View()}
    lib := component.Library{widgets.SortableList()}
    app := tn.New("Schedule", 520, 260).TemplateCompiler(lib.Compile)
    refresh := func() { data.List = list.View() }
    app.On("select", func(e tn.Event) { list.Select(e.Value); refresh() })
    app.On("up", func(e tn.Event) { list.Step(e.Value, -1); refresh() })
    app.On("down", func(e tn.Event) { list.Step(e.Value, 1); refresh() })
    app.On("hover", func(e tn.Event) { list.Hover(e.Value); refresh() })
    app.On("move", func(e tn.Event) { list.Drop(e.Value); refresh() })
    const ui = `<div class="p-5 bg-slate-100 dark:bg-slate-900">
      <ui-sortable-list id="talks" on:select="select" on:up="up" on:down="down"
        on:dragover="hover" on:drop="move"/>
    </div>`
    if err := app.Run(ui, &data); err != nil {
        log.Fatal(err)
    }
}
```

The widget binds `.List` by default. Use `data` for a different path. An optional slot follows each label and receives a `sortablelist.Row`. Use `.Number` for the one-based position and `.Data` for application metadata. Supply enough height for all rows. The default layout uses 56 logical units per row and 8 between rows.

The [list model](../sortablelist/list.go) is intended for small, fully visible lists. Use one model per list on the UI goroutine.

- `SetItems` rejects duplicate or invalid IDs before changing the collection. It keeps a surviving enabled selection. Otherwise it selects the first enabled item. `Items()` copies the slice. Values referenced by `Data` remain owned by the application.
- `Hover` previews a valid move. `Drop` checks the current order and commits it. `Move("brief", "qa")` places Briefing at the original index of Questions and shifts intervening items. `CanMove` checks this operation without mutating the model. Disabled rows stay fixed and form boundaries.
- `Step(id, -1)` and `Step(id, 1)` move by one row. They can also be bound to [keyboard commands](commands.md). Keep button controls available for users who prefer clicks or taps.

## Connect custom sources and targets

Register `widgets.DragHandle()` and `widgets.DropTarget()` in the same library. Use the same `on:drop` handler name for endpoints that should interact. Assign a separate handler to each independent group. The optional `on:dragover` handler goes on the source.

```html
<div class="p-4 gap-3">
  <ui-drag-handle id="from" value="draft" on:drop="place" on:dragover="feedback"/>
  <ui-drop-target id="to" value="review" class="h-20 p-4 bg-slate-100" on:drop="place">
    <span>Review</span>
  </ui-drop-target>
</div>
```

Endpoint values must be nonempty and contain no carriage returns or line feeds. The wire format in `Event.Value` is the source value, a single LF and the target value. Use [`dragdrop.Decode`](../dragdrop/dragdrop.go) to read the pair. A leave or cancellation can send an empty target to the feedback handler. A valid release can arrive without a preceding hover. Clear highlights on release.

For a group with several destinations, keep a `dragdrop.State`. Supply an optional `Accept func(dragdrop.Pair) bool` that checks the source and destination against current data. Send feedback values to `Hover` and read `Over()` to style the target. Call `Drop` on release and act only on a successful result. Call `Clear` when removing a source or switching screens. Keep the source mounted and its ID, value and handler names stable throughout each gesture.

## Scope and testing

Use visible targets in the main window outside scroll containers. The current implementation supports local movement with a dedicated grip. It has no auto-scroll, cross-window exchange or OS drag payload. Use `App.OnDrop` for files and folders from the system. Mobile layouts should reserve large touch targets and offer a tap alternative.

`Headless.Drop("talks-drag-brief", "talks-row-qa")` dispatches a release using the two template IDs. The endpoints must be enabled, visible, unique and bound to the same handler. [Headless tests](../widgets/drag_test.go) check the resulting order. [Gesture tests](../drop_test.go) cover positioning, cancellation and stale bindings. [Mobile tests](../mobile/dragdrop_test.go) check the serialized controls and row identities.
