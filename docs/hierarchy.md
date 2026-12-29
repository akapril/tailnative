# TreeSelect and Cascader

Both fields take a flat slice of [`treeview.Node`](navigation.md) values. Store the selected ID and display the path from `View().Label`. Labels can repeat. [Folio](../examples/10-folio/) combines the two fields with a virtual list and pagination.

| Widget | Default view | User interaction |
| --- | --- | --- |
| `widgets.TreeSelect()` · `ui-tree-select` | `.TreeSelect` | Search or expand a tree. Clicking an enabled branch or leaf commits its ID. A disabled branch can still be expanded to choose its children. |
| `widgets.Cascader()` · `ui-cascader` | `.Cascader` | Browse one level at a time. Enter a branch or go back without changing the committed ID. Choosing a leaf commits the path. Disabling a branch blocks its entire subtree. |

## Working example

Search for `port` in the first field and press Enter. In the second field choose **North** and then **Hall**. Open the field again, go back and dismiss it. The previous choice stays selected.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/cascader"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/treeselect"
    "github.com/akapril/tailnative/treeview"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    nodes := []treeview.Node{
        {ID: "north", Label: "North"},
        {ID: "port", Parent: "north", Label: "Port"},
        {ID: "hall", Parent: "north", Label: "Hall"},
        {ID: "south", Label: "South"},
        {ID: "gate", Parent: "south", Label: "Gate", Disabled: true},
        {ID: "other", Parent: "south", Label: "Hall"},
    }
    area, err := treeselect.New(nodes, 4)
    if err != nil { log.Fatal(err) }
    venue, err := cascader.New(nodes, 4)
    if err != nil { log.Fatal(err) }

    lib := component.Library{widgets.TreeSelect(), widgets.Cascader()}
    app := tn.New("Places", 420, 540).TemplateCompiler(lib.Compile)
    var data struct {
        TreeSelect treeselect.View
        Cascader cascader.View
    }
    refresh := func() {
        data.TreeSelect, data.Cascader = area.View(), venue.View()
    }
    refresh()
    app.On("area", func(e tn.Event) {
        venue.Close()
        area.Action(e.Value)
        refresh()
    })
    app.On("search", func(e tn.Event) {
        area.Input(e.Value)
        refresh()
        app.Update()
    })
    app.On("expand", func(e tn.Event) { area.Toggle(e.Value); refresh() })
    app.On("selectArea", func(e tn.Event) { area.Choose(e.Value); refresh() })
    key := func(cmd string) tn.Handler {
        return func(tn.Event) { area.Action(cmd); refresh() }
    }
    app.On("up", key("up"))
    app.On("down", key("down"))
    app.On("enter", key("submit"))
    app.On("cancel", key("close"))
    app.On("venue", func(e tn.Event) {
        area.Close()
        venue.Action(e.Value)
        refresh()
    })
    app.On("selectVenue", func(e tn.Event) { venue.Choose(e.Value); refresh() })
    app.OnKeyWhen("escape", venue.IsOpen, func(tn.Event) { venue.Close(); refresh() })
    const ui = `<div class="p-5 gap-4 bg-slate-100 dark:bg-slate-900">
      <ui-tree-select id="area" placeholder="Area or venue"
        on:action="area" on:toggle="expand" on:query="search" on:select="selectArea"
        on:up="up" on:down="down" on:submit="enter" on:escape="cancel"/>
      <ui-cascader id="venue" placeholder="Venue"
        on:action="venue" on:select="selectVenue"/>
    </div>`
    if err := app.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

## Selection and navigation

- Use a positive page size and nonblank, unique IDs. A blank parent string denotes a root. Children may precede their parents. Both constructors reject blank labels, missing parents and cycles. Sibling order follows the input.
- Each picker belongs to one UI goroutine. `View()` returns an independent snapshot. Use `Selected()` for the committed ID and `Current()` for the highlighted ID. A blank ID means no selection or highlight. Closing discards the provisional cursor. Reopening reveals the saved choice.
- `SetSelected(id)` accepts a valid choice even outside the current page, then closes the panel. `SetSelected("")` clears the field. `Choose(id)` accepts only an enabled row on the open page. For Cascader, a successful branch choice enters the next level. Check `IsOpen()` to distinguish browsing from committing.
- `SetNodes(nodes)` validates a replacement before applying it. The same ID follows renamed or moved nodes. A removed or newly unavailable choice clears. TreeSelect retains manual expansion and reapplies its query. Cascader resets browsing to the saved leaf's level or the roots. Invalid replacements preserve the existing state.
- Each picker draws one result page. Keep the page size small enough for the target window. Both use [anchored popovers](overlays.md#panel-placement) and can appear inside a form or dialog. Use a separate `id` per field. Set `data` to a custom view path such as `.Area`. Close the model when disabling its field or opening a different panel.

## Bindings

| Binding | Handler |
| --- | --- |
| `on:action` | Pass `e.Value` to `Action`. Commands are `toggle`, `close`, `clear`, `prev` and `next`. Cascader also sends `back`, which restores the previous branch and its page. |
| `on:select` | Pass the stable node ID to `Choose`. Commands and IDs have separate bindings. |
| TreeSelect `on:toggle` | Call `Toggle(e.Value)` for the branch's disclosure button. Filtering takes over expansion until the query clears. |
| TreeSelect `on:query` | Call `Input(e.Value)`. Matching uses case-insensitive label substrings and includes ancestors as context. The first enabled direct match gets initial focus. |
| TreeSelect input keys | Route `on:up`, `on:down`, `on:submit` and `on:escape` to `Action("up")`, `Action("down")`, `Action("submit")` and `Action("close")`. Use these commands with `OnKeyWhen` for navigation outside editors. |

For a field named `area`, tests can target `area`, `area-panel`, `area-opt-port`, `area-clear`, `area-close`, `area-prev` and `area-next`. TreeSelect adds `area-query` and branch controls such as `area-toggle-north`. Cascader adds `area-trail` and a nested `area-back` button. See the [Headless tests](../widgets/hierarchy_test.go) for an example inside a dialog.
