# ComboBox, AutoComplete and MultiSelect

Choose a mode based on what the form stores. Each widget uses a separate `choice.Model` and renders a `choice.View` through the [component compiler](components.md).

| Widget | Default binding | Value to save | Behavior |
| --- | --- | --- | --- |
| `ui-combo-box` | `.Combo` | Zero or one ID | Search inside the panel. Choosing an option replaces the previous selection and closes the panel. |
| `ui-auto-complete` | `.Auto` | `Query` and an optional ID | Edit the text directly. Choosing a suggestion fills in its label and records its ID. Closing keeps the typed text. |
| `ui-multi-select` | `.Multi` | IDs in selection order | Toggle choices across pages and searches. The panel stays open until dismissed. |

[Planner](../examples/09-planner/) combines all four pickers in a desktop form with local storage and validation.

## Working example

Type `west` and press Enter to accept **West studio**. Type a custom location and press Escape to keep the exact text. Choose up to two pieces of equipment, then select **Done**. This example keeps everything in memory.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/choice"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    room, err := choice.New(choice.AutoComplete, []choice.Option{
        {ID: "east", Label: "East studio"},
        {ID: "west", Label: "West studio", Keywords: "sunset"},
    }, 4, 0)
    if err != nil { log.Fatal(err) }
    kit, err := choice.New(choice.MultiSelect, []choice.Option{
        {ID: "camera", Label: "Camera"},
        {ID: "lights", Label: "Lights"},
        {ID: "mic", Label: "Microphone"},
        {ID: "stand", Label: "Tripod", Disabled: true},
    }, 3, 2)
    if err != nil { log.Fatal(err) }

    data := struct{ Room, Kit choice.View }{room.View(), kit.View()}
    lib := component.Library{widgets.AutoComplete(), widgets.MultiSelect()}
    app := tn.New("Studio", 410, 540).TemplateCompiler(lib.Compile)
    handle := func(m *choice.Model, command string) tn.Handler {
        return func(e tn.Event) {
            if m == room { kit.Close() } else { room.Close() }
            switch command {
            case "action":
                m.Action(e.Value)
            case "query":
                m.Input(e.Value)
            case "select":
                m.Choose(e.Value)
            case "submit":
                if !m.Action("submit") && m == room { m.Close() }
            default:
                m.Action(command)
            }
            data.Room, data.Kit = room.View(), kit.View()
            if command == "query" { app.Update() }
        }
    }
    app.On("roomActions", handle(room, "action"))
    app.On("roomInput", handle(room, "query"))
    app.On("roomPick", handle(room, "select"))
    app.On("roomUp", handle(room, "up"))
    app.On("roomDown", handle(room, "down"))
    app.On("roomEnter", handle(room, "submit"))
    app.On("roomEscape", handle(room, "close"))
    app.On("kitActions", handle(kit, "action"))
    app.On("kitInput", handle(kit, "query"))
    app.On("kitPick", handle(kit, "select"))
    app.On("kitUp", handle(kit, "up"))
    app.On("kitDown", handle(kit, "down"))
    app.On("kitEnter", handle(kit, "submit"))
    app.On("kitEscape", handle(kit, "close"))

    const ui = `<div class="p-5 gap-3 bg-slate-100 dark:bg-slate-900">
      <span class="font-semibold text-slate-700 dark:text-white">Location</span>
      <ui-auto-complete id="room" data=".Room" placeholder="Studio or custom address"
        on:action="roomActions" on:query="roomInput" on:select="roomPick"
        on:up="roomUp" on:down="roomDown" on:submit="roomEnter" on:escape="roomEscape"/>
      <span class="font-semibold text-slate-700 dark:text-white">Equipment</span>
      <ui-multi-select id="kit" data=".Kit" placeholder="Choose up to two"
        on:action="kitActions" on:query="kitInput" on:select="kitPick"
        on:up="kitUp" on:down="kitDown" on:submit="kitEnter" on:escape="kitEscape"/>
    </div>`
    if err := app.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

