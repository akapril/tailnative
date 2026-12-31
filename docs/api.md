# TailNative API & Feature Matrix

Concise reference for `github.com/akapril/tailnative` (working tree).

## App Lifecycle & Window Control

| Method | Purpose |
| --- | --- |
| `New(title string, width, height float64) *App` | Create main window (`darkMode: "auto"`). |
| `TemplateCompiler(fn func(string) (string, error)) *App` | Expand source at load time in main and secondary windows, live reload and headless tests. [Component guide](components.md) |
| `Headless(tpl string, data any, dark bool) (*Headless, error)` | Render a detached app for synchronous template, layout and event tests. |
| `Run(tpl string, data any) error` | Own the desktop event loop or attach to the [mobile host](mobile.md#one-go-main-on-five-platforms) and return. |
| `RunFile(path string, data any) error` | Load and live-watch template file on disk. |
| `Watch(path string) *App` | Enable live hot reload from `path` (CLI equivalent: `--watch <path>`). |
| `MinSize(width, height float64) *App` | Set minimum window content size (points). |
| `SetTitle(title string)` | Update main window title bar text. |
| `Resize(width, height float64)` | Resize main window content area (points). |
| `OpenWindow(title string, w, h float64, tpl string, data any) *Window` | Open a secondary native window sharing `App` event handlers. |
| `Window.Update()` / `Close()` / `SetTitle(title)` | Thread-safe secondary window control. |
| `Update()` | Schedule a thread-safe re-render on the UI thread. |
| `Dispatch(fn func())` | Run `fn` on the UI thread and re-render (safe from goroutines). |
| `OnPause` / `OnResume` / `OnThemeChange` / `OnSaveState` / `OnRestoreState` | Unified lifecycle & state persistence hooks (`Trigger*` / `SaveState` / `RestoreState` for host shells). |
| `Quit()` | Close the desktop loop or finish the Android Activity. No effect on iOS. |

### AppKit startup

Run `App.Run` on the macOS startup thread. If the program reads files or performs other blocking work first, use `runtime.LockOSThread()` in the executable's macOS `init` function, as in [Triage](../examples/05-triage/launch_darwin.go). Keeping this choice in the executable lets libraries and headless tests manage their own threads.

### Gallery

Run `go run ./examples/15-gallery` to explore the [38 widget definitions](components.md) and inspect their template calls. Use `GALLERY_WIDGET=ui-data-table` to choose a starting example. The [Gallery guide](../examples/15-gallery/) maps each group to its Go state and event handlers.

### Charts and node diagrams

All four widgets combine a [canvas](canvas.md) with native controls. [Flow](../examples/14-flow/) uses the same graph for manual positions, two automatic layouts and live counts.

| API | Result |
| --- | --- |
| [`chart.Layout(spec)`](chart.md) | A `chart.View` for grouped bars or lines. Use `Selected: -1` to start without a selection. |
| [`graph.Layout(network, width, height, selected)`](graph.md) | A `graph.View` with routed edges and native node buttons. `network.Path(from, to)` returns a shortest directed path. |
| [`diagram.Layout(network, width, height, selected)`](graph.md) | A dependency layout in a `graph.View`. Cycles return `diagram.ErrCycle`. |
| [`nodeeditor.New(document, columns, rows)`](nodeeditor.md) | A grid editor with node and edge operations, drag and drop, undo, redo and independent snapshots. |

### Documents, editing and drawing

Register the definitions individually with `component.Library` or use `widgets.All()`. [Ink](../examples/13-ink/) combines the four widgets in one local report.

| API | Result |
| --- | --- |
| [`richtext.Layout(blocks, width)`](richtext.md) | A measured, read-only `richtext.View` for `ui-rich-text`. |
| [`markdown.Parse(source)` and `markdown.Layout(source, width)`](richtext.md) | Blocks or a measured view for `ui-markdown`. A link emits its target through `on:link`. |
| [`codeeditor.New(source)`](codeeditor.md) | An editor with `Input`, `Action`, `GoTo`, `Text` and `View`. A separate read-only page highlights Go tokens. |
| [`canvas.Scene.Encode()`](canvas.md) | The validated drawing for a canvas value. `canvas.Decode` checks the whole frame. |

### Commands and local drag and drop

[CommandPalette and ShortcutManager](commands.md) use command IDs. Bind `commandpalette.Palette.View()` to the panel and register `shortcut.Manager.Bind` once before `App.Run`. Use named scopes to suspend board shortcuts while a panel is open. `Mod+K` maps to Cmd+K on macOS and Ctrl+K on Windows and Linux. Desktop command inputs request focus on creation. The editor handles arrow keys, Return and Escape through its own input bindings.

[DragDrop and SortableList](dragdrop.md) use dedicated handles and matching `on:drop` handler names. `dragdrop.Decode(e.Value)` reads the source and destination. Use `on:dragover` for optional feedback and `Headless.Drop(sourceID, targetID)` to test a release. Use visible controls in the main window outside scroll containers. System file drops continue to use `App.OnDrop`.

### Window layout and navigation

[AppShell](shell.md) arranges a flexible main area, header, sidebar, footer and overlays. Bind [Sidebar and Breadcrumb](sidebar.md) to one `sidebar.View` and pass destination IDs to `Model.Select`. [Toolbar](shell.md) sends action IDs to `Bar.Invoke`. Refresh the view after changing either model.

[SplitPane](splitpane.md) uses `on:drag` on the divider. Pass `Event.Value` to `Pane.Action` as an absolute decimal position in logical units from the left or top edge. Update the bound snapshot. For a split with `id="work"`, use `Headless.Send("work-divider", "drag", Event{Value: "320"})`. Use the main window for dragging. Provide step buttons and keep draft data in Go because collapsing a pane removes its controls.

### Large lists and hierarchical filters

[VirtualList](virtuallist.md) uses fixed row and viewport heights. Bind `on:scroll` on `ui-virtual-list` or a vertical scroll container. The handler receives the nonnegative vertical offset in logical units as a decimal string in `Event.Value`. Pass it to `list.Scroll` and update the bound view. Use `Headless.Send(id, "scroll", Event{Value: "480"})` for a simulated offset.

[TreeSelect and Cascader](hierarchy.md) accept `treeview.Node` values. `Tree.Path(id)` returns a copy of the path from root to node. [Pagination](pagination.md) returns a half-open range and a bounded strip of page buttons. [Folio](../examples/10-folio/) combines all four widgets.

### Date and choice fields

[DatePicker](datepicker.md) stores a single ISO date. [ComboBox, AutoComplete and MultiSelect](choice.md) use a shared `choice.Model` with different selection policies. Use stable option IDs, give each picker its own model and bind `View()` to its template. [Planner](../examples/09-planner/) shows how to keep one panel open at a time and validate the committed values.

Nested pickers use [anchored popovers](overlays.md#panel-placement) with `portal="root"`. The panel leaves the form layout and opens above its owning dialog. On desktop, bind `on:up`, `on:down`, `on:submit` and `on:escape` directly on a single-line editor. Each event carries editor text in `Event.Value`. Window shortcuts apply outside the editor. `Headless.Send` accepts the same event names without the `on:` prefix.

### In-window panels and notifications

[Dialog, Toast, Popover and ContextMenu](overlays.md) expand to native controls. Keep these components at the root child level. Use `overlay.State` to open one panel, select an enabled action and expire a toast with `app.Dispatch`. Bind `on:contextmenu` on a button and read its `Event.Value`. Use `Headless.Send(id, "contextmenu", Event{})` to test that binding. See the [Inbox workflow](../examples/08-inbox/).

### Tree views and tabs

[TreeView and Tabs](navigation.md) are optional Go models and component definitions. `treeview.New(nodes, pageSize)` validates parent links and provides a paged view of visible rows. `tabs.New(items, limit)` tracks the active item, guards modified tabs against closing and keeps the visible strip bounded. Both use string IDs for action values. [Workbench](../examples/07-workbench/) connects the models to a local document editor.

### Data tables and forms

[`datatable.Table[T]`](datatable.md) manages a typed dataset, stable IDs, filtering, ordered pages, selection and an active row. Bind `table.View()` to `ui-data-table` and refresh the view after mutations. The widget uses native buttons and labels on the current page. Desktop apps can connect `App.OnKey` to `Move`.

[`form.Form`](form.md) keeps a draft and synchronous rules. `Set` rechecks visible errors, `Validate` reveals all errors and `Reset` establishes a new baseline. Place an input inside `ui-form-field` to show its validation message. See [Inventory](../examples/06-inventory/) for a complete editor.

### Application state and testing

The optional [`action` package](actions.md) accepts named changes, a state clone function, a persistence callback and a history limit. `Preview` runs on a draft. `Execute` validates the batch again, saves once and creates a single undo entry. An error preserves the committed state and both history stacks. The application owns the atomicity of external writes and must serialize access to the session.

Use a separate `App` for `Headless` tests. `Find` looks up a unique visible and enabled ID. `Send` resolves an event binding and renders again. `Root` exposes the last successful layout. The harness skips native controls, OS alerts, focus, input methods and hit testing. [Triage](../examples/05-triage/) shows the complete desktop flow.

### Native lifecycle delivery

Register hooks before starting the host. The first activation calls `OnResume`. Losing activation calls `OnPause`, including temporary interruptions on iOS. Switching windows inside one app should keep it active. GTK groups focus changes over 32 ms. A host suppresses repeated states and uses the initial appearance as its baseline. `OnThemeChange` runs before the next themed render. A fixed `--light` or `--dark` appearance ignores system changes.

Native hooks run on the host UI thread. Keep them short. Custom shells can call `TriggerPause`, `TriggerResume` and `TriggerThemeChange` directly. Each explicit call invokes the registered handler synchronously, so a shell forwarding the same OS event twice will deliver it twice.

`SaveState()` and `RestoreState(snapshot)` leave storage to the host. The [Android single-Activity adapter](mobile.md#activity-lifecycle) saves a small snapshot in the instance Bundle. Desktop and iOS apps choose when and where to persist their state. An interruption or process exit does not guarantee a save.

## Events, Menus & System Integration

| Method | Purpose |
| --- | --- |
| `On(name string, fn Handler) *App` | Handle `on:click`, `on:contextmenu` (buttons), `on:change`, `on:toggle`, `on:submit` and desktop input keys. |
| `OnKey(key string, fn Handler) *App` | Window keyboard shortcut (ignored when `input`/`textarea` has focus). |
| `OnKeyWhen(key string, active func() bool, fn Handler) *App` | Conditional window shortcut; unconsumed when `active()` returns `false`. |
| `OnGlobalKey(spec string, fn func()) *App` | System-wide hotkey (macOS Carbon `RegisterEventHotKey`, no Accessibility permission). |
| `OnDrop(fn func(paths []string)) *App` | Handle files/folders dropped onto the window. |
| `Menu(title string, items ...MenuItem) *App` | Add top-level native menu (`Title: ""` inserts a separator). |
| `Menubar(icon, title string) *App` / `SetMenubarTitle(title)` | macOS status bar popover (`sf:<name>` icon). |
| `Vibrancy(enabled bool) *App` | macOS `NSVisualEffectView` frosted-glass background. |
| `CopyText(text string)` / `PasteText() string` | Plain UTF-8 system clipboard. |
| `Alert(title, message string)` / `Confirm(title, message string) bool` | Native modal dialogs. |
| `PickFolder(title)` / `PickFile(title)` / `SaveFile(title, defaultName)` | Native open/save dialogs. |

## Template Syntax

Zero-dependency built-in engine (no `html/template`, `net/url`, or `encoding/json` in desktop core):

- `{{.Field}}` reads exported Go fields and compatible map keys. Values are XML-escaped for text and quoted attributes. Missing fields and nil embedded pointers yield an empty string. A second unconditional `else` is invalid.
- Conditionals: `{{if .Cond}}...{{else if .Other}}...{{else}}...{{end}}`, `{{if not .Cond}}`, `{{if eq .A .B}}`, `{{if ne .A .B}}`
- Loops: `{{range .Slice}}...{{end}}`

## HTML Tags & Attributes

| Tag | Notes |
| --- | --- |
| [`div type="stage"`](nodeeditor.md#native-placement) | Local `x` and `y` coordinates for direct children. An optional first canvas fills the background. |
| `div`, `section` | Flex/grid container; supports `overflow-y-auto`, `on:scroll` and `on:click`. |
| `h1`, `h2`, `h3`, `p`, `span`, `label` | Text & pill badges; supports `truncate`, `align`, `on:click`. |
| `input` | Single-line text; `type="password"`, `placeholder`, `value`, `disabled`, `on:change`, `on:submit`. Desktop also supports `on:up`, `on:down`, `on:escape`. |
| `textarea` | Multiline text; `value`, `placeholder`, `disabled`, `on:change`. |
| `button` | `value`, `disabled`, `on:click`, `on:contextmenu`. |
| `checkbox`, `toggle` | `checked`, `disabled`, `on:toggle` / `on:change`. |
| `select` | `options="A\|B\|C"` (or newline-separated), `value`, `disabled`, `on:change`. |
| `progress` | `progress="0..100"`; track via `bg-*`, fill via `text-*`. |
| [`canvas`](canvas.md) | Drawing leaf. Bind the C1 scene to `value` and give it a viewport. The intrinsic size is 240 × 144. |
| `img` | Local file path or `sf:<symbol>` on macOS and iOS. On iOS use the exact file path including its extension. Clearing the path or supplying a missing file clears the image. |

## Tailwind Subset

- **Layout:** `flex`, `flex-row`, `flex-col`, `flex-1`, `grid`, `grid-cols-*`, `gap-*`, `items-*`, `justify-*`, `overflow-y-auto`
- **Spacing & Sizing:** `p/px/py/pt/pr/pb/pl-*`, `w/h/min-w/min-h/max-w-*`, `w-full`, `h-full`
- **Color & Surface:** `bg-*`, `text-*`, `border`, `border-*`, `rounded-*`, `shadow-sm/md`, `backdrop-blur`, `opacity-*`, `hidden`, `dark:*`
- **Typography:** `font-normal/medium/semibold/bold`, `font-mono`, `truncate`, `text-*`

## Display scaling and safe areas

Use logical units for layout, including explicit `px` sizes. Each native host converts between its window coordinates and display pixels. A 40-unit frame keeps its logical size when the backing scale changes. The main layout starts inside the usable client area. Child positions and overlay anchors remain local to their parent.

Text preferences affect font measurement and rendering. Automatic heights can grow with text. Explicit heights, fixed list rows and canvas dimensions keep their declared size. Leave room for larger text, use `break-words` for wrapping and place long forms in a scroll container. The standalone Go `Layout` function takes the dimensions supplied by its caller.

| Host | Coordinates and usable area | Text preference |
| --- | --- | --- |
| macOS | AppKit points and content view safe area | Preferred body size relative to 13 pt, refreshed on activation and display or font notifications |
| Windows | Per-window logical units at 96 DPI, with system DPI fallback on older hosts | Accessibility text size from 100% to 225%, refreshed on settings changes |
| Linux | GTK client allocation in logical pixels, with GTK handling the backing scale | `gtk-xft-dpi` relative to 96 DPI for CSS and Pango, default 1× when unset |
| Android | dp inside the combined system bar, cutout and keyboard insets | Android converts sp using the current display metrics and supplies measured heights in dp |
| iOS | UIKit points inside the root view’s four safe-area insets | Dynamic Type via `UIFontMetrics` and the current view traits |

## Cross-Platform Feature Matrix

| Feature | macOS (`AppKit`) | Windows (`Win32`) | Linux (`GTK3`) | Android (`mobile/android`) | iOS (`UIKit`) |
| --- | :---: | :---: | :---: | :---: | :---: |
| [Shared Go main](mobile.md#one-go-main-on-five-platforms) (`New`, `On`, `Dispatch`, `Run`) | AppKit | Win32 | GTK3 | Generated Activity | Generated UIKit host |
| `CGO_ENABLED=0` | ✅ | ✅ | ✅ | NDK (`CGO_ENABLED=1`) | `CGO_ENABLED=1` |
| [Display scaling and safe areas](#display-scaling-and-safe-areas) | AppKit controls | Per-monitor DPI build | GTK3 at 1× and 2× | Pixel 6a test app | iOS 18.5 simulator |
| [Native text measurement](mobile.md#android-text-measurement) | NSString | GDI | Pango | StaticLayout via HostActivity | NSString |
| [Gallery desktop example](../examples/15-gallery/) | Light and dark interaction | amd64 and arm64 builds | GTK3 arm64 under Xvfb | Desktop example only | Desktop example only |
| [Sibling patch indices](mobile.md#incremental-updates) | Shared matching, AppKit bindings | Shared patch stream | Shared patch stream | Indexed insert and move on Pixel 6a | Shared patch stream, build only |
| [Component libraries](components.md) | App compiler | App compiler | App compiler | Expand before `mobile.Session` | App compiler |
| [Chart](chart.md) | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Pixel 6a scaled renderer | Go protocol tests and UIKit build |
| [Graph and Diagram](graph.md) | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Pixel 6a renderer | Go protocol tests and UIKit build |
| [NodeEditor](nodeeditor.md) | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Pixel 6a renderer | Go protocol tests and UIKit build |
| [Flow](../examples/14-flow/) workflow | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Desktop example only | Desktop example only |
| [RichText and Markdown](richtext.md) | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Go protocol tests | Go protocol tests and UIKit build |
| [CodeEditor](codeeditor.md) | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Go protocol tests | Go protocol tests and UIKit build |
| [Canvas](canvas.md) | Core Graphics and shape layers | GDI build | Cairo pixel tests under Xvfb (arm64) | Pixel 6a renderer pixel tests | UIKit build |
| [Ink](../examples/13-ink/) workflow | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Desktop example only | Desktop example only |
| [CommandPalette](commands.md) | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Go protocol tests | Go protocol tests and UIKit build |
| [ShortcutManager](commands.md) window bindings | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Tap actions | Tap actions |
| [DragDrop and SortableList](dragdrop.md) | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Pixel 6a renderer with sample frames | UIKit build |
| [Queue](../examples/12-queue/) workflow | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Desktop example only | Desktop example only |
| [AppShell, Toolbar](shell.md), [Sidebar, Breadcrumb](sidebar.md) | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Go protocol tests | UIKit build |
| [SplitPane](splitpane.md) and `on:drag` | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Pixel 6a renderer test with sample frames | UIKit build |
| [Proof](../examples/11-proof/) workflow | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Desktop example only | Desktop example only |
| [TreeSelect, Cascader](hierarchy.md) and [Pagination](pagination.md) models | Go | Go | Go | Go | Go |
| [Keyed row recycling and anchoring](virtuallist.md#native-row-recycling) | AppKit controls | amd64 build | GTK3 under Xvfb (amd64) | Pixel 6a | iOS 18.5 simulator |
| [VirtualList](virtuallist.md) and `on:scroll` | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Pixel 6a renderer test with sample frames | UIKit build |
| [Folio](../examples/10-folio/) workflow | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Desktop example only | Desktop example only |
| [Calendar](datepicker.md) and [choice](choice.md) models | Go | Go | Go | Go | Go |
| Nested picker popovers | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Pixel 6a renderer test with sample frames | UIKit build |
| Input `on:up`, `on:down`, `on:escape` | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Tap controls | Tap controls |
| [Planner](../examples/09-planner/) workflow | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Desktop example only | Desktop example only |
| [Overlay widgets](overlays.md) | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Pixel 6a renderer test | UIKit build |
| Button `on:contextmenu` | Right-click or Control-click | `WM_CONTEXTMENU` | Right-click | Long press | Long press (build only) |
| [Inbox](../examples/08-inbox/) workflow | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Desktop example only | Desktop example only |
| [Tree and tab models](navigation.md) | Go | Go | Go | Go | Go |
| [Workbench](../examples/07-workbench/) workflow | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Desktop example only | Desktop example only |
| [Data table](datatable.md) and [form](form.md) models | Go | Go | Go | Go | Go |
| [Inventory](../examples/06-inventory/) workflow | AppKit | Win32 build | GTK3 under Xvfb (arm64) | Desktop example only | Desktop example only |
| `action.Session` | Go | Go | Go | Go | Go |
| `App.Headless` | Go tests | Go tests | Go tests | Shared model tests on host | Shared model tests on host |
| Triage example | AppKit and CLI | Win32 and CLI builds | GTK3 under Xvfb and CLI (arm64) | — | — |
| Core widgets (`text`, `button`, `input`, `textarea`, `select`, `toggle`, `checkbox`, `progress`) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Local `<img>` | ✅ | ✅ (GDI+) | ✅ | ✅ (`LruCache`) | ✅ (exact path, clear on missing file) |
| SF Symbols (`sf:*`) | ✅ | Skipped | Fallback icon | Skipped | ✅ |
| `OnPause` / `OnResume` | AppKit activation | `WM_ACTIVATEAPP` | GTK window and dialog focus | `HostActivity` | UIApplication activation |
| Dark mode / `OnThemeChange` | Effective appearance | `AppsUseLightTheme`, light fallback | `GTK_THEME` override or GTK settings | `HostActivity` configuration | UIKit style traits |
| State storage | App-managed | App-managed | App-managed | Instance Bundle, up to 64 KiB | App-managed |
| Rounded colored `progress` | ✅ | ✅ (owner-draw) | ✅ (CSS trough/progress) | ✅ (`LayerDrawable`) | ✅ |
| Focus & cursor preservation on re-render | ✅ (in-place patch) | ✅ (`Reconciler` in-place + `EM_GETSEL`) | ✅ (`Reconciler` in-place + cursor) | ✅ (`Session` in-place patch) | ✅ (`Reconciler` in-place) |
| Unbound `overflow-y-auto` virtualization (`>24` rows) | ✅ | Scrollable | Scrollable | ✅ (`160dp` overscan) | Scrollable |
| `on:click` on non-buttons | ✅ | ✅ (`SS_NOTIFY` / `WM_LBUTTONUP`) | ✅ (`GtkEventBox`) | ✅ | ✅ |
| `OnKey` / `OnKeyWhen` | ✅ | ✅ (incl. `WM_SYSKEYDOWN`) | ✅ (`key-press-event`) | — | — |
| `OnDrop` file drag-and-drop | ✅ | ✅ (`WM_DROPFILES`) | ✅ (`text/uri-list`) | — | — |
| Native `Menu` / dialogs / clipboard / `OpenWindow` | ✅ | ✅ | ✅ | Host Activity / Bridge | Basic dialogs |
| `Menubar` / `Vibrancy` / `OnGlobalKey` | ✅ | — | — | — | — |
| Device / Runtime verification | Apple M4 + CI | Windows 11 host + CI | `xvfb-run` + race CI | Pixel 6a (Android 16) + CI | iPhone 13 (real device) |

Use VirtualList in the main window. Windows and Linux secondary windows rebuild content on updates and may lose their scroll position. Use numbered pagination there. Keep the logical document height within the native toolkit's coordinate limits.

Windows keeps disabled multiline text fields read-only so long previews can still scroll. Input submission on Enter works independently of window shortcuts.

Theme changes can remount controls if the native structure changes. Windows and GTK secondary windows rebuild their content on refresh. Keep drafts in the app model when they must survive remounts. Device results above describe the examples and do not certify every feature on every OS version.

## Build Flags

| Tag / Flag | Effect |
| --- | --- |
| *(default)* | Native OS driver (`CGO_ENABLED=0` on macOS/Windows/Linux). |
| `-tags tailnative_dev` | Enables `--screenshot <path>` capture flag (excluded from prod builds). |
| `-tags tailnative_web` | Optional zero-dependency offline `net/http` + SSE preview backend (`TAILNATIVE_ADDR`). |
