# Dialog, Toast, Popover and ContextMenu

Each widget expands into ordinary native controls. The optional `overlay.State` keeps one active panel and an independent notification. Use one state per window and update it on the UI goroutine. Each component can also bind to application-owned fields.

[Inbox](../examples/08-inbox/) uses all four. This smaller program shows the complete confirm and notify cycle.

```go
package main

import (
    "log"
    "time"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/overlay"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    var data struct {
        overlay.State
        Archived bool
    }
    lib := component.Library{widgets.Dialog(), widgets.Toast()}
    app := tn.New("Review", 500, 360).TemplateCompiler(lib.Compile)
    defer data.ClearToast()
    app.On("ask", func(tn.Event) { data.OpenDialog() })
    app.On("cancel", func(tn.Event) { data.Dismiss() })
    app.On("confirm", func(tn.Event) {
        if !data.Dialog { return }
        data.Dismiss()
        data.Archived = true
        data.Notify("Archived", 5*time.Second, app.Dispatch)
    })
    app.On("undo", func(tn.Event) {
        data.Archived = false
        data.ClearToast()
    })
    app.On("clear", func(tn.Event) { data.ClearToast() })
    app.OnKeyWhen("escape", func() bool { return data.Dialog }, func(tn.Event) { data.Dismiss() })
    const page = `<div class="p-6 bg-slate-100 dark:bg-slate-900">
      <button id="start" on:click="ask" disabled="{{.Archived}}" class="w-32 h-10">{{if .Archived}}Archived{{else}}Archive{{end}}</button>
      {{if .Dialog}}
      <ui-dialog id="review" title="Archive this note?" on:confirm="confirm" on:cancel="cancel">
        <p class="text-sm text-slate-600 dark:text-slate-200">You can undo this action for five seconds.</p>
      </ui-dialog>
      {{end}}
      {{if .Toast}}
      <ui-toast id="notice" message="{{.Toast}}" on:close="clear">
        <button id="undo" class="w-16 h-8" on:click="undo">Undo</button>
      </ui-toast>
      {{end}}
    </div>`
    if err := app.Run(page, &data); err != nil { log.Fatal(err) }
}
```

## Panel placement

By default, place each panel as a **direct child of a non-scrolling root** inside a conditional. Give every widget and trigger a unique, stable ID. The layout engine positions panels after the content, so opening one leaves the original row heights and flex widths intact. A visible dialog takes priority. The panel width and height are clamped inside the window with an eight-unit margin. Keep controls compact enough for the smallest target screen. Long menus need a shorter action list or an app-specific scrolling view.

A nested field can emit a `<div overlay="popover" portal="root" anchor="field-id">`. The parser moves the panel to the end of the root and keeps the trigger in place. A hidden, transparent or disabled ancestor suppresses the panel. If the trigger belongs to a visible dialog, its popover stays enabled above the dialog. Use unique IDs and keep the trigger outside scrolling content for reliable anchoring. [DatePicker](datepicker.md) and the [choice widgets](choice.md) set this attribute automatically.

For popovers and menus pass the trigger's ID as `anchor`. The panel prefers the lower left edge of that control and can align to the right edge or open above. Missing anchors and anchors below a native scroll container fall back to the window center. Menus follow their triggering controls.

## Dialog

Call `OpenDialog()` and use `{{if .Dialog}}`. Provide `title`, `on:confirm`, `on:cancel` and an optional body slot. Bind `disabled` to block confirmation during validation. `confirm-label`, `cancel-label` and their corresponding class attributes customize the actions. Call `Dismiss()` on cancel or successful completion. Keep the panel open on a failed write.

The dialog disables underlying controls in the rendered tree. Gate application shortcuts with `OnKeyWhen` too. Global shortcuts, OS menus, other windows and application shutdown remain under the host's control. The [Inbox template](../examples/08-inbox/ui.html) also dims its page groups on hosts with opacity support. The component stays inside the window. It leaves keyboard focus and accessibility roles to the underlying controls.

## Toast

`Notify(text, duration, app.Dispatch)` shows the latest message. The timer queues expiration onto the UI thread. Replacing or clearing a toast invalidates stale callbacks. A nonpositive duration or nil dispatcher leaves dismissal to the app. Use `ClearToast()` to close it or cancel the timer when leaving a screen. Supply a short optional action in the slot and bind `on:close`. Keep any undo operation in the application model.

## Popover

Use `OpenPopover("filter")` on the trigger and `Dismiss()` in the close handler. Slot controls keep their normal bindings. Popovers and menus are nonmodal. The close button, explicit application actions and registered shortcuts control dismissal. A click on empty space outside the panel does not automatically close it.

```html
{{if .Popover}}
<ui-popover id="options" anchor="{{.Anchor}}" title="View" on:close="dismiss">
  <button id="unread" value="unread" on:click="filter">Unread only</button>
</ui-popover>
{{end}}
```

## ContextMenu

Bind `on:contextmenu` on a button and pass its target ID in `value`. The handler receives this ID even when a different row is selected. Capture the target before opening the menu. Use `OpenMenu(anchor, items)` with nonblank, unique item IDs and nonblank labels. The model copies the supplied slice and rejects invalid replacements without closing the current panel.

```html
<button id="row-42" value="42" on:click="open" on:contextmenu="actions">Report</button>
<button id="more" value="42" on:click="actions">More</button>
{{if .Menu}}
<ui-context-menu id="actions" title="Actions" anchor="{{.Anchor}}"
  items=".Items" on:select="choose" on:close="dismiss"/>
{{end}}
```

The event value for `on:select` is the **action ID**. Check `Choose(e.Value)` before executing it. Only an enabled action in the open menu succeeds and dismisses it. Use `Danger` for destructive actions and `Disabled` for unavailable choices. `Move(-1)` and `Move(1)` cycle over enabled items. Bind Enter to the same choice handler with `Current()`. [Inbox](../examples/08-inbox/main.go) shows the conditional shortcuts, including Escape.

Desktop buttons support right-click and macOS also accepts Control-click. The Android and iOS hosts bind a long press. Keep an explicit More button for discoverability and alternative input. See the [platform matrix](api.md#cross-platform-feature-matrix) for verification scope.
