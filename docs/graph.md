# Graph and Diagram

Use [Graph](../graph/layout.go) for directed relationships or [Diagram](../diagram/layout.go) for a dependency flow. Both layouts produce a `graph.View`. A canvas draws the arrows beneath native buttons. Selecting a node highlights its direct neighbors. Teal arrows leave the selection and indigo arrows enter it.

## Run a release flow

Save the program as `main.go` in its own directory inside the module and run `go run .`. Click **Review** in either view to change both selections.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/diagram"
    "github.com/akapril/tailnative/graph"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    n := graph.Network{
        Nodes: []graph.Node{
            {ID: "plan", Label: "Plan"}, {ID: "draft", Label: "Draft"},
            {ID: "review", Label: "Review"}, {ID: "publish", Label: "Publish"},
            {ID: "test", Label: "Test"}, {ID: "build", Label: "Build"},
        },
        Edges: []graph.Edge{
            {From: "plan", To: "draft"}, {From: "plan", To: "build"},
            {From: "draft", To: "review"}, {From: "build", To: "test"},
            {From: "review", To: "publish"}, {From: "test", To: "publish"},
        },
    }
    var data struct{ Graph, Diagram graph.View }
    choose := func(id string) {
        network, err := graph.Layout(n, 660, 290, id)
        if err != nil { log.Fatal(err) }
        flow, err := diagram.Layout(n, 660, 176, id)
        if err != nil { log.Fatal(err) }
        data.Graph, data.Diagram = network, flow
    }
    choose("plan")
    lib := component.Library{widgets.Graph(), widgets.Diagram()}
    app := tn.New("Release", 700, 598).TemplateCompiler(lib.Compile)
    app.On("pick", func(e tn.Event) { choose(e.Value) })
    const ui = `<div class="p-5 gap-3 bg-white dark:bg-slate-950">
      <h2 class="h-6 text-lg font-bold text-slate-900 dark:text-white">Relationships</h2>
      <ui-graph id="map" on:select="pick"/>
      <h2 class="h-6 text-lg font-bold text-slate-900 dark:text-white">Dependencies</h2>
      <ui-diagram id="flow" on:select="pick"/>
    </div>`
    if err := app.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

## Model and layout

- `Network.Validate()` accepts empty networks and up to 24 nodes and 64 directed edges. IDs must be unique, nonempty UTF-8 strings of up to 64 bytes without whitespace or controls. Labels must be nonblank, contain no controls and fit in 128 bytes. Repeated labels are allowed. Edges require existing endpoints. Self edges and duplicate ordered pairs return errors.
- `n.Path(from, to)` returns a shortest directed path including both endpoints. Input edge order breaks ties. An invalid or unreachable pair returns nil. General networks permit opposing edges and cycles.
- `graph.Layout(n, width, height, selected)` uses an ellipse in declaration order and falls back to spaced rows when necessary. `diagram.Layout` assigns each step to a layer after its deepest prerequisite. It tries horizontal and vertical layouts before folding long pipelines into alternating rows. Cycles return `diagram.ErrCycle`. Independent steps preserve declaration order within their layer.
- Pass an empty selection for a neutral view. Each placed node retains the original ID and label plus `In`, `Out`, `Selected`, `Adjacent`, a shortened `Caption` and a rectangle in logical units. Use `graph.Caption(label, width)` when part of a node is reserved for a drag handle. Call the layout again on each selection or resize. The original network and previous views remain unchanged.
- `graph.Draw(n, width, height, rectangles, selected)` accepts manually placed `[]graph.PlacedNode` in network order. Set `X`, `Y`, `W` and `H` per node. Keep 14 units outside and 28 units between rectangles for routing. Dimensions must fit a canvas of at most 8192 × 8192. Invalid, overlapping or unroutable layouts return errors. Preserve the last successful view when editing.
- Orthogonal routes reserve aligned connections first, offset busy endpoints and penalize shared line segments. Selection changes colors and stroke widths while retaining the same paths. Arrows can overlap each other on shared paths and crossings. Dense networks benefit from showing a smaller neighborhood.

## Template and testing

Register either [widget](../widgets/graph.go) independently. The default data paths are `.Graph` and `.Diagram`. Override `data` for another field. Reserve the requested width and height inside the parent. Use `class`, `node-class`, `selected-class` and `adjacent-class` to change colors while keeping the computed geometry.

A click emits the node ID through `on:select`. For the example, send `h.Send("flow-node-review", "click", tn.Event{})` in a [headless test](../widgets/graph_test.go) and inspect the `flow-edges` scene. Use the model's IDs for application data and path queries.
