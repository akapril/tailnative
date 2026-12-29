# DatePicker

Bind a `datepicker.View` to `ui-date-picker` for a single calendar date. A button stays in the form while the month grid opens in a [popover](overlays.md#popover) attached to the window root. The widget uses the same Go date rules and native controls across hosts.

[Planner](../examples/09-planner/) combines all four pickers in a desktop form with local storage and validation.

## Working example

The initial selection and reference date below are fixed so the example always opens on leap day. Omit `Today` to use the local calendar date at construction.

```go
package main

import (
    "log"
    "time"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/datepicker"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    p, err := datepicker.New(datepicker.Config{
        Value: "2028-02-29", Today: "2028-02-21",
        Min: "2027-01-01", Max: "2029-12-31",
        Disabled: []string{"2028-02-16", "2028-03-01"},
        FirstDay: time.Monday,
    })
    if err != nil { log.Fatal(err) }
    data := struct{ Date datepicker.View }{p.View()}
    refresh := func() { data.Date = p.View() }
    page := func(step int) tn.Handler {
        return func(e tn.Event) {
            if e.Value == "12" { p.Move(12 * step) } else { p.Move(step) }
            refresh()
        }
    }
    lib := component.Library{widgets.DatePicker()}
    app := tn.New("Appointment", 380, 510).TemplateCompiler(lib.Compile)
    app.On("toggle", func(tn.Event) { p.Toggle(); refresh() })
    app.On("previous", page(-1))
    app.On("next", page(1))
    app.On("pick", func(e tn.Event) { p.Select(e.Value); refresh() })
    app.On("today", func(tn.Event) { p.Today(); refresh() })
    app.On("clear", func(tn.Event) { p.Clear(); refresh() })
    app.OnKeyWhen("escape", p.IsOpen, func(tn.Event) { p.Close(); refresh() })
    const ui = `<div class="p-5 gap-2 bg-slate-100 dark:bg-slate-900">
      <span class="font-semibold text-slate-700 dark:text-white">Appointment date</span>
      <ui-date-picker id="appointment" on:toggle="toggle" on:prev="previous"
        on:next="next" on:select="pick" on:today="today" on:clear="clear"/>
    </div>`
    if err := app.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

## Date rules

- Supply dates in ISO form, for example `2028-02-29`. Years run from 0001 through 9999. `New` rejects invalid dates, reversed bounds, invalid weekday settings and unavailable initial values. Both bounds are inclusive.
- `Value()` returns a date string or the empty string. The model does calendar arithmetic in UTC and never interprets the committed date as a local timestamp. Give the picker an explicit `Today` for a business timezone.
- `Open()` starts at the selected month. Without a selection, it starts at the month of `Today`, clamped to the allowed range. `Move(delta)` pages by whole months only while open. `Close()` discards the browsed page. Browsing never changes the selection.
- `Select(iso)` and `Today()` commit and close on success. An invalid or unavailable date returns false and leaves the picker unchanged. Muted dates from adjacent months are selectable if available. `Clear()` removes the selection and closes the panel. Use [form validation](form.md) to require a value on submission.
- Call `View()` after changes. A closed picker omits the grid. An open picker returns six weeks of cells in display order. Treat the picker as UI-thread state.

## Template options

The default binding is `.Date`. Override it with a path such as `data=".Due"`. Give each field a unique `id`. Bind `disabled` to prevent opening the calendar and hide an existing panel. Templates control visibility, so call `Close()` as well when a field becomes unavailable. The default panel measures 304 by 334 logical units. Supply `class` to replace trigger styling, `panel-class` for the popover and `selected-class` for the chosen date.

| Binding | Interaction |
| --- | --- |
| `on:toggle` | Trigger or close button |
| `on:prev`, `on:next` | Single arrows send `"1"`, double arrows send `"12"` |
| `on:select` | The selected ISO date in `Event.Value` |
| `on:today`, `on:clear` | Select the reference date or clear the field |

For a Monday-first Chinese calendar use these configuration fields. Supply weekday labels in Sunday-first order. The picker rotates them to match `FirstDay`. Set `placeholder="选择日期"`, `today-label="今天"` and `clear-label="清除"` on the widget.

```go
FirstDay: time.Monday,
Weekdays: [7]string{"日", "一", "二", "三", "四", "五", "六"},
MonthFormat: "2006 年 1 月",
```

[Widget tests](../widgets/date_test.go) show how to target individual controls. For `id="due"`, the month buttons are `due-prev` and `due-next`. Year buttons add `-year`. A day has a stable ID such as `due-day-2028-02-29`.
