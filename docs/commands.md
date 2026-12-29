# CommandPalette and ShortcutManager

Give each command one stable ID. A toolbar button, a search result and a keyboard shortcut can all pass that ID to the same function. [Queue](../examples/12-queue/) uses this pattern for reordering items, undo and save.

## Run a small workspace

Save this as `main.go` in a directory inside the module and run `go run .` there. Click **Commands**, type **notes** or **草稿** and press Enter to open Drafts. Try opening the palette again with Cmd+K on macOS or Ctrl+K on Windows and Linux. Use the arrow keys to move across pages. Escape closes the panel.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/commandpalette"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/shortcut"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    lib := component.Library{widgets.CommandPalette()}
    app := tn.New("Workspace", 660, 480).TemplateCompiler(lib.Compile)
    data := struct {
        Section, Hint string
        Palette commandpalette.View
    }{Section: "Home"}

    keys, err := shortcut.New([]shortcut.Binding{
        {ID: "open", Key: "Mod+K", Scope: "workspace"},
        {ID: "drafts", Key: "Mod+D", Scope: "workspace",
            Enabled: func() bool { return data.Section != "Drafts" }},
    })
    if err != nil { log.Fatal(err) }
    keys.SetScope("workspace")
    data.Hint = keys.Label("open")
    p, err := commandpalette.New([]commandpalette.Command{
        {ID: "drafts", Label: "Drafts", Keywords: "草稿 notes", Shortcut: keys.Label("drafts")},
        {ID: "publish", Label: "Publish all", Disabled: true},
        {ID: "archive", Label: "Archive", Keywords: "history"},
        {ID: "home", Label: "Home"},
    }, 3)
    if err != nil { log.Fatal(err) }

    refresh := func() {
        if p.IsOpen() {
            keys.SetScope("palette")
        } else {
            keys.SetScope("workspace")
        }
        data.Palette = p.View()
    }
    run := func(id string) {
        switch id {
        case "open":
            p.SetDisabled("drafts", data.Section == "Drafts")
            p.Open()
        case "drafts":
            data.Section = "Drafts"
        case "archive":
            data.Section = "Archive"
        case "home":
            data.Section = "Home"
        }
        refresh()
    }
    choose := func(id string) {
        if p.Choose(id) { run(id) }
    }
    if err := keys.Bind(app, run); err != nil { log.Fatal(err) }
    app.On("open", func(tn.Event) { run("open") })
    app.On("query", func(e tn.Event) { p.Input(e.Value); refresh(); app.Update() })
    app.On("select", func(e tn.Event) { choose(e.Value) })
    app.On("action", func(e tn.Event) { p.Action(e.Value); refresh() })
    app.On("up", func(tn.Event) { p.Action("up"); refresh() })
    app.On("down", func(tn.Event) { p.Action("down"); refresh() })
    app.On("submit", func(tn.Event) { choose(p.Current()) })
    app.On("escape", func(tn.Event) { p.Close(); refresh() })
    const ui = `<div class="p-6 gap-5 bg-slate-50 dark:bg-slate-950">
      <h1 id="section" class="text-2xl font-bold text-slate-900 dark:text-white">{{.Section}}</h1>
      <button id="open" on:click="open" class="h-10 w-52 rounded-lg text-white bg-indigo-600">Commands   {{.Hint}}</button>
      <ui-command-palette id="cmd" on:query="query" on:select="select" on:action="action"
          on:up="up" on:down="down" on:submit="submit" on:escape="escape"/>
    </div>`
    if err := app.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

## Search and dispatch

