# NodeEditor

[NodeEditor](../nodeeditor/editor.go) places draggable native cards over the arrows of a [directed network](graph.md). Move a card to an empty cell or exchange two occupied cells. The host chooses when to connect nodes, rename a card or persist a snapshot. [Flow](../examples/14-flow/) combines those commands with a diagram, a relationship graph and a chart.

## Run a small board

Save the program as `main.go` inside the module. Run `go run .`, drag a handle onto another card and choose **Undo**. Select a card and click an empty cell to move it without dragging. **Connect** toggles an outgoing edge to the next card you select.

```go
package main

import (
    "log"
    "strconv"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/graph"
    "github.com/akapril/tailnative/nodeeditor"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    initial := nodeeditor.Document{Network: graph.Network{
        Nodes: []graph.Node{
            {ID: "edit", Label: "Edit"},
            {ID: "review", Label: "Review"},
            {ID: "ship", Label: "Publish"},
        },
        Edges: []graph.Edge{{From: "edit", To: "review"}},
    }}
    e, err := nodeeditor.New(initial, 3, 2)
    if err != nil { log.Fatal(err) }
    lib := component.Library{widgets.NodeEditor()}
    a := tn.New("Desk", 632, 380).TemplateCompiler(lib.Compile)
    var data struct {
        Editor nodeeditor.View
        Linking bool
    }
    refresh := func() {
        data.Editor, err = e.View(600, 270)
        if err != nil { log.Fatal(err) }
    }
    a.On("select", func(ev tn.Event) {
        if data.Linking {
            if !e.Disconnect(e.Selected(), ev.Value) {
                e.Connect(e.Selected(), ev.Value)
            }
            data.Linking = false
        } else {
            e.Select(ev.Value)
        }
        refresh()
    })
    a.On("link", func(tn.Event) { data.Linking = !data.Linking })
    a.On("move", func(ev tn.Event) {
        if slot, err := strconv.Atoi(ev.Value); err == nil {
            e.Move(e.Selected(), slot)
        }
        refresh()
    })
    a.On("hover", func(ev tn.Event) { if e.Hover(ev.Value) { refresh() } })
    a.On("drop", func(ev tn.Event) { e.Drop(ev.Value); refresh() })
    a.On("undo", func(tn.Event) { e.Undo(); refresh() })
    refresh()
    const ui = `<div class="p-4 gap-3 bg-white dark:bg-slate-800">
        <div class="h-10 flex-row gap-3">
            <button class="w-28" on:click="link">{{if .Linking}}Cancel{{else}}Connect{{end}}</button>
            <button class="w-24" on:click="undo">Undo</button>
        </div>
        <ui-node-editor id="board" on:select="select" on:move="move"
            on:dragover="hover" on:drop="drop" empty-label="Move"/>
    </div>`
    if err := a.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

## State and events

- `New(doc, columns, rows)` accepts a grid of 1 to 24 cells. Each cell needs at least 176 × 88 logical units, including space for wires. Pass the available width and height to `View`. The card itself is 144 × 48. Reserve the resulting dimensions in the parent. The grid has fixed cells and no pan or zoom.
- A nil `Slots` map places nodes in network order. Otherwise supply one unique, zero-based row-major slot per ID. Use `Snapshot()` for a detached document and store your grid dimensions with it. Selection and history stay in memory.
- `Add` fills the first empty cell. `Remove` removes the incident edges in the same undo step. `Move`, `Rename`, `Connect` and `Disconnect` return whether a change was committed. `Undo` and `Redo` restore the selection with the document. The editor retains 32 changes. A new edit discards redo history.
- A network can contain cycles. To enforce a workflow, reject a proposed edge from A to B if A equals B or `doc.Network.Path(B, A)` finds a path. The example above allows cycles. [Flow](../examples/14-flow/main.go) guards against them.
- `on:select` carries a node ID. `on:move` carries the index of a vacant cell. `on:drop` and optional `on:dragover` carry a [local drag pair](dragdrop.md). Use a separate drop handler name per board. Keep the board outside a scrolling viewport.
- The default binding is `.Editor`. For `id="board"`, use `board-node-edit`, `board-drag-edit`, `board-cell-4` and `board-move-4` for selection, the handle, the drop target and the empty-cell button. [Headless tests](../widgets/nodeeditor_test.go) use `h.Drop` with these IDs.

## Native placement

A `div` with `type="stage"` places its immediate children using nonnegative integer `x` and `y` offsets from its top left, up to 8192 logical units. Reserve a fixed size. Each child receives a rectangle limited to the remaining area. Nested layouts work normally. A single optional [canvas](canvas.md) must come first and fills the stage. A changed scene value preserves the native controls. Introducing or replacing the backdrop remounts the stage to keep the drawing below the controls.
