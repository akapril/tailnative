# Building and sharing components

A component is a Go value containing an HTML fragment and optional default attributes. Publish definitions in a normal Go module. The consuming app selects definitions at build time and expands them when loading a template. TailNative then evaluates the usual data bindings and renders native controls. The compiler runs again on a template reload. It stays out of ordinary state updates.

Try the [runnable ticket example](../component/example_test.go) from the repository root. It combines a custom ticket, a built-in badge and a button supplied by the caller.

```sh
GOWORK=off CGO_ENABLED=0 go test -count=1 -v ./component -run '^ExampleLibrary$'
```

Browse all 38 built-in tags with `go run ./examples/15-gallery`. [Gallery](../examples/15-gallery/) links each working example to its guide and exposes the template call for copying. The corresponding Go model and event handlers live in the example package.

## Use a library

Save this program in a new directory inside the module. Run `go run .` from that directory. Type in the field to update the badge.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    lib := component.Library{widgets.Field, widgets.Badge}
    app := tn.New("Tags", 360, 180).TemplateCompiler(lib.Compile)
    data := struct{ Tag string }{"Inbox"}
    app.On("edit", func(e tn.Event) {
        data.Tag = e.Value
        app.Update()
    })
    const ui = `<div class="p-5 gap-3">
        <ui-field label="Tag">
            <input id="edit" value="{{.Tag}}" on:change="edit"/>
        </ui-field>
        <ui-badge class="w-48 h-7 rounded-full">{{.Tag}}</ui-badge>
    </div>`
    if err := app.Run(ui, &data); err != nil {
        log.Fatal(err)
    }
}
```

Use `widgets.All().Compile` for the full set. For smaller builds, register just the definitions you need in a `component.Library`. The table, form, tree, tab, overlay and picker constructors each return a new definition with independent defaults. Treat the exported definitions as read-only. `widgets.All()` returns a fresh copy including the defaults maps. Register the compiler before opening any windows.

| Component | Required attributes | Children and behavior |
| --- | --- | --- |
| `widgets.Badge` · `ui-badge` | None | Plain text content. Set `tone` for colors or `class` for dimensions and typography. |
| `widgets.Field` · `ui-field` | `label` | Place an input, select or other control in the default slot. The caller owns its ID and events. |
| `widgets.Search` · `ui-search` | `on:change`, `on:submit`, `on:clear` | Bind `value` to the query. Return and the search button use the same submit handler. Read the current query from the model. |
| `widgets.Pager` · `ui-pager` | `label`, `on:prev`, `on:next` | Set `prev-disabled` and `next-disabled` at page boundaries. The default slot precedes the page label. |
| [`widgets.Chart()`](chart.md) · `ui-chart` | `id`, `on:select` | Bind `.Chart` to a chart view. The category buttons send a zero-based index. |
| [`widgets.Graph()`](graph.md) · `ui-graph` | `id`, `on:select` | Bind `.Graph` to a graph view. Native buttons send stable node IDs. |
| [`widgets.Diagram()`](graph.md) · `ui-diagram` | `id`, `on:select` | Bind `.Diagram` to a dependency layout. Selection highlights incoming and outgoing arrows. |
| [`widgets.NodeEditor()`](nodeeditor.md) · `ui-node-editor` | `id`, `on:select`, `on:move`, `on:drop` | Bind `.Editor` to an editor view. Optional `on:dragover` previews a move. Use a distinct drop handler per board. |
| [`widgets.RichText()`](richtext.md) · `ui-rich-text` | `id` | Bind `.Rich` to a measured view of styled runs. Optional `on:link` receives the target. |
| [`widgets.Markdown()`](richtext.md) · `ui-markdown` | `id` | Bind `.Markdown` to the view from `markdown.Layout`. Omit `on:link` to disable links. |
| [`widgets.CodeEditor()`](codeeditor.md) · `ui-code-editor` | `id`, `on:change`, `on:action`, `on:query`, `on:replacement`, `on:line` | Bind `.Editor` to `doc.View()` and refresh after edits. Allow 500 × 440 logical units. |
| [`widgets.Canvas()`](canvas.md) · `ui-canvas` | `id` | Bind `.Canvas` to an encoded scene. Default size is `h-36 w-full`. |
| [`widgets.CommandPalette()`](commands.md) · `ui-command-palette` | `id`, `on:query`, `on:select`, `on:action`, `on:up`, `on:down`, `on:submit`, `on:escape` | Bind `.Palette`. Search and choose commands in a modal panel. |
| [`widgets.DragHandle()`](dragdrop.md) · `ui-drag-handle` | `id`, `value`, `on:drop` | Dedicated grip with optional `on:dragover` feedback. |
| [`widgets.DropTarget()`](dragdrop.md) · `ui-drop-target` | `id`, `value`, `on:drop` | Wrap target content. Use the same drop handler as the source. |
| [`widgets.SortableList()`](dragdrop.md) · `ui-sortable-list` | `id`, `on:select`, `on:up`, `on:down`, `on:drop` | Bind `.List`. Add metadata in the row slot and optional `on:dragover` highlighting. |
| [`widgets.AppShell()`](shell.md) · `ui-app-shell` | None | The default slot fills the main area. Add `header`, `sidebar`, `footer` and `overlays` slots as needed. |
| [`widgets.Sidebar()`](sidebar.md) · `ui-sidebar` | `id`, `on:select`, `on:toggle` | Bind `.Nav`. Collapse the hierarchy to a compact list of shortcuts. |
| [`widgets.Breadcrumb()`](sidebar.md) · `ui-breadcrumb` | `id`, `on:select` | Share `.Nav` with Sidebar. Select an ancestor by ID. |
| [`widgets.Toolbar()`](shell.md) · `ui-toolbar` | `id`, `on:action` | Bind `.Toolbar`. Add controls around grouped buttons with the `left` and `right` slots. |
| [`widgets.SplitPane()`](splitpane.md) · `ui-split-pane` | `id`, `on:drag` | Bind `.Split`. Supply `first` and `second` slots. The divider sends the preferred size in logical units. |
| [`widgets.VirtualList()`](virtuallist.md) · `ui-virtual-list` | `id`, `on:scroll` | Bind `.List`. The row slot receives `.Index`, `.Height` and `.Data`. Reset on a change of data source or order. |
| [`widgets.TreeSelect()`](hierarchy.md) · `ui-tree-select` | `id`, `on:action`, `on:select`, `on:toggle`, `on:query`, input keys | Bind `.TreeSelect`. Search and expand the tree independently from committing a node ID. |
| [`widgets.Cascader()`](hierarchy.md) · `ui-cascader` | `id`, `on:action`, `on:select` | Bind `.Cascader`. Navigate groups and commit a leaf with its path. |
| [`widgets.Pagination()`](pagination.md) · `ui-pagination` | `id`, `on:action` | Bind `.Pagination`. Add `jump="true"` for a page number editor. |
| [`widgets.DatePicker()`](datepicker.md) · `ui-date-picker` | `id`, `on:toggle`, `on:prev`, `on:next`, `on:select`, `on:today`, `on:clear` | Bind a `datepicker.View` at `.Date`. Selections carry an ISO date such as `2028-02-29`. |
| [`widgets.ComboBox()`](choice.md) · `ui-combo-box` | `id`, `on:query`, `on:action`, `on:select` | Bind `.Combo` to a `choice.View`. Search text leaves the committed option intact. |
| [`widgets.AutoComplete()`](choice.md) · `ui-auto-complete` | `id`, `on:query`, `on:action`, `on:select` | Bind `.Auto`. The single-line editor accepts a suggestion or keeps free text. |
| [`widgets.MultiSelect()`](choice.md) · `ui-multi-select` | `id`, `on:query`, `on:action`, `on:select` | Bind `.Multi`. Toggle IDs across pages and optionally limit the number of selections. |
| [`widgets.Dialog()`](overlays.md#dialog) · `ui-dialog` | `id`, `title`, `on:cancel`, `on:confirm` | Blocks background controls. Use the default slot for the body and `disabled` for the confirm button. |
| [`widgets.Toast()`](overlays.md#toast) · `ui-toast` | `id`, `message`, `on:close` | A bottom notification with an optional action slot. |
| [`widgets.Popover()`](overlays.md#popover) · `ui-popover` | `id`, `anchor`, `title`, `on:close` | Place controls in the default slot beside an anchor. |
| [`widgets.ContextMenu()`](overlays.md#contextmenu) · `ui-context-menu` | `id`, `anchor`, `title`, `on:select`, `on:close` | Uses `.Items` or the path in `items`. The selection event carries an action ID. |
| [`widgets.TreeView()`](navigation.md#treeview) · `ui-tree-view` | `id`, `on:toggle`, `on:select`, `on:prev`, `on:next` | Bind a `treeview.View` at `.Tree` or specify another field path with `data`. The slot precedes the page controls. |
| [`widgets.Tabs()`](navigation.md#tabs) · `ui-tabs` | `id`, `on:change`, `on:close`, `on:prev`, `on:next` | Bind a `tabs.View` at `.Tabs` or specify another path. The slot follows the strip. The app renders the active panel. |
| [`widgets.DataTable()`](datatable.md) · `ui-data-table` | `id`, `on:sort`, `on:toggle`, `on:all`, `on:open`, `on:prev`, `on:next` | Set `data` to the path of a `datatable.View` (default `.Table`). The default slot sits on the left of the footer. The `navigation` slot sits beside the page controls. |
| [`widgets.FormField()`](form.md) · `ui-form-field` | `label`, `error` | Place a control in the default slot. Bind `error` to a message and optionally set `error-id`. The label, control and error keep their positions while typing. |
| `widgets.EmptyState` · `ui-empty-state` | `title`, `description` | Supply an optional `actions` slot with a button. |

The list, pagination and picker components accept `data` to override the default view path. List editors also support [input key bindings](choice.md#events). The [Planner template](../examples/09-planner/ui.html) places each picker inside a form field.

See [basic widgets](../widgets/widgets.go), [data entry widgets](../widgets/data.go) and the [Inventory template](../examples/06-inventory/ui.html). A component expands to native nodes with their existing semantics. Give each interactive instance a distinct ID. Pass a stable key to the root element of a repeated component. The caller owns state, event handlers and updates.

## Author a component in a Go package

```go
package controls