- [`commandpalette.New`](../commandpalette/palette.go) takes a command slice and a positive page size. IDs must be unique and nonblank. Labels must be nonblank and may repeat. Use compact IDs suitable for template control IDs.
- `Open()` shows the first available command. `Input(text)` opens or refilters the list. Each whitespace-separated term must occur in the label, ID or keywords. Matching ignores case. Exact label matches precede label prefixes, followed by other matches in declaration order. Include translations and transliterations in `Keywords` as needed.
- `Current()` returns the highlighted ID or an empty string. `Action("up")` and `Action("down")` skip disabled rows and cross page boundaries without wrapping. Use `prev`, `next`, `toggle`, `clear` or `close` for paging, visibility and search. Clearing keeps the panel open. Closing clears the search.
- `Choose(id)` accepts an enabled, visible row once, closes the palette and returns true. A click supplies the ID in `Event.Value`. Enter uses `Current()`. `Action("submit")` also accepts and closes, so save the current ID before calling it. Keep command IDs separate from navigation actions, even if a command is named `next`.
- `SetCommands(commands)` validates a complete replacement before updating and preserves a matching, enabled cursor during search. `SetDisabled(id, disabled)` changes a single command. Refresh `View()` after any change. Keep both models on the UI goroutine. Recheck any business preconditions in the command handler.

## Window shortcuts

[`shortcut.New`](../shortcut/manager.go) normalizes bindings for the running OS. Use `NewForOS(goos, bindings)`, `Normalize(goos, spec)` and `Resolve(spec)` for deterministic tests. Each binding holds one chord. Use a single ASCII letter, digit, Up, Down, Enter, Esc or Space. Optional modifiers are Mod, Cmd, Ctrl, Alt and Shift. Normalization accepts Command, Control, Option, Opt, Escape and Return. It trims spaces, folds case and orders modifiers as `cmd+ctrl+alt+shift`. Mod maps to Cmd for darwin and ios, and Ctrl for windows, linux and android. Repeated modifiers, unsupported keys and Cmd on other platforms return errors.

- `Bind(app, run)` installs one conditional `App.OnKeyWhen` handler per normalized chord. Bind once before `Run`. Native dispatch is window-level on macOS, Windows and Linux. Text editors retain their own keyboard handling. Keep the visible trigger and the input's navigation events for editing, touch and mobile hosts.
- `SetScope(name)` switches between named contexts. The empty scope applies throughout the window. An active named binding masks a matching window binding even when its `Enabled` function returns false. Other window bindings stay active. Put scene-specific shortcuts in a named scope to suspend them while a dialog is open.
- Duplicate chords in one scope return an error within a manager. Direct registrations through `OnKey` or `OnKeyWhen` for the same chord can replace each other. Reserve menu and system shortcuts separately. Keyboard layouts can change the character generated by Shift plus a digit. Prefer letters for portable modified shortcuts.
- `Label(id)` gives the preferred shortcut in the current scope, including disabled actions, or an empty string if none applies. Set `Command.Shortcut` before switching away from the workspace scope. This field only supplies a display hint.

## Panel layout and tests

Place the [widget](../widgets/palette.go) directly under the root or in the [AppShell](shell.md) overlays slot. It uses the [dialog](overlays.md) layout and blocks background controls. The default data path is `.Palette`. The desktop search editor requests focus on creation. Keep the palette ID stable when filtering. Use `app.Update()` in the query handler to request fresh results during text entry.

The default panel is 480 logical units wide and adapts to the available window width. Five command slots take 388 units in total. Choose a small page size for short windows. The list reserves space for its rows so the editor stays still when a search narrows results. Customize `title`, `placeholder`, `empty-label`, `close-label` and `hint-label` for your language and input method. The style attributes are `class`, `title-class`, `input-class`, `action-class`, `item-class`, `active-class` and `disabled-class`.

For [headless tests](../widgets/palette_test.go), send `change`, `up`, `down`, `submit` or `escape` to `cmd-query`. Click `cmd-opt-drafts` to choose Drafts or use `cmd-prev`, `cmd-next` and `cmd-close` for panel actions. An empty result displays `cmd-empty`. The [mobile protocol test](../mobile/commands_test.go) checks portrait layout, stable editor IDs and tap events across filtering and paging. Test shortcuts with `Resolve` separately. Native focus and system key delivery need desktop verification.
