# TailNative Gallery

Explore all 38 definitions in [widgets.All](../../widgets/widgets.go) in a single native desktop window. The sample data stays in memory. Changing examples or pressing **重置** discards edits. The app only copies text to the desktop clipboard when you choose **复制模板**.

```sh
GOWORK=off CGO_ENABLED=0 go run ./examples/15-gallery
GALLERY_WIDGET=ui-node-editor go run ./examples/15-gallery --dark
```

The window starts at 1140 × 740 logical units. Each example gets a 760 × 440 preview area. Set `GALLERY_WIDGET` to an exact [tag name](../../docs/components.md), including the `ui-` prefix. An unknown name exits with an error.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../../docs/screenshots/gallery-dark.png">
  <img src="../../docs/screenshots/gallery.png" alt="Chart with two ferry terminals, a selected day and the Gallery navigation">
</picture>

## Try a workflow

1. Click a weekday in **Chart**, switch to bars and reset the example.
2. Search for **节点** or **NodeEditor**. Move a card by its handle or select it and click an empty cell. Undo the move.
3. Open **查看模板**. The copy button gives you the embedded component call with bindings intact. Include the corresponding Go model and handlers in your own app. The title area shows the relevant guide.
4. Select **浮层**, open **CommandPalette** and search for **DataTable**. Press Return to navigate directly.
5. Select **数据** and **FormField**, submit an empty form and correct the errors.

| Group | Definitions | Template and behavior |
| --- | --- | --- |
| 图文 | Chart, NodeEditor, Graph, Diagram, Canvas, RichText, Markdown, CodeEditor | [Visuals](visual.html) · [Go](visual.go) |
| 数据 | DataTable, TreeView, Tabs, VirtualList, Pagination, FormField | [Collections](collections.html) · [Go](collections.go) |
| 选择 | DatePicker, ComboBox, AutoComplete, MultiSelect, TreeSelect, Cascader | [Pickers](collections.html) · [Go](collections.go) |
| 布局 | AppShell, Sidebar, Breadcrumb, Toolbar, SplitPane, DragHandle, DropTarget, SortableList | [Layout and drag](shell.html) · [Go](shell.go) |
| 浮层 | Dialog, Toast, Popover, ContextMenu, CommandPalette | [Triggers](basics.html) · [Root overlays](panels.html) · [Go](main.go) |
| 基础 | Badge, Field, Search, Pager, EmptyState | [Basics](basics.html) · [Go](main.go) |

## Development

The [catalog](catalog.go) and [frame](ui.html) share a single app. The embedded templates compile together before startup. A changed preview key remounts the example while leaving the search field intact. Each panel mounts directly under the window root. Keep the opening component tag and its first attribute separated by a space so snippet extraction can locate the call.

```sh
go test -count=1 ./examples/15-gallery
go run ./cmd/tailnative-check examples/15-gallery
```

The tests compare the catalog to the widget registry, compile each copied snippet, verify documentation paths and exercise controls through headless events. See the [platform checks](../../docs/release-check.md) for native coverage. The Gallery window targets desktops. Mobile apps can reuse the individual models within their own layouts.
