# TailNative examples

Run the commands from the repository root with Go 1.25 or later. Start with [Hello](01-hello/) to see how a template binds to Go, or open [Gallery](15-gallery/) to try all 38 widgets.

```sh
go run ./examples/01-hello
```

## Desktop

Each numbered directory is a standalone app. For example, run `go run ./examples/06-inventory` to try the data table. Examples 05–15 use Chinese labels. On Linux, install GTK 3 and a font with Chinese glyphs.

| Example | What to try |
| --- | --- |
| [01 · Hello](01-hello/) | Enter a name and press Return. Compare [ui.html](01-hello/ui.html) with [main.go](01-hello/main.go). |
| [02 · ImageKit](02-imagekit/) | Pick a folder of PNGs and resize them in a batch. |
| [03 · System Pulse](03-sysmon/) | Pause and resume updates from a Go goroutine. |
| [04 · Menubar](04-menubar/) | Open a status bar popover on macOS. |
| [05 · Triage](05-triage/) | Preview a batch of tasks, apply it and undo it. The GUI and CLI share [Go actions](../docs/actions.md). |
| [06 · Inventory](06-inventory/) | Sort 10,000 products, select rows across pages and validate edits. |
| [07 · Workbench](07-workbench/) | Search a document tree and edit local files in tabs. |
| [08 · Inbox](08-inbox/) | Open a context menu, confirm an archive operation and undo it from a toast. |
| [09 · Planner](09-planner/) | Choose a date, search for a room and select attendees. |
| [10 · Folio](10-folio/) | Filter 100,000 journal issues and scroll a virtual list. |
| [11 · Proof](11-proof/) | Resize a split pane while editing a magazine cover. |
| [12 · Queue](12-queue/) | Find a command and drag sessions into a new order. |
| [13 · Ink](13-ink/) | Edit Markdown and chart data alongside a live preview. |
| [14 · Flow](14-flow/) | Connect nodes and view the same workflow as a graph, diagram or chart. |
| [15 · Gallery](15-gallery/) | Search for a widget, change its state and copy the template. |

## Mobile

Follow the [mobile setup guide](../docs/mobile.md) to build [Android Hello](android-hello/), [TailNotes](android-notes/) or [iOS Hello](ios-hello/). TailNotes adds navigation, filtering and local storage to the Android example.

## Development

Edit [Hello’s template](01-hello/ui.html) while the window is open. Saving reloads the layout and preserves Go state. If the new template fails to parse, the previous layout stays visible.

```sh
go run ./examples/01-hello --watch examples/01-hello/ui.html
```

For other projects, use `app.RunFile("ui.html", state)` to watch a file or `//go:embed` to include the template in your executable.

| Task | Command |
| --- | --- |
| Check templates and event bindings | `go run ./cmd/tailnative-check` |
| Preview Hello in a browser | `go run -tags tailnative_web ./examples/01-hello` |
| Capture ImageKit on Apple silicon | `go run -tags tailnative_dev ./examples/02-imagekit --light --screenshot imagekit.png` |

See the [API reference](../docs/api.md#build-flags) for build flags and the [component guide](../docs/components.md) for custom widgets.
