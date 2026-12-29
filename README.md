# TailNative

[![CI](https://github.com/akapril/tailnative/actions/workflows/ci.yml/badge.svg)](https://github.com/akapril/tailnative/actions/workflows/ci.yml)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux%20%7C%20Android%20%7C%20iOS-black)
![CGO](https://img.shields.io/badge/CGO-disabled%20(desktop)-10b981)
![License](https://img.shields.io/badge/license-Apache--2.0-blue)

**Build native apps in Go. Share the same actions between a desktop window, a CLI and automated tests.**

TailNative maps a focused HTML and Tailwind subset to AppKit, Win32, GTK3, Android Views and UIKit. Desktop builds use `CGO_ENABLED=0` without a WebView, JavaScript engine or Node build step.

## Explore 38 native components

Run [Gallery](examples/15-gallery/) to try the built-in widgets in one desktop window. Select **Chart** to explore ferry traffic or **NodeEditor** to rearrange a workflow. Search by English name, Chinese label or tag. View and copy the component call, then follow the [binding examples](examples/15-gallery/README.md) to connect the Go model and events.

```sh
CGO_ENABLED=0 go run ./examples/15-gallery
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/gallery-dark.png">
  <img src="docs/screenshots/gallery.png" alt="Native Gallery showing two chart series and a selectable weekday">
</picture>

See the [current platform checks and budgets](docs/release-check.md) and the [API support matrix](docs/api.md#cross-platform-feature-matrix).

## Try Triage

[Triage](examples/05-triage/) is a local task board. Start with seven in-memory tasks, select two unfinished rows and choose **批量完成**. Compare each change, confirm once, then undo the whole batch. Run without `demo` to keep a local board.

```sh
CGO_ENABLED=0 go run ./examples/05-triage demo
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/triage-dark.png">
  <img src="docs/screenshots/triage-light.png" alt="Triage showing seven tasks, filters, progress and the editor on macOS">
</picture>

The CLI can preview a JSON plan and reject a saved review if the board or proposed result has changed. The window, CLI and [headless tests](examples/05-triage/ui_test.go) all use the [same Go actions](examples/05-triage/model.go). See the [review screen](docs/screenshots/triage-review.png), [CLI walkthrough](examples/05-triage/README.md) and [API examples](docs/actions.md).

## Build a workflow with four linked views

[Flow](examples/14-flow/) opens a publishing workflow. Move a card using its handle or select it and click **空位**. Select **文稿编辑**, choose **编辑下游连线** and then **插画绘制**. See the new dependency in the automatic diagram and compare the counts in **连接统计**. Choose **保存流程** to keep the result.

```sh
CGO_ENABLED=0 go run ./examples/14-flow
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/flow-diagram.png">
  <img src="docs/screenshots/flow.png" alt="Flow with six native editing cards and seven arrows connecting a publishing workflow">
</picture>

[NodeEditor](docs/nodeeditor.md) keeps the manual positions. [Graph and Diagram](docs/graph.md) lay out the same network by relationship or dependency. [Chart](docs/chart.md) compares inbound and outbound connections. See the [relationship view](docs/screenshots/flow-graph.png) and [grouped bars](docs/screenshots/flow-chart.png).

## Edit a report and chart

[Ink](examples/13-ink/) shows a [Markdown preview and a RichText summary](docs/richtext.md) next to a [native editor](docs/codeeditor.md). Change the heading, follow **编辑图表数据**, then change `36` to `99`. The [Canvas](docs/canvas.md) chart and daily mean update as you type. Switch to **高亮** for the Go token preview. Choose **保存简报** before closing to keep the report.

```sh
CGO_ENABLED=0 go run ./examples/13-ink
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/ink-code.png">
  <img src="docs/screenshots/ink.png" alt="Ink on macOS with a Markdown report, live preview and a chart of daily visits">
</picture>

## Rearrange a conference schedule

[Queue](examples/12-queue/) lets you [drag sessions](docs/dragdrop.md) between a waiting area and a live schedule. Open the [command palette](docs/commands.md) with Cmd+K on macOS or Ctrl+K on Windows and Linux. Search for **demo**, press Enter and drag the new session to the top. The start times update as you reorder the day. Choose **保存排程** before closing.

```sh
CGO_ENABLED=0 go run ./examples/12-queue
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/queue-commands.png">
  <img src="docs/screenshots/queue.png" alt="Queue showing scheduled talks, times and a waiting area on macOS">
</picture>

## Edit a magazine cover

[Proof](examples/11-proof/) combines [AppShell and Toolbar](docs/shell.md), [Sidebar and Breadcrumb](docs/sidebar.md) and a draggable [SplitPane](docs/splitpane.md). Edit a headline, switch to another cover and return to the first draft. Choose **保存全部** to save all nine drafts and the layout locally.

```sh
CGO_ENABLED=0 go run ./examples/11-proof
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/proof-dark.png">
  <img src="docs/screenshots/proof.png" alt="Proof with a magazine editor on the left and the live cover on the right">
</picture>

## Browse 100,000 journal issues

[Folio](examples/10-folio/) combines [TreeSelect and Cascader](docs/hierarchy.md), [Pagination](docs/pagination.md) and a [VirtualList](docs/virtuallist.md). Filter a synthetic catalog by subject and city, jump to page 400 and save the last issue to a local reading list. The list builds 10 rows on the first frame and at most 13 while scrolling.

```sh
CGO_ENABLED=0 go run ./examples/10-folio
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/folio-area.png">
  <img src="docs/screenshots/folio.png" alt="Folio journal catalog and selected issue">
</picture>

## Explore 10,000 products

[Inventory](examples/06-inventory/) pairs a [sortable data table](docs/datatable.md) with a [validated form](docs/form.md). Select rows across pages, sort by stock and edit a product by ID. The table formats only ten rows at a time. Set the reserved quantity above the stock level to see [inline errors](docs/screenshots/inventory-validation.png). All changes stay in memory.

```sh
CGO_ENABLED=0 go run ./examples/06-inventory
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/inventory-dark.png">
  <img src="docs/screenshots/inventory-light.png" alt="An inventory table and product editor on macOS">
</picture>

## Browse and edit local documents

[Workbench](examples/07-workbench/) combines a [searchable tree and tab strip](docs/navigation.md). Search titles, edit several drafts, then [save or discard each one](docs/screenshots/workbench-drafts.png). Changes are written to local UTF-8 files on explicit save. Save drafts before quitting the app.

```sh
CGO_ENABLED=0 go run ./examples/07-workbench
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/workbench-dark.png">
  <img src="docs/screenshots/workbench-light.png" alt="Workbench showing a document tree, open tabs and the active editor">
</picture>

## Try the inbox

[Inbox](examples/08-inbox/) demonstrates [Dialog, Toast, Popover and ContextMenu](docs/overlays.md) with five offline messages. Right-click a title or use **更多**, choose **归档…** and confirm. Use **撤销** within six seconds to restore the message.

```sh
CGO_ENABLED=0 go run ./examples/08-inbox
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/inbox-menu.png">
  <img src="docs/screenshots/inbox-dialog.png" alt="Archiving a selected letter in the Inbox desktop app">
</picture>

## Plan a workshop

[Planner](examples/09-planner/) combines a [DatePicker](docs/datepicker.md) with [ComboBox, AutoComplete and MultiSelect](docs/choice.md). Search for a room with `south`, accept a suggested topic or type your own, and choose up to three people. Save one local plan and reopen it in the same app.

```sh
CGO_ENABLED=0 go run ./examples/09-planner
```

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="docs/screenshots/planner-people.png">
  <img src="docs/screenshots/planner-calendar.png" alt="Choosing a workshop date in Planner with the live preview on the right">
</picture>

## Reuse native components

[Triage](examples/05-triage/ui.html) uses five optional widgets for search, paging, field labels, badges and empty states. Supply a [Go component library](docs/components.md) to the app to add your own tags, attributes and slots. Definitions expand into ordinary templates when loaded. A state update only needs the usual render pass.

```go
app := tailnative.New("Inbox", 480, 360).TemplateCompiler(widgets.All().Compile)
```

Run `go test ./component -run ExampleLibrary -v` for a working custom component and `go run ./cmd/tailnative-check` to check the application examples.

## Other examples

![TailNative vs WKWebView Benchmark](docs/screenshots/benchmark.svg)

| Menubar Pulse (Dark, Vibrancy) | System Pulse (Dark) | ImageKit (Light) | Hello (Dark) |
| :---: | :---: | :---: | :---: |
| ![Menubar Dark](docs/screenshots/menubar-dark.png) | ![System Pulse Dark](docs/screenshots/sysmon-dark.png) | ![ImageKit Light](docs/screenshots/imagekit-light.png) | ![Hello Dark](docs/screenshots/hello-dark.png) |

## Historical TailNative and WKWebView benchmark on Apple M4

These measurements describe the earlier benchmark builds. The [current local measurements](docs/release-check.md) compare Hello with the preceding source revision and include Gallery.

Measured on macOS 15.8.3 (`darwin/arm64`), Go 1.27.5, `CGO_ENABLED=0 go build -trimpath -ldflags="-s -w"`. `otool -L` confirms TailNative binaries link only `libSystem.B.dylib` and `libresolv.9.dylib`.

| App | Binary | Warm Launch (P50 / P95) | Total `phys_footprint` (Activity Monitor) | Total `ps` RSS (incl. shared libs) | Helper Procs |
| --- | ---: | ---: | ---: | ---: | ---: |
| `01-hello` | **2.66 MB** | **119.9 ms** / 128.1 ms | **17.0 MiB** | **58.3 MiB** | **0** |
| `02-imagekit` | **2.92 MB** | **120.8 ms** / 141.2 ms | **19.0 MiB** | **66.0 MiB** | **0** |
| `03-sysmon` | **2.68 MB** | **122.1 ms** / 130.6 ms | **19.4 MiB** | **57.1 MiB** | **0** |
| `04-menubar` *(popover + vibrancy)* | **2.68 MB** | **114.7 ms** / 174.9 ms | **17.1 MiB** | **52.7 MiB** | **0** |
| `wkwebview_baseline` *(same Hello card)* | 2.18 MB | 240.6 ms / 289.4 ms | **55.5 MiB** *(21.0 + 34.5 helpers)* | **103.4 MiB** | **4** |

- **3.3× lower Activity Monitor memory** (`17.0 MiB` vs `55.5 MiB`)
- **2.0× faster warm launch P50** (`119.9 ms` vs `240.6 ms`)
- **0 background helper processes** vs **4 WebKit XPC services**

> **Methodology note:** macOS Activity Monitor displays `phys_footprint` (private dirty memory), not `ps` RSS (which includes read-only shared dyld/AppKit framework pages). `bench/compare.py` discovers WebKit XPC helpers via `launchctl print pid/<pid>` and sums both metrics across the full process group. Raw output lives in [`bench/results.json`](bench/results.json).
>
> `wkwebview_baseline` has a slightly smaller binary (`2.18 MB`) because it delegates HTML/CSS parsing and layout to system WebKit instead of embedding TailNative's parser/layout engine.

Reproduce:

```sh
export GOWORK=off CGO_ENABLED=0
go build -trimpath -ldflags="-s -w" -o dist/hello ./examples/01-hello
go build -trimpath -ldflags="-s -w" -o dist/imagekit ./examples/02-imagekit
go build -trimpath -ldflags="-s -w" -o dist/sysmon ./examples/03-sysmon
go build -trimpath -ldflags="-s -w" -o dist/menubar ./examples/04-menubar
go build -trimpath -ldflags="-s -w" -o dist/wkwebview_baseline ./bench/wkwebview_baseline
python3 -B bench/compare.py dist/hello dist/imagekit dist/sysmon dist/menubar dist/wkwebview_baseline
```

## Quick Start

```sh
CGO_ENABLED=0 go run ./examples/01-hello
CGO_ENABLED=0 go run ./examples/02-imagekit
CGO_ENABLED=0 go run ./examples/03-sysmon --dark
CGO_ENABLED=0 go run ./examples/04-menubar
```

### Live Hot Reload (`--watch` + `//go:embed`)

Keep your UI in a standalone `ui.html` file, embed it for single-binary production builds, and pass `--watch` during development to hot-reload the native AppKit window on every save (without losing Go state or restarting the app):

```sh
CGO_ENABLED=0 go run ./examples/01-hello --watch examples/01-hello/ui.html
```

Or load and watch directly in code with `app.RunFile("ui.html", state)`. Broken saves log `[tailnative] reload error` to stderr and keep the last valid native UI on screen.

To enable `--screenshot <path>` (excluded from production builds to keep binaries small):

```sh
CGO_ENABLED=0 go run -tags tailnative_dev ./examples/02-imagekit --light --screenshot out.png
```

To run the optional zero-dependency offline browser backend (`net/http` + SSE, useful on Linux/Windows or mobile previews; adds 0 bytes to default macOS builds):

```sh
CGO_ENABLED=0 go run -tags tailnative_web ./examples/01-hello
# Optional custom listen address: TAILNATIVE_ADDR=0.0.0.0:8080
```

## Example

```go
// ui.html lives right next to main.go (see examples/01-hello/ui.html)
//go:embed ui.html
var ui string

app := tailnative.New("TailNative Hello", 480, 220)
app.On("setName", func(e tailnative.Event) { s.Name = e.Value })
app.On("greet", func(tailnative.Event) { s.Greeting = "Hello, " + s.Name + "!" })
app.Run(ui, s)
```

## Historical platform measurements for v0.3.0

The following table records the v0.3.0 binaries. Refer to the [current verification record](docs/release-check.md) for the unreleased changes.

| Platform | Backend | CGO | Artifact Size (`01-hello`) | Measured Memory / Launch | Verification |
| --- | --- | :---: | ---: | --- | --- |
| **macOS** (`darwin/arm64`) | AppKit via `purego` | `0` | **2.66 MB** | **17.0 MiB** `phys_footprint`, **119.9 ms** warm P50 | Apple M4 hardware + CI |
| **Windows** (`amd64` / `arm64`) | Win32 + GDI+ via `syscall` | `0` | **2.1 MB** / **2.0 MB** | **14.9–15.7 MiB** WS (`14.2–14.9 MiB` private) | Real Windows host + CI |
| **Linux** (`amd64` / `arm64`) | GTK3 via `purego.Dlopen` | `0` | **2.1 MB** / **2.1 MB** | GTK3 native widgets | `xvfb-run` + race CI |
| **Android** (`arm64-v8a`) | Native `View` (`mobile/android`) + JNI | `1` (NDK) | **2.2 MB** APK | **150–166 ms** cold launch, **67.7 MB** PSS, **0** WebViews | Pixel 6a (Android 16) + CI |
| **iOS** (`arm64`) | UIKit via `purego/objc` | `1` | **2.6 MB** `.app` | Native UIKit, **0** WebViews | iPhone 13 (wireless install) |

Optional offline browser preview backend (`-tags tailnative_web`, `net/http` + SSE) is also available and adds 0 bytes to default desktop builds.

## Framework features

- **Tags:** `div`, `section`, `h1`–`h3`, `p`, `span`, `label`, `input` (`type="password"`, `placeholder`), `textarea`, `button`, `checkbox`, `toggle` (`NSSwitch`), `select` (`NSPopUpButton`), `progress`, `canvas`, `img` (local files or `sf:<symbol>` SF Symbols)
- **Tailwind subset:** `flex`, `flex-row`, `flex-col`, `flex-1`, `grid`, `grid-cols-*`, `gap-*`, `p/px/py/pt/pr/pb/pl-*`, `w/h/min-w/min-h/max-w-*`, `w-full`, `h-full`, `items-*`, `justify-*`, `overflow-y-auto`, `bg-*`, `text-*`, `border`, `border-*`, `rounded-*`, `shadow-sm/md`, `backdrop-blur`, `font-normal/medium/semibold/bold`, `font-mono`, `truncate`, `opacity-*`, `hidden`, `dark:*`
- **Zero-bloat template engine:** lightweight built-in `{{.Field}}`, `{{if [not] .Cond}}...{{else if ...}}...{{else}}...{{end}}`, `{{if eq/ne .A .B}}`, and `{{range .Slice}}...{{end}}` with automatic XML escaping (no `html/template`, `net/url`, or `encoding/json`)
- **Native integration:** menubar status-bar popovers (`app.Menubar(icon, title)` + `app.SetMenubarTitle`), frosted-glass vibrancy (`app.Vibrancy(true)` via `NSVisualEffectView`), live window resize re-layout (`MinSize` / `Resize` / `SetTitle`), secondary windows (`app.OpenWindow`), automatic dark mode (`effectiveAppearance`), Tailwind-styled primary buttons via `CALayer`, scrollable `NSTextView` `textarea`, styled & auto-virtualized `overflow-y-auto` containers, native menu declarations (`app.Menu`), file drag-and-drop (`app.OnDrop`), system clipboard (`CopyText` / `PasteText`), native dialogs (`Alert` / `Confirm`), native `⌘Q / ⌘C / ⌘V / ⌘X / ⌘A` menu, window shortcuts (`app.OnKey` / `app.OnKeyWhen`), permissionless global hotkeys (`app.OnGlobalKey` via Carbon), `NSOpenPanel` / `NSSavePanel` (`app.PickFolder` / `app.PickFile` / `app.SaveFile`), race-free `app.Dispatch(fn)` for background goroutines, in-place view patching

## Scope

The supported tags and styles target native forms, productivity tools and local dashboards. Arbitrary HTML, grid spanning, CSS keyframes, pseudo-elements and JavaScript remain out of scope.

## Roadmap

**Done**
- Pure Go (`CGO_ENABLED=0`) desktop backends: **macOS AppKit**, **Windows Win32 + GDI+** (owner-drawn buttons/badges/progress bars, DWM dark mode, GDI+ local images, CRLF multiline `textarea`, focus/caret preservation), and **Linux GTK3** (`key-press-event`, `drag-data-received`, `size-allocate`, focus/cursor preservation, progress CSS, `GtkEventBox` clicks)
- Reusable **Android `mobile/android/TailNativeView.java`** SDK + compact **`mobile` JSON tree protocol** (`Spinner`, multiline `EditText`, `LruCache` `ImageView`, tinted `ProgressBar`/`Switch`, `ScrollView` virtualization >24 rows, `RippleDrawable`, `setInsets` guard, focus retention)
- **iOS UIKit** driver (`driver_ios.go`, compiles with `iPhoneOS18.5.sdk`)
- Focused HTML + Tailwind subset with live dark mode, `grid-cols-*`, menubar popovers, and `NSVisualEffectView` vibrancy
- Race-free `app.Dispatch`, `//go:embed ui.html` support, `--watch` / `app.RunFile` live hot reload, and `eq`/`ne`/`else if` templates
- `SaveFile`, `OnKey`/`OnKeyWhen`, `OnGlobalKey` (Carbon on macOS), `OnDrop`, native `app.Menu`, clipboard & native dialogs, secondary windows (`OpenWindow`), viewport-virtualized `overflow-y-auto` lists, and `.app` bundler (`cmd/tailnative-bundle`)
- 4-platform GitHub Actions CI (`macos`, `linux`, `windows`, `android`) and tag-triggered cross-platform Release workflow

**Next (driven by real issues & use cases)**
- Verify the native Triage workflow on Windows and test keyboard navigation across all desktop hosts.
- Verify focus order and screen-reader announcements in the existing form, table and overlay workflows.
- Connect Android text measurement to Go layout and test keyed list recycling across hosts.

**Non-goals**
- Full browser CSS/DOM parity or JavaScript runtime
- A custom GPU control toolkit. Canvas delegates drawing to system APIs.

## Documentation

- [Gallery](examples/15-gallery/) and [local checks for v0.4.0](docs/release-check.md)
- [Using and sharing components](docs/components.md)
- [Reversible actions and headless tests](docs/actions.md)
- [Triage desktop and CLI guide](examples/05-triage/)
- [API & Feature Matrix](docs/api.md) — Go API, HTML tags, template syntax, Tailwind subset, and per-OS support.
- [Mobile Guide (Android & iOS)](docs/mobile.md) — `mobile` JSON tree protocol, reusable `TailNativeView.java` SDK, and iOS `c-archive` build notes.
- [Roadmap](docs/roadmap.md) — P0–P4 evolution plan and non-goals.
- [Engineering Rules](AGENTS.md) — Size budgets, multi-platform rules, and DoD.
- [Changelog](CHANGELOG.md) — Unreleased changes and release history.

## Development

```sh
export GOWORK=off CGO_ENABLED=0
go test -v ./...
go vet ./...
```

## License

[Apache-2.0](LICENSE)
