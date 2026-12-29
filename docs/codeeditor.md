# Code editor

`widgets.CodeEditor()` binds a `codeeditor.View` to a native multiline text field and a separate, read-only preview. The editor keeps its source and history in Go. It has no JavaScript dependency. Previewing a Go document scans tokens locally and never runs the source.

## Run a document

Save this program as `main.go` inside a Go module that depends on TailNative. Run `go run .` and type in the editor. Choose **Find**, enter `total`, enter `count` in the second field and choose **All**. **Undo** reverses the group in one step. Type `4` in **Line** and press Return to inspect that line.

```go
package main

import (
    "log"
    "strconv"

    tn "github.com/akapril/tailnative"
    "github.com/akapril/tailnative/codeeditor"
    "github.com/akapril/tailnative/component"
    "github.com/akapril/tailnative/widgets"
)

func main() {
    doc := codeeditor.New("package main\n\n// Sum two readings.\nfunc main() {\n\ttotal := 99 + 48\n\tprintln(total)\n}\n")
    state := struct{ Editor codeeditor.View }{doc.View()}
    lib := component.Library{widgets.CodeEditor()}
    app := tn.New("Source", 660, 530).MinSize(540, 480).TemplateCompiler(lib.Compile)
    update := func() { state.Editor = doc.View(); app.Update() }
    app.On("edit", func(e tn.Event) { doc.Input(e.Value); update() })
    app.On("query", func(e tn.Event) { doc.SetQuery(e.Value); update() })
    app.On("replacement", func(e tn.Event) { doc.SetReplacement(e.Value); update() })
    app.On("command", func(e tn.Event) { doc.Action(e.Value); update() })
    app.On("jump", func(e tn.Event) {
        if n, err := strconv.Atoi(e.Value); err == nil && doc.GoTo(n) {
            update()
        }
    })
    const ui = `<div class="p-4 bg-white dark:bg-slate-950">
      <ui-code-editor id="code" data=".Editor" on:change="edit"
         on:query="query" on:replacement="replacement" on:action="command" on:line="jump"
         undo-label="Undo" redo-label="Redo" indent-label="→" outdent-label="←"
         duplicate-label="Copy +" delete-label="Del" search-label="Find" preview-label="Read"
         edit-label="Edit" query-label="Find" replacement-label="Replace with"
         replace-label="One" replace-all-label="All" line-label="Line"
         lines-label="lines" chars-label="chars"/>
    </div>`
    if err := app.Run(ui, &state); err != nil { log.Fatal(err) }
}
```

For a file-backed example, run `go run ./examples/13-ink` in this repository. It keeps the report and the chart source in separate editors. To switch documents, give the parent container a different `key` per document.

## Integration

Give the component at least 500 × 440 logical points. Its default `class` is `flex-1 flex-col gap-2`. Use a wider parent for longer translations. The label attributes in the example replace the default Chinese labels. Set `editor-class`, `button-class`, `active-class`, `field-class`, `label-class`, `preview-class` and `line-class` to match the surrounding application. Preview colors use `plain-class`, `keyword-class`, `literal-class`, `comment-class` and `match-class`.

| Event | Meaning | Handler |
| --- | --- | --- |
| `on:change` | Full native text value | `doc.Input(e.Value)` |
| `on:query` | Literal search term | `doc.SetQuery(e.Value)` |
| `on:replacement` | Replacement text, including an empty deletion | `doc.SetReplacement(e.Value)` |
| `on:action` | Toolbar, search and page commands | `doc.Action(e.Value)` |
| `on:line` | Submitted line number or clicked preview line number | Parse the integer and call `doc.GoTo(n)` |

Rebuild `doc.View()` after an edit. An explicit `app.Update()` refreshes status and search results on drivers that let the native field handle typing until the next repaint. Store `doc.Text()` to save the full document. The host manages persistence and routes events on one UI thread.

With `id="code"`, the source field is `code-input`, the query and replacement fields are `code-query` and `code-replacement`, the jump field is `code-line` and a line number button is `code-row-4`. Buttons use the component ID followed by the action name, for example `code-replace-all`.

## Commands and boundaries

| Command | Behavior |
| --- | --- |
| `preview` | Switch between the source field and the numbered preview. |
| `page-prev`, `page-next` | Open the adjacent 12-line page at its first line. |
| `search` | Show or hide the search controls. A matching query opens the preview at its first result. |
| `prev`, `next` | Select the preceding or following case-sensitive, non-overlapping match with wraparound. |
| `replace`, `replace-all` | Replace the current match or every match. Growing replacements are limited to an 8 MiB result. |
| `indent`, `outdent` | Add one tab or remove one leading tab or up to four spaces on the active line. |
| `duplicate`, `delete` | Duplicate or remove the active line. |
| `undo`, `redo` | Restore text and the recorded edit position. A new edit clears redo. |

- `View.Line` and `Column` use one-based positions. Columns and `Characters` count Unicode code points, including a single position per tab. The model infers the last edit from changed text. Moving the native caret alone sends no event. Use a preview line number or **Line** to target an exact line before a line command. Jumping locates the preview and leaves native caret placement to the OS.
- `View.Match` is one-based with zero for no current match. `Matches` counts all hits. A single replace requires a current match. An out-of-range line or unavailable action returns `false`.
- The default language is `"go"`. Use `doc.SetLanguage("text")` for plain text and `doc.SetLanguage("go")` to restore Go colors. Preview tabs occupy four spaces and long lines use an ellipsis. Search can reveal a match beyond the visible prefix. The editable text remains complete.
- Input normalizes CRLF and CR to LF. Invalid UTF-8 and XML-incompatible control characters become U+FFFD. This editor targets small source documents. Each history stack holds up to 48 full snapshots with an 8 MiB budget and always keeps its latest snapshot. A native change event creates one history entry. Programmatic changes can recreate the native text field and reset its selection.
