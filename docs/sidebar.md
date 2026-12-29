# Sidebar and Breadcrumb

A single [`sidebar.Model`](../sidebar/model.go) provides the page list and the current path. Both [widgets](../widgets/sidebar.go) send destination IDs to the same handler. Use `Model.Selected()` as the key for application content. [Proof](../examples/11-proof/) keeps a separate draft for each destination.

## Run a small library

Save the program as `main.go` inside the module and run `go run .` in that directory. Choose **Articles** in the breadcrumb, collapse the sidebar, then select **D** to reopen the article. The shortcut captions are labels for compact buttons. Use `App.OnKey` separately for keyboard shortcuts.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/sidebar"
    "github.com/akapril/tailnative/treeview"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    nav, err := sidebar.New([]treeview.Node{
        {ID: "home", Label: "Library"},
        {ID: "articles", Label: "Articles", Parent: "home"},
        {ID: "draft", Label: "Field notes", Parent: "articles"},
        {ID: "archive", Label: "Archive", Disabled: true},
    }, "draft")
    if err != nil { log.Fatal(err) }
    err = nav.SetShortcuts(map[string]string{
        "home": "L", "articles": "A", "draft": "D", "archive": "X",
    })
    if err != nil { log.Fatal(err) }

    lib := component.Library{widgets.Sidebar(), widgets.Breadcrumb()}
    app := tn.New("Library", 700, 430).TemplateCompiler(lib.Compile)
    data := struct{ Nav sidebar.View }{nav.View()}
    app.On("navigate", func(e tn.Event) {
        if nav.Select(e.Value) {
            data.Nav = nav.View()
        }
    })
    app.On("toggle", func(tn.Event) {
        nav.Toggle()
        data.Nav = nav.View()
    })
    const ui = `<div class="flex-row bg-white dark:bg-slate-950">
      <ui-sidebar id="side" title="Browse" on:select="navigate" on:toggle="toggle"
        class="w-56 h-full p-3 gap-3 bg-slate-100 dark:bg-slate-900"
        collapsed-class="w-20 h-full p-2 gap-3 bg-slate-100 dark:bg-slate-900"
        active-class="bg-emerald-700 text-white dark:bg-emerald-600"/>
      <div class="flex-1 h-full p-6 gap-5">
        <ui-breadcrumb id="path" on:select="navigate"/>
        <h1 class="text-2xl font-bold truncate text-slate-900 dark:text-white">{{.Nav.Label}}</h1>
        {{if eq .Nav.Selected "draft"}}
          <p class="text-sm text-slate-600 dark:text-slate-300">Birds of the northern wetlands</p>
        {{end}}
      </div>
    </div>`
    if err := app.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

## Selection and replacement

- Pass [tree nodes](navigation.md) with stable unique IDs. Siblings keep input order. Duplicate labels and disabled ancestors are allowed. The model rejects missing parents, cycles, blank IDs and blank labels.
- `New(nodes, "")` starts at the first enabled destination in tree order. An unavailable explicit initial ID returns an error. `Select(id)` rejects an empty, unknown or disabled ID and leaves the current page intact.
- `Toggle()` changes only the sidebar width and captions. The current selection and breadcrumb stay visible. `SetShortcuts` copies one to three characters per supplied ID. Unspecified IDs display their one-based row number. Pass `nil` to restore all numbers.
- `SetNodes(nodes)` validates the entire replacement before changing state. The selection follows its ID across reordering, renaming and moves. If it becomes unavailable, the nearest remaining enabled ancestor takes precedence over the first enabled destination. With no enabled destination, `Selected()` is empty and the breadcrumb shows its empty label.
- Keep a model on the UI goroutine. Refresh its independent `View()` snapshot after changes. `Rows` includes every destination. For a large, lazily browsed hierarchy, use a paged [TreeView](navigation.md) or [TreeSelect](hierarchy.md).

## Template options

Both widgets bind to `.Nav` by default. Override `data` to use a different path. Give each widget its own `id`. Put Sidebar in the [AppShell](shell.md) sidebar slot and Breadcrumb in its main area, or use them independently.

| Widget | Options |
| --- | --- |
| `ui-sidebar` | `class` and `collapsed-class` replace the two outer styles, including width and height. The defaults are 224 and 80 logical units wide. The title and toggle stay above a scrollable list. The default slot places an optional footer below the list. |
| `ui-sidebar` | Customize `title`, `title-class`, `collapse-label`, `expand-label`, `toggle-class`, `button-class`, `active-class`, `item-class`, `disabled-class` and `empty-label`. Only the expanded layout indents nested destinations. |
| `ui-breadcrumb` | Set `separator`, `separator-class`, `current-class`, `item-class`, `empty-label` and the outer `class`. For a horizontal toolbar, try `class="flex-1 flex-row items-center h-9 gap-1"`. Reserve room for the current label alongside the ancestor buttons. |

On narrow screens, give the breadcrumb a full row in the shell header or footer. The [mobile protocol test](../mobile/shell_test.go) uses this layout at 360 × 740. Long paths show the root, a noninteractive ellipsis, the parent and the current label. Ancestor buttons and sidebar buttons have bounded captions. The full labels remain in `Crumbs` and `Rows`. `View.Label` preserves the full current page title.

The [headless tests](../widgets/sidebar_test.go) target `side-toggle`, `side-list` and `side-item-draft` for a sidebar named `side`. A breadcrumb named `path` uses `path-item-articles` for a clickable ancestor, `path-gap` for an omitted segment and `path-current` for the read-only title.

Use [AppShell and Toolbar](shell.md) to frame the navigation and [SplitPane](splitpane.md) to divide the selected page into two resizable areas.
