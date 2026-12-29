# Ink

Ink is a local desktop editor for a short Markdown report and a seven-day chart. Open it from the TailNative repository root.

```sh
GOWORK=off CGO_ENABLED=0 go run ./examples/13-ink
```

![Markdown source, preview and weekly line chart](../../docs/screenshots/ink.png)

## Edit a report

1. Change the heading in **文稿 .md**. The preview updates while you type. Select **编辑图表数据** in the preview or **查看数据** in the summary to open **数据 .go**.
2. Change the first value from `36` to `99`. The graph, total and daily mean update together. Choose **切换柱状** to compare the seven days. Try deleting a value. The chart retains its last valid data and saving stays disabled until you repair the declaration.
3. Use **查找** to replace a value or **高亮** to inspect Go tokens. Choose **编辑** to resume typing. The two sources have independent undo histories. Switching sources keeps both drafts in memory.
4. Select **保存简报** before closing. Reopen Ink to recover both sources and the chart style. Closing the window discards unsaved changes without prompting.

![Go preview, line buttons and bar chart](../../docs/screenshots/ink-code.png)

## Data and files

The data pane accepts this single declaration, with exactly seven decimal integers from 0 through 9999. The first value represents Monday. The input limit is 16 KiB. [The parser](report.go) reads tokens without executing code. A Markdown link can navigate to `ink:article` or `ink:series`. Ink ignores external destinations.

```go
package report

var visits = []int{36, 48, 72, 51, 62, 95, 83}
```

Ink stores one JSON document with `article`, `series` and `bars` under `TailNative/Ink/report.json` in the user configuration directory. Set `INK_FILE` to a different file path to isolate a project. A missing file starts with sample content. Only an explicit save writes the project. The [local writer](../internal/localfile/) uses a lock and atomic replacement. Creating a new project requires a filesystem that supports hard links. If another editor changed the file, copy your draft before reopening. Ink leaves the external file intact.

## Reuse the components

[The template](ui.html) pairs [CodeEditor](../../docs/codeeditor.md) with [Markdown and RichText](../../docs/richtext.md) and [Canvas](../../docs/canvas.md). The document and chart have independent previews. If font metrics put the saved article over the layout limit, the source stays editable. The chart has separate native labels for its values. The desktop layout requests at least 1140 × 740 logical units.

Run `go test -count=1 ./examples/13-ink` for isolated headless tests covering editing, links, stale files, invalid input and recovery. See the [platform matrix](../../docs/api.md#cross-platform-feature-matrix) for native coverage.
