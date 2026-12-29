# Flow

Flow is a desktop editor for a small publication workflow. The same document drives four native views. Run from the repository root.

```sh
GOWORK=off CGO_ENABLED=0 go run ./examples/14-flow
```

![Editing a publishing workflow](../../docs/screenshots/flow.png)

## Try one change in all four views

1. In **节点编排**, drag the two-bar handle on **文稿编辑** to an empty cell. Dragging onto another card exchanges their positions. You can also select a node and click **空位** to move it.
2. With **文稿编辑** selected, choose **编辑下游连线** and then **插画绘制**. There are now three downstream nodes. Repeat to remove the connection. A new link back to **选题策划** would create a cycle, so Flow rejects it.
3. Open **关系网络** to inspect nearby steps. Open **流程图** to see the dependency order. Selecting a node in either view updates the inspector. Returning to the editor preserves the manual arrangement.
4. Open **连接统计**. The bars count incoming and outgoing edges for every node. Select a category below the plot or switch to lines. Both representations use node order.
5. Click **新增节点** to create a step. Change its name in the inspector and choose **确定** or press Return. Delete it with **删除节点** and use **撤销** to bring it back with its links.
6. Choose **保存流程** before closing. Reopen the same file to restore the network and its manual positions. Closing discards unsaved changes without a prompt.

[Relationship view](../../docs/screenshots/flow-graph.png) · [Automatic diagram](../../docs/screenshots/flow-diagram.png) · [Connection counts](../../docs/screenshots/flow-chart.png)

## File and limits

The default location is `TailNative/Flow/network.json` under the user configuration directory. Set `FLOW_FILE` to select another path. Missing files start with the sample. The [local writer](../internal/localfile/) checks for external changes before saving and requires hard-link support for first creation. Keep a copy of your edits before reopening a conflicted file.

This example uses a 4 × 3 board, up to 64 directed edges and a 760 × 400 drawing area. It accepts acyclic networks. A dense layout can contain crossing arrows. View mode, selection and the last 32 edits stay in memory. The desktop window requests at least 1152 × 700 logical units.

See [Chart](../../docs/chart.md), [Graph and Diagram](../../docs/graph.md) and [NodeEditor](../../docs/nodeeditor.md) for standalone programs. Run `go test -count=1 ./examples/14-flow` for the [headless workflow](main_test.go).