import "github.com/akapril/tailnative/component"

func All() component.Library {
    return component.Library{{
        Name: "ui-note",
        Template: `<div key="{{@key}}" class="{{@class}}">
            <h2>{{@title}}</h2>
            {{@slot}}
            <div class="flex-row">{{@slot.actions}}</div>
        </div>`,
        Defaults: map[string]string{"class": "p-4 gap-2"},
    }}
}
```

Import the package in the app, then use `lib := append(widgets.All(), controls.All()...)` and `app.TemplateCompiler(lib.Compile)`. The same library works with `app.Headless`. A caller can bind data in a loop and supply its own actions.

```html
<div>
  {{range .Notes}}
  <ui-note key="note-{{.ID}}" title="{{.Title}}">
    <span>{{.Body}}</span>
    <slot name="actions">
      <button id="open-{{.ID}}" value="{{.ID}}" on:click="open">Open</button>
    </slot>
  </ui-note>
  {{end}}
</div>
```

- Use lowercase names with a `ui-` prefix. Start the rest of the name with a letter. Digits and hyphens may follow.
- Reference quoted attributes with `{{@title}}` or forward a handler with `on:click="{{@on:click}}"`. Every referenced attribute is required unless it has a literal default. Escape values as ordinary HTML in the calling template.
- `{{@slot}}` inserts the default body. `{{@slot.actions}}` inserts the contents of one direct child `<slot name="actions">`. Missing slots expand to empty content. Slot markup and dynamic attributes use the surrounding template scope.
- Compose definitions in any order. Register all dependencies in the same library. Duplicate names, unknown attributes, missing required props, undeclared slots and dependency cycles return errors. Keep templates and their expansions within 4 MiB and component nesting within 64 levels.
- Compile trusted templates only. Bind user input through `{{.Field}}` at render time. The compiler does not load remote code, install packages or generate unique IDs.
- A failed reload leaves the last good template in place. If compilation fails before a secondary window opens, `OpenWindow` logs the error and returns nil.

### Static checks for custom libraries

`tailnative-check` recognizes all definitions returned by `widgets.All()`. For a third-party library, export its definitions from a separate development command so the checker can inspect them without executing the app. Replace the import path below with your module path.

```go
package main

import (
    "encoding/json"
    "log"
    "os"

    "example.org/controls"
)

func main() {
    if err := json.NewEncoder(os.Stdout).Encode(controls.All()); err != nil {
        log.Fatal(err)
    }
}
```

```sh
go run ./cmd/export-controls > components.json
go run github.com/akapril/tailnative/cmd/tailnative-check -components components.json ./app
```

Use `.component.html` for standalone component definitions. The checker treats them and inline Go literals containing `{{@` as declarations. It checks expanded application templates, including forwarded event names. The manifest is a development input. The native application imports the actual Go definitions.

### Mobile hosts and the optional web preview

UIKit and other drivers using `App.Run` use the registered compiler. The optional browser preview also receives the expanded template. For Android's direct `mobile.Session` API, call `lib.Compile` on the source and supply fully rendered native markup to `RenderFull` or `RenderPatch`. Those methods take HTML, so any remaining data expressions need to be resolved by the caller. [Protocol tests](../mobile/component_test.go) cover the resulting wire tree, event bindings and keyed updates.
