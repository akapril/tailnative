# SplitPane

Use [`widgets.SplitPane()`](../widgets/split.go) to divide a workspace into two resizable areas. A [`splitpane.Pane`](../splitpane/pane.go) remembers the preferred size of the first area. The layout engine fits both areas into the current window.

## Try an editor and preview

Save this program as `main.go` inside the module and run `go run .`. Type a new headline. Drag the divider or click **Narrower** and **Wider**. Hide the preview, edit the title and restore the preview to see the updated text. **Reset** restores both panes and their original split.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/splitpane"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    pane, err := splitpane.New(splitpane.Config{
        Initial: 300, Min: 180, Max: 410, MinSecond: 200, Step: 24,
    })
    if err != nil {
        log.Fatal(err)
    }

    data := struct {
        Split splitpane.View
        Title string
    }{pane.View(), "A morning by the sea"}
    lib := component.Library{widgets.SplitPane()}
    app := tn.New("Preview", 720, 420).TemplateCompiler(lib.Compile)
    app.On("adjust", func(e tn.Event) {
        if pane.Action(e.Value) {
            data.Split = pane.View()
        }
    })
    app.On("edit", func(e tn.Event) {
        data.Title = e.Value
        app.Update()
    })
    const ui = `<div class="bg-slate-100 dark:bg-slate-900">
      <div class="h-14 flex-row items-center gap-2 px-4">
        <button id="less" value="smaller" disabled="{{.Split.SecondHidden}}" on:click="adjust">Narrower</button>
        <button id="more" value="larger" disabled="{{.Split.SecondHidden}}" on:click="adjust">Wider</button>
        <button id="preview" value="toggle-second" on:click="adjust">{{if .Split.SecondHidden}}Show preview{{else}}Hide preview{{end}}</button>
        <button id="reset" value="reset" on:click="adjust">Reset</button>
      </div>
      <ui-split-pane id="work" on:drag="adjust"
          first-class="p-4 gap-3 bg-white dark:bg-slate-800"
          second-class="p-4 gap-3 bg-indigo-50 dark:bg-indigo-950">
        <slot name="first">
          <span class="font-semibold text-slate-700 dark:text-slate-200">Headline</span>
          <input id="title" value="{{.Title}}" on:change="edit" class="h-10"/>
        </slot>
        <slot name="second">
          <span class="font-semibold text-indigo-700 dark:text-indigo-100">Preview</span>
          <h2 id="copy" class="truncate text-xl font-bold text-slate-900 dark:text-white">{{.Title}}</h2>
        </slot>
      </ui-split-pane>
    </div>`
    if err := app.Run(ui, &data); err != nil {
        log.Fatal(err)
    }
}
```

## Sizing and commands

- `splitpane.New` takes dimensions in logical units. The default axis `"x"` puts the first pane on the left. Axis `"y"` puts it at the top. Supply nonnegative dimensions and an `Initial` value within the first pane's `Min` and `Max`. A zero maximum leaves the upper bound open. A zero `Step` defaults to 32.
- Bind `pane.View()` to `.Split` or set `data` to a custom path. The divider sends `on:drag` with the **absolute** position in `Event.Value`, expressed as a decimal integer string measured from the split container's left or top edge. Pass the value directly to `pane.Action` and refresh the snapshot on the UI goroutine.
- The model clamps the preferred size to `Min` and `Max`. Layout reserves **12 logical units** for the divider, up to the available length. It protects `MinSecond` by reducing the first pane's displayed size as needed. When both minimums cannot fit, the panes split the remaining space in proportion to their minimums. Widening the window recovers the preferred size in `View.Size`.
- For example, the configuration above displays a first pane of 228 units in a 440-unit container. The divider takes 12 and the preview takes 200. The preferred size remains 300.
- Offer buttons for keyboard users and hosts without dragging. `smaller` and `larger` move the preferred position by one step. A decimal position sets it directly. Invalid commands, negative positions and sizing attempts while a pane is hidden return false. An accepted command can leave the size unchanged at a limit.
- `toggle-first` and `toggle-second` hide or restore the requested side and always show the other side. The remaining pane takes the entire space. Hiding a pane removes its native controls and the divider. Restoring it creates fresh controls. Keep draft text and other state in Go. Focus, cursor position and scroll offsets in removed views can be lost. `reset` restores both sides and the initial position.

## Styling and tests

Use the named `first` and `second` slots for content. The outer `class` defaults to `flex-1 h-full` and needs a parent with available space. The expanded split computes its own child frames, so put padding, gaps and content layout in `first-class`, `second-class` or inner containers. Use `divider-class` and `grip-class` for colors. Changing the grip's appearance leaves the divider width or height under layout control.

With the example mounted through `app.Headless(ui, &data, false)`, send `h.Send("work-divider", "drag", tn.Event{Value: "240"})`. In the initial window, `h.Find("work-first").W` and `h.Find("work-divider").X` should both be 240. Set `disabled="true"` on the widget to disable divider interaction. Button commands remain under application control. The [layout tests](../widgets/split_test.go) check both axes, small windows, and removal of either side.

[Proof](../examples/11-proof/) combines the split with [AppShell and Toolbar](shell.md) and [Sidebar and Breadcrumb](sidebar.md).
