# RichText and Markdown

Use [RichText](../richtext/layout.go) for documents assembled from Go values and [Markdown](../markdown/parse.go) for notes supplied as plain text. Both produce a `richtext.View` of measured lines. The [widgets](../widgets/richtext.go) use native labels and link buttons. [Ink](../examples/13-ink/) puts a preview beside the source editor.

## Run a field notebook

Save this file as `main.go` in a directory inside the module. Run `go run .`, then choose **Species index**. The handler recognizes an application-owned destination and updates the last line. It never opens a browser.

```go
package main

import (
    "log"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/markdown"
    "github.com/akapril/tailnative/richtext"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    lib := component.Library{widgets.RichText(), widgets.Markdown()}
    app := tn.New("Field notebook", 580, 474).TemplateCompiler(lib.Compile)
    intro := []richtext.Block{{Runs: []richtext.Run{
        {Text: "FIELD NOTES", Bold: true},
        {Text: "  /  East marsh", Emphasis: true},
    }}}
    const source = "# Dawn survey\n\n" +
        "We counted **four herons** along the *northern shore*. " +
        "At low tide, the birds moved toward the far reed bed.\n\n" +
        "> 水位下降时，沿着芦苇荡寻找白鹭。\n\n" +
        "- Record the time in `UTC`\n" +
        "- Check the [Species index](index)\n\n" +
        "~~~\n  herons = 4\n  egrets = 9\n~~~"
    data := struct {
        Rich, Markdown richtext.View
        Status string
    }{Status: "Choose a reference to see its details."}
    layout := func() {
        const width = 508
        rich, err := richtext.Layout(intro, width)
        if err != nil { log.Fatal(err) }
        note, err := markdown.Layout(source, width)
        if err != nil { log.Fatal(err) }
        data.Rich, data.Markdown = rich, note
    }
    layout()
    app.Dispatch(layout)
    app.On("reference", func(e tn.Event) {
        if e.Value == "index" {
            data.Status = "Species index   /   Herons and egrets belong to the same family."
        }
    })
    const ui = `<div class="p-6 gap-3 bg-white dark:bg-slate-900">
      <div class="flex-1 overflow-y-auto gap-3">
        <ui-rich-text id="intro"/>
        <ui-markdown id="doc" on:link="reference"/>
      </div>
      <span id="status" class="h-6 text-sm text-slate-500 dark:text-slate-300">{{.Status}}</span>
    </div>`
    if err := app.Run(ui, &data); err != nil { log.Fatal(err) }
}
```

## Prepare a view

- `richtext.Layout(blocks, width)` measures literal `Run.Text` with `Bold`, `Emphasis`, `Code` and optional `Link`. Emphasis uses a contrasting color and weight. `Paragraph` is the default block kind. Use `Heading` with `Level` from 1 to 6, `Quote`, `CodeBlock`, `ListItem` with an optional `Marker`, or `Rule`.
- For an application-owned local picture, add a separate `richtext.Block{Kind: richtext.Image, Src: "assets/map.png", Height: 160}`. The widget uses the document width. Zero height defaults to 160 logical units. Choose a trusted file appropriate for the host. URL schemes and network path prefixes are rejected. The caller controls access to local files.
- `markdown.Layout(text, width)` parses and measures together. For multiple widths, call `markdown.Parse(text)` once and reuse the returned blocks with `richtext.Layout`. Keep the previous view on any error.
- Use the available content width after padding and scrollbars, from 96 to 4096 logical units. Wrapping uses [MeasureText](../measure.go) and favors spaces and East Asian character boundaries. Long tokens can split across lines. Common combining marks, paired flags and joined emoji stay together. A single cluster wider than the line can clip. The algorithm covers a subset of Unicode line breaking.
- The example prepares an initial view before startup and requests another measurement on the UI thread after native fonts become available. Recompute on the UI thread after a text, width or font change. The view owns its width and height. Put long documents in a separate `overflow-y-auto` container.
- Use `widgets.RichText()` and `widgets.Markdown()` independently or together. The default data paths are `.Rich` and `.Markdown`. Override `data` to bind a different field. Optional color overrides include `text-class`, `bold-class`, `emphasis-class`, `link-class`, `marker-class`, `quote-class`, `code-class`, `pre-class`, `pre-text-class` and `rule-class`. Keep the measured font sizes, line heights and spacing.

## Markdown subset and data boundaries

Use hash headings, blank-line paragraphs, flat bullet or numbered lists, single-line block quotes, rules, fenced code blocks and plain links. A single newline joins prose with a space. Two trailing spaces force a line break. Single and double asterisks or underscores mark emphasis and bold. Single backticks mark inline code. Indentation in fenced code is retained with four spaces per tab. Use simple spans. Nested formatting, tables, reference links, syntax coloring and editable rich text are outside the subset.

Supply source through the model. Keep the template and event names under application control. HTML tags and template expressions in source remain literal data. Markdown image references display only their alt text. No URL or file is fetched from a Markdown document. A link button sends its opaque target in `Event.Value` through `on:link`. Omitting the callback disables link buttons. Validate that target against application-owned destinations before acting. The first button in a widget named `doc` has ID `doc-link-1`. Wrapped portions have distinct control IDs and share one target. Use the target for persistent state.

Documents accept up to 64 KiB of UTF-8 source and 64 KiB of block data, 512 blocks, 2,048 runs, 1,024 laid-out lines and 4,096 text fragments. Link targets accept up to 2,048 bytes. Split larger documents into sections. The renderer mounts visible document structure as ordinary controls. For large collections, paginate the source before rendering.
