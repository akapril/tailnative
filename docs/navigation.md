# Tree views and tabs

Use [`treeview.Tree`](../treeview/tree.go) and [`tabs.Tabs`](../tabs/tabs.go) independently or together. They manage navigation in Go. The optional [component constructors](../widgets/navigation.go) produce native buttons, labels and containers. Register just the definitions you need, or use `widgets.All()`.

## Try a small navigator

Save this program in a new directory inside the module and run `go run .`. Select a title to open its tab, expand or collapse the parent, and close a child with **×**. The pinned Home tab remains open.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/tabs"
    "github.com/akapril/tailnative/treeview"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    nodes := []treeview.Node{
        {ID: "home", Label: "Home"},
        {ID: "notes", Parent: "home", Label: "Notes"},
        {ID: "ideas", Parent: "home", Label: "Ideas"},
    }
    tree, err := treeview.New(nodes, 4)
    if err != nil { log.Fatal(err) }
    tree.ExpandAll()
    strip, err := tabs.New([]tabs.Tab{{ID: "home", Label: "Home"}}, 2)
    if err != nil { log.Fatal(err) }
    data := struct {
        Tree treeview.View
        Tabs tabs.View
        ID string
    }{}
    refresh := func() {
        data.Tree, data.Tabs, data.ID = tree.View(), strip.View(), strip.Active()
    }
    reveal := func() { tree.Select(strip.Active()); refresh() }
    reveal()
    lib := component.Library{widgets.TreeView(), widgets.Tabs()}
    a := tn.New("Navigator", 680, 320).TemplateCompiler(lib.Compile)
    a.On("toggle", func(e tn.Event) { tree.Toggle(e.Value); refresh() })
    a.On("open", func(e tn.Event) {
        for _, n := range nodes {
            if n.ID == e.Value {
                if err := strip.Open(tabs.Tab{ID: n.ID, Label: n.Label, Closable: true}); err != nil {
                    log.Print(err)
                    return
                }
                reveal()
                return
            }
        }
    })
    a.On("back", func(tn.Event) { tree.GoTo(tree.Page()-1); refresh() })
    a.On("more", func(tn.Event) { tree.GoTo(tree.Page()+1); refresh() })
    a.On("activate", func(e tn.Event) { strip.Activate(e.Value); reveal() })
    a.On("close", func(e tn.Event) { strip.Close(e.Value); reveal() })
    a.On("left", func(tn.Event) { strip.Move(-1); reveal() })
    a.On("right", func(tn.Event) { strip.Move(1); reveal() })
    const ui = `<div class="flex-row gap-4 p-4 bg-white dark:bg-slate-900">
      <ui-tree-view id="nav" class="w-52 h-full flex-col gap-2"
        on:toggle="toggle" on:select="open" on:prev="back" on:next="more"/>
      <div class="flex-1 h-full gap-3">
        <ui-tabs id="docs" on:change="activate" on:close="close" on:prev="left" on:next="right"/>
        <span class="text-slate-800 dark:text-white">Active panel · {{.ID}}</span>
      </div>
    </div>`
    if err := a.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

Use distinct widget IDs and stable model IDs. The templates look up `.Tree` and `.Tabs` by default. To bind another view, supply a field path like `data=".Outline"`. Keep each model on one goroutine, rebuild its view after changes and use `app.Update()` for text edits or `app.Dispatch` for background updates.

## TreeView

- `treeview.New(nodes, pageSize)` starts collapsed. Each node needs a unique nonblank ID and a nonblank label. A blank parent ID denotes a root. Parents may follow their children. Siblings keep input order. `SetNodes` rejects duplicates, missing parents and cycles without changing the previous tree.
- `Toggle(id)`, `ExpandAll()` and `CollapseAll()` control disclosure independently of selection. Disabled branches can expand. Selecting an enabled node opens its ancestors and visits its page. Collapsing an ancestor retains the hidden selection. `Select("")` clears it.
- `Filter(query)` keeps case-insensitive title matches and their ancestors. The disclosure controls are disabled while the filter supplies temporary expansion. Clear with `Filter("")` to restore expansion and return to page one. Hidden nodes cannot be newly selected during filtering.
- `Move(1)` and `Move(-1)` cross pages, skip disabled rows and stop at the ends. With no selected row on the page, they start from the first or last available row. `GoTo(page)` changes pages independently of selection.
- The entire hierarchy stays in memory. `View()` formats just one page. Each row uses 36 logical units with a 4-unit gap. Reserve 40 more units for the footer and its gap. The default slot supplies leading footer controls. Indentation stops growing after six levels. `Row.Depth` retains the full depth. `label-width="w-26"` sets a fixed label width for short titles.

## Tabs

- `tabs.New(items, limit)` selects the first enabled item. `Open(tab)` opens a new enabled tab or activates an existing ID with its original metadata. Labels may repeat. `SetTabs` validates a complete replacement including dirty flags. Preserve drafts before replacing the list.
- `Activate(id)` brings an enabled tab into view. `Move(delta)` wraps among enabled tabs. The strip renders at most `limit` items. Overflow arrows cycle through enabled tabs. The default slot follows the strip. Choose a limit and short labels that fit the available width.
- `Close(id)` rejects disabled, non-closable and dirty tabs. After closing the active tab, selection moves to the next available item on the right, then the left. An empty or entirely disabled strip has no active ID.
- The caller owns the active panel. Use an element such as `<div key="editor-{{.ID}}">` around the editor to isolate native undo state. Save drafts in Go by ID on every edit. Call `SetDirty(id, true)` when a document changes. Clear the flag only after a successful write or explicit discard, then retry `Close`.

[Workbench](../examples/07-workbench/) implements these actions with local files, live search, a close prompt and conflict detection. The widgets keep the OS in charge of keyboard focus. For mobile hosts use the [component setup](components.md#mobile-hosts-and-the-optional-web-preview) and size the page and strip for the display. Native screen-reader roles for a tree or tab list have not been verified.
