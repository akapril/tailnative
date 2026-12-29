# AppShell and Toolbar

`ui-app-shell` is a window template with optional regions around a flexible main area. `ui-toolbar` turns an ordered list of actions into keyed native buttons. Use either component independently or put the toolbar in the header.

## Working example

Click **Outline** to hide the sidebar and **Large** to increase the reading size. **Reset** becomes available after a change. The two size buttons share a group, so choosing the active size again keeps it selected.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/toolbar"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    bar, err := toolbar.New([]toolbar.Action{
        {ID: "outline", Label: "Outline", Toggle: true, Active: true},
        {ID: "regular", Label: "Regular", Group: "size", Active: true},
        {ID: "large", Label: "Large", Group: "size"},
        {ID: "reset", Label: "Reset"},
    })
    if err != nil { log.Fatal(err) }

    var page struct {
        Toolbar toolbar.View
        Outline, Large bool
    }
    refresh := func() {
        page.Outline = bar.Active("outline")
        page.Large = bar.Active("large")
        bar.SetDisabled("reset", page.Outline && !page.Large)
        page.Toolbar = bar.View()
    }
    refresh()
    lib := component.Library{widgets.AppShell(), widgets.Toolbar()}
    app := tn.New("Reading room", 690, 360).TemplateCompiler(lib.Compile)
    app.On("tool", func(e tn.Event) {
        if !bar.Invoke(e.Value) { return }
        if e.Value == "reset" {
            bar.SetActive("regular", true)
            bar.SetActive("outline", true)
        }
        refresh()
    })

    const ui = `<ui-app-shell body-class="p-4 gap-4"
        main-class="p-6 gap-4 rounded-xl bg-white dark:bg-slate-900">
      <slot name="header">
        <ui-toolbar id="reader" on:action="tool">
          <slot name="left">
            <h1 class="flex-1 text-lg font-bold text-slate-900 dark:text-slate-100">Reading room</h1>
          </slot>
          <slot name="right">
            <span class="w-16 text-xs text-center text-slate-500 dark:text-slate-300">CH. 01</span>
          </slot>
        </ui-toolbar>
      </slot>
      <slot name="sidebar">
        {{if .Outline}}
          <div id="outline" class="w-40 h-full p-4 gap-3 rounded-xl bg-indigo-50 dark:bg-indigo-950">
            <span class="text-sm font-bold text-indigo-700 dark:text-indigo-100">In this chapter</span>
            <span class="text-sm text-slate-700 dark:text-slate-300">01   The shoreline</span>
            <span class="text-sm text-slate-700 dark:text-slate-300">02   The lighthouse</span>
          </div>
        {{end}}
      </slot>
      <h2 class="text-xl font-bold text-slate-900 dark:text-white">The shoreline</h2>
      <p id="excerpt" class="whitespace-pre-wrap text-slate-700 dark:text-slate-200 {{if .Large}}text-xl{{else}}text-base{{end}}">At low tide the path reappears between the rocks. We follow it until the lighthouse comes into view.</p>
      <slot name="footer">
        <span id="size" class="h-8 px-4 text-sm text-slate-600 dark:text-slate-300">{{if .Large}}Large{{else}}Regular{{end}} text</span>
      </slot>
    </ui-app-shell>`
    if err := app.Run(ui, &page); err != nil { log.Fatal(err) }
}
```

## Shell regions

Place named slots directly under `ui-app-shell`. Their contents expand in the caller's template scope. Omitted regions consume no space. To hide a region dynamically, put its conditional **inside** the slot as shown above.

| Region | Placement and sizing |
| --- | --- |
| `header` | Top of the window. The supplied controls determine its height. |
| `sidebar` | Left side of the body. Give the sidebar its own width and `h-full`. |
| Default content | Fills the remaining body width and height. Use `flex-1` on a child that should fill the main column. |
| `footer` | Bottom of the window. The supplied controls determine its height. |
| `overlays` | Root-level [dialogs, menus, popovers and toasts](overlays.md). These leave the body dimensions unchanged. |

The shell ID defaults to `shell`. Its body and main area have stable keys and IDs `shell-body` and `shell-main`. A custom `id` changes both prefixes. This keeps a mounted editor in the main area when the sidebar disappears. Use `class` for the root surface, `body-class` for sidebar spacing, and `main-class` for the content surface. Keep scrolling on a child inside the main area.

## Toolbar commands

Bind `toolbar.View` at `.Toolbar` or pass a custom path such as `data=".Tools"`. Set `id` and `on:action`. The left slot, default content, generated buttons and right slot appear in that order. A flexible title or spacer before the buttons pushes them to the right. Keep enough width for all visible actions. Mark stateful slot controls with a stable `key` if actions can be added or removed before them.

- `toolbar.New` and `SetActions` copy the full action list. Every action needs a unique nonblank ID and a nonblank label. Labels may repeat. Invalid replacements leave the previous toolbar intact.
- Call `Invoke(e.Value)` before performing application work. Unknown or disabled actions return false. A plain command preserves its active state. A `Toggle` action flips it. A nonempty `Group` selects one member and clears the others. A group can start with zero or one active member. Combining `Toggle` and `Group` is invalid.
- Use `Active(id)`, `SetActive(id, active)` and `SetDisabled(id, disabled)` to synchronize application state. Disabling preserves the selection. Refresh `View()` after updates. Serialize mutations on the UI goroutine.
- Override the strip with `class`, shared button dimensions with `action-class` and button colors with `item-class`, `active-class` or `disabled-class`. Disabled styling takes precedence.
- The toolbar emits the action ID in `Event.Value`. To click **Large** in a [Headless test](../widgets/shell_test.go), send a `click` to `reader-action-large`. Reordering buttons preserves their keys.

See [Sidebar and Breadcrumb](sidebar.md) for shared navigation and [SplitPane](splitpane.md) for a resizable main area.
