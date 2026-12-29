# Chart

`widgets.Chart()` renders a multi-series line or grouped bar chart. A native canvas draws the grid, marks and selection band. Native buttons below the plot select a category and show its values in a detail row. The buttons share their centers with the plotted categories.

## Run the example

Put this example in `main.go` in a Go module that imports TailNative. Run `go run . --light` or `go run . --dark`. Select **Wed** to compare a negative value with zero. Choose **Line / bar** to switch representations. Select **Wed** again to clear the detail.

```go
package main

import (
    "log"
    "os"
    "strconv"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/chart"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    s := chart.Spec{
        Kind: chart.Line, Width: 600, Height: 340, Selected: 4,
        Labels: []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"},
        Series: []chart.Series{
            {Name: "Studio", Values: []float64{12, 25, -9, 8, 39, 26, 35}},
            {Name: "Gallery", Values: []float64{8, 14, 0, 22, 13, -5, 11}},
        },
    }
    for _, arg := range os.Args[1:] {
        if arg == "--dark" { s.Dark = true }
    }
    var page struct{ Chart chart.View }
    lib := component.Library{widgets.Chart()}
    a := tn.New("Daily change", 632, 424).TemplateCompiler(lib.Compile)
    refresh := func() {
        v, err := chart.Layout(s)
        if err != nil { log.Fatal(err) }
        page.Chart = v
    }
    refresh()
    a.OnThemeChange(func(dark bool) { s.Dark = dark; refresh(); a.Update() })
    a.On("select", func(e tn.Event) {
        i, err := strconv.Atoi(e.Value)
        if err != nil || i < 0 || i >= len(s.Labels) { return }
        if i == s.Selected { i = -1 }
        s.Selected = i
        refresh()
    })
    a.On("switch", func(tn.Event) {
        if s.Kind == chart.Line { s.Kind = chart.Bar } else { s.Kind = chart.Line }
        refresh()
    })
    const ui = `<div class="p-4 gap-3 bg-slate-100 dark:bg-slate-950">
      <div class="flex-row h-10 items-center">
        <h1 class="flex-1 text-lg font-semibold text-slate-800 dark:text-slate-100">Daily change</h1>
        <button id="kind" on:click="switch" class="w-28 h-8 rounded-lg text-sm bg-indigo-600 text-white">Line / bar</button>
      </div>
      <ui-chart id="sales" data=".Chart" on:select="select"/>
    </div>`
    if err := a.Run(ui, &page); err != nil { log.Fatal(err) }
}
```

## Data and sizing

- Pass a fresh `chart.Layout(spec)` result to the template after changing data, selection, size, theme or chart type. The result contains the encoded `Plot`, native `Ticks`, selectable `Points` and `Legend` entries. The view owns its values independently of the source slices.
- Choose `chart.Line` or `chart.Bar`. A chart accepts one to four series and one to 24 category labels. Each series supplies one value per label in the same order. Categories use their index for identity, so labels may repeat. Names and labels must be nonblank, valid UTF-8 up to 256 bytes without ASCII control codes. Long category labels shorten on the axis. The selected label is available in full as `View.Label`.
- Use opaque RGB colors such as `0x0d9488`. A zero color uses the theme palette. Set `Spec.Dark` to the current appearance for the grid, selection band, markers and default colors. The surrounding controls use the normal `dark:` styles. The example sets the initial palette through a command-line flag.
- `Width` and `Height` include the entire component. Allow at least 600 × 280 logical points, up to 8192 on each axis. Each category requires 40 points after reserving 104 points for margins and the vertical axis. At 600 points wide, up to 12 categories fit. Rebuild the view at the new dimensions when resizing.
- The shared linear scale includes zero. Negative bars extend below the baseline. A zero value has no bar. An all-zero chart spans 0 to 4. Values may be zero or have finite magnitude between 1e-300 and 1e300. Details use up to six significant digits. Keep the source for full precision.
- Invalid sizes, data or numeric values return `chart.ErrSize`, `chart.ErrData` or `chart.ErrValue` and an empty view. When editing data interactively, keep the previous valid view until the next layout succeeds.

## Events and appearance

`Selected` is zero-based. The zero value selects the first category. Use `-1` for an unselected chart. Set `on:select` to receive a decimal category index in `Event.Value`. The host decides whether selecting the same label twice clears it. Inspect points through the axis buttons. The plot itself has no pointer tracking.

For `id="sales"`, use `sales-plot`, `sales-axis`, `sales-legend`, `sales-point-0`, `sales-detail` and the conditional `sales-label` in headless tests. The default data path is `.Chart`. Override `empty-label` for a different unselected prompt. The style hooks are `class`, `axis-class`, `text-class`, `button-class`, `selected-class` and `detail-class`. Keep geometry changes in the spec so the controls stay aligned with the plot.