For a single required equipment ID, switch the model to `choice.ComboBox`, set the maximum to 1 and replace `widgets.MultiSelect()` and `ui-multi-select` with `widgets.ComboBox()` and `ui-combo-box`. Update the placeholder and [validate](form.md) that the selection contains one ID before saving.

## Events

Bind all seven events on each field. Update the bound view after every state change. The widget forwards native `on:change` edits to `on:query`. Call `app.Update()` after changing the view in that handler so suggestions refresh during typing.

| Binding | Model call | Effect |
| --- | --- | --- |
| `on:action` | `m.Action(e.Value)` | The trigger sends `toggle`. The footer sends `prev`, `next`, `clear` or `close`. Clear resets text and selections while keeping the panel open. |
| `on:query` | `m.Input(e.Value)` | Opens the list and searches labels and keywords, ignoring case and surrounding whitespace for matching. |
| `on:select` | `m.Choose(e.Value)` | Accepts an enabled ID on the visible page. A click from a closed or replaced page fails if its ID is no longer available there. |
| `on:up`, `on:down` | `m.Action("up")`, `m.Action("down")` | Opens the panel or moves the highlight across pages, skipping disabled rows and stopping at the ends. |
| `on:submit` | `m.Action("submit")` | Accepts the highlighted option. Returns false without one. The example closes the room panel in that case. |
| `on:escape` | `m.Action("close")` | Dismisses the panel. The two list-only modes discard the search and keep their selections. |

Input key events carry editor text in `Event.Value`. Route them by binding name. Keep commands and option IDs separate so options named `clear` or `next` work normally. For a host without keyboard events, users can tap suggestions and the footer controls.

## Values and state

- Use nonblank unique IDs and nonblank labels. Labels may repeat. Add aliases or transliterations in `Keywords`. `choice.New(mode, options, pageSize, maxSelected)` requires a positive page size. A maximum of 0 allows unlimited multiple selections. Single-value modes accept 0 or 1.
- `View()` returns a snapshot. `Rows` holds the current result page. `Active` marks the keyboard highlight and `Selected` marks membership. `Page` starts at 1, `Pages` is at least 1, and `Total` counts matches including disabled choices. Closing drops the result rows. `View.Selected` still contains committed options across all pages.
- Use `IDs()` for the stored identities and `View.Label` for display. At the MultiSelect limit, `AtLimit` becomes true and unselected rows become disabled. Use `Remove(id)` to drop a selected option even when it is filtered out.
- AutoComplete preserves the original input in `View.Query`. A user edit detaches the old ID even when the text equals an option label. Ignore echoes of programmatic text changes from custom hosts. Only an explicit choice or `SetSelected` links the text to an ID.
- `SetSelected(ids...)` validates the whole selection before changing it. `SetOptions(options)` keeps surviving enabled IDs and drops removed or disabled options. An accepted AutoComplete suggestion follows its updated label. If it disappears, its text stays editable. Invalid replacements leave the previous state intact.
- Keep each model on the UI goroutine. Apply background results through `app.Dispatch` and discard late responses for outdated queries. The app coordinates open panels. Close other pickers when opening one, and call `Close()` when disabling the field.

## Layout and tests

Each field needs a unique `id`. Override its default binding with a path such as `data=".Room"`. The [popover](overlays.md#popover) attaches to the window root using `portal="root"` so the field can sit inside a nested form. Keep the page size small enough for the shortest target window. Use `class`, `input-class`, `panel-class`, `active-class` and `selected-class` to customize the appearance.

The [widget tests](../widgets/choice_test.go) use `App.Headless` to exercise the same bindings. For `id="kit"`, the list trigger is `kit`, its editor is `kit-query` and an option is `kit-opt-camera`. For AutoComplete, `room` is the editor and `room-toggle` opens or closes suggestions.
