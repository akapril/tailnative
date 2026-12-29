# Changelog

All notable changes to TailNative are recorded here.

## Unreleased (targeting v0.4.0)

### Added
- [Gallery](examples/15-gallery/) brings all 38 optional widgets into a desktop app with searchable examples, reset and copyable template calls. The catalog test tracks the widget registry.
- [Local verification notes](docs/release-check.md) record platform coverage, Hello budgets, Gallery measurements and remaining checks.
- [Chart](docs/chart.md) draws multi-series lines and grouped bars with native category selection. [Graph and Diagram](docs/graph.md) route directed arrows around native nodes and provide relationship and dependency layouts.
- [NodeEditor](docs/nodeeditor.md) adds grid placement, local drag and drop, edge edits and bounded undo history. [Flow](examples/14-flow/) shares selections, counts and a saved workflow across all four views.
- [RichText and Markdown](docs/richtext.md) lay out native labels, styled runs and link buttons. [CodeEditor](docs/codeeditor.md) adds search, replacement, line operations, history and a separate Go token preview.
- [Canvas](docs/canvas.md) draws lines, rectangles and ellipses with native APIs on five platforms. [Ink](examples/13-ink/) combines all four components in a desktop report editor with a live chart and conflict checks on save.
- [CommandPalette and ShortcutManager](docs/commands.md) support searchable commands, scoped bindings, platform-specific modifier labels and a desktop editor that takes focus on opening.
- [DragDrop and SortableList](docs/dragdrop.md) add local drag handles, drop targets, hover feedback, ordered rows with step buttons and `Headless.Drop`. [Queue](examples/12-queue/) uses all four features for conference scheduling and local undo.
- [AppShell and Toolbar](docs/shell.md), [Sidebar and Breadcrumb](docs/sidebar.md) and [SplitPane](docs/splitpane.md) support a resizable workspace with hierarchical navigation, grouped actions and a native divider. [Proof](examples/11-proof/) combines them in a local magazine cover editor.
- [VirtualList](docs/virtuallist.md) builds a fixed-height window of rows from a Go callback. Native scroll containers can send `on:scroll` offsets. AppKit and Android leave windowing to bound lists.
- [TreeSelect, Cascader](docs/hierarchy.md) and [Pagination](docs/pagination.md) support searchable categories, path navigation and numbered page jumps. [Folio](examples/10-folio/) combines all four widgets in a local catalog of 100,000 simulated issues.
- [DatePicker](docs/datepicker.md) and [ComboBox, AutoComplete and MultiSelect](docs/choice.md) add calendar bounds, keyword search, free text and ordered selections. [Planner](examples/09-planner/) uses all four in a validated desktop form with local storage.
- Anchored popovers can open from nested fields and dialogs using `portal="root"`. Single-line desktop editors support opt-in `on:up`, `on:down` and `on:escape` bindings.
- [Dialog, Toast, Popover and ContextMenu](docs/overlays.md) with a shared Go model and an [offline inbox](examples/08-inbox/). Button context actions support right-click on desktops and long press on mobile.
- [TreeView and Tabs](docs/navigation.md) with ancestor-aware filtering, paged navigation, bounded tab display and protection for modified tabs.
- [Workbench](examples/07-workbench/), a native desktop example with independent drafts and conflict-aware local saves.
- [Component libraries](docs/components.md) with attributes, slots and event forwarding. `App.TemplateCompiler` expands templates at load time and on reload.
- [Data tables](docs/datatable.md) with typed sorting, conditional cell styles, stable selection and page navigation. [Form validation](docs/form.md) supports cross-field rules and editable drafts.
- [Inventory](examples/06-inventory/) combines `ui-data-table` and `ui-form-field` in a desktop editor for 10,000 simulated products.
- Five optional widgets used by Triage. `tailnative-check` expands them and accepts additional definitions via `-components`.
- [Reversible actions](docs/actions.md) with batch validation, preview, bounded undo and redo, and an optional persistence callback.
- `App.Headless` for synchronous Go tests of template bindings, layout and UI events.
- [Triage](examples/05-triage/), a native desktop and CLI task board with side-by-side review, saved CLI previews and local write conflict checks.
- **Unified `Reconciler` (P0 across all 5 platforms):** `reconcile.go` stable `(Tag, Key)` ID assignment and minimal `PatchOp` diff (`x`/`c`/`r`/`m`/`u`), `mobile.Session` (`RenderFull`/`RenderPatch`), and in-place patching wired on **Android** (`TailNativeView.java`, verified `patch ops=2..5` on Pixel 6a), **Windows** (`driver_windows.go`), **Linux** (`driver_linux.go`), and **iOS** (`driver_ios.go`, verified on iPhone 13).
- **Native `MeasureText` (P1):** `measure.go` interface + `512`-entry bounded cache with native measurers on **macOS** & **iOS** (`NSString.boundingRectWithSize:`), **Windows** (GDI `DrawTextW`), **Linux** (`Pango`), and reusable `TailNativeView.measureText` (`StaticLayout`) helper on **Android**.
- **Cross-platform Golden tests:** `golden_test.go` + `testdata/golden/*.json` (CRLF-normalized for Windows CI).
- **Navigation, CLI tools & governance (P2):** `Router` stack (`router.go`), `cmd/tailnative-android` pure-Go APK builder, `cmd/tailnative-check` static template checker (wired into CI), `examples/android-notes` (`TailNotes`: 50-row virtualized list, `142 ms` cold launch, `64.5 MB` PSS, `0` WebViews), `examples/ios-hello` (`2.6 MB` `.app`, wireless-verified on iPhone 13), `AGENTS.md`, `docs/roadmap.md`, and CI binary/APK size budgets.
- **Native lifecycle (P3)** — All five native hosts deliver activation and theme changes. Android's optional `TailNativeView.HostActivity` and `android.BindLifecycle` also connect `OnSaveState` and `OnRestoreState` to the Activity Bundle. Hello restores its form and TailNotes restores filters and drafts.

### Fixed
- Keyed sibling moves and insertions replay in order. Switching between plain and secure text inputs creates a compatible native control.
- A failed mobile render keeps the last encoded tree. Android updates offscreen virtual rows, removes stale event bindings and respects insertion indices.
- Template expressions handle single quotes, nil embedded pointers, non-string keys and cyclic pointer chains. Explicit private fields evaluate to an empty value. Invalid repeated `else` branches fail early.
- Text measurement rejects stale cache writes when a measurer changes. AppKit bounds native font and color caches, and Apple views clear missing or removed images.
- Desktop window teardown releases native references. GTK dispatches switch notifications with the correct signature and releases owned strings.
- The optional browser preview serializes rendering with event handlers and dispatch work. Window updates from an event no longer deadlock.
- GTK3 multiline fields apply the requested font, padding and dark theme colors to the text area.
- macOS now dispatches modifier combinations to registered window shortcuts while preserving text editing shortcuts.
- Column layouts use the capped child width for center and end alignment. This keeps a narrow preview centered as its pane grows.
- Android preserves the full scroll extent when a large native list mounts only its first rows. Win32 positions newly patched children relative to the current scroll offset.
- AppKit updates panel positions after resize and releases native views after dismissal. Desktop hosts keep overlays above new background controls and block actions behind a dialog.
- Android refreshes click and long-press handlers after a patch and prevents taps through panel padding.
- AppKit reuses compatible sibling views during structural changes and updates the focused search field when its value is cleared.
- GTK frees each owned text buffer result after copying the full UTF-8 string.
- GTK paints styled container backgrounds and honors compact button and entry widths under system themes.
- Win32 preserves centered and right-aligned truncated text, refreshes inherited row backgrounds and checks sender handles when control IDs wrap.
- Windows, GTK, iOS and Android discard descendant event bindings when a subtree is removed. Android also unregisters virtual rows when they leave the viewport.
- Windows accepts input submission without a window shortcut and allows scrolling through read-only multiline previews.
- Theme updates preserve unbound drafts in compatible AppKit, UIKit, GTK and Win32 main-window controls. iOS applies the safe area before computing patches. GTK coalesces window focus changes.
- **iOS (`driver_ios.go`):** Centered pill badges, right-aligned `UISwitch`, dark rounded `UITextField` with `12pt` left padding, and tinted `UIProgressView` (verified on physical iPhone 13).

## v0.3.0 — 2026-12-28

### Added
- **Android native View SDK & protocol:** `mobile/protocol.go` (compact JSON tree with ARGB colors, `src`, and `pb`) and reusable `mobile/android/TailNativeView.java` (`Spinner`, multiline `EditText`, `ImageView` with `LruCache`, tinted `ProgressBar`/`Switch`, `RippleDrawable`, `ScrollView` virtualization >24 rows, non-button `ev.click`, focus/cursor preservation, `setInsets` change guard).
- **Android example & CI:** `examples/android-hello` (`build.sh` auto-detects macOS/Linux NDK toolchains) and `android` job in `.github/workflows/ci.yml`. Verified on Pixel 6a (Android 16): `2.2 MB` APK, `150–166 ms` cold launch, `67.7 MB` PSS, `0` WebViews.
- **Release assets:** Added `tailnative-hello-windows-arm64.exe` and `tailnative-hello-android-arm64.apk` to `.github/workflows/release.yml`.

### Improved
- **Windows (`driver_windows.go`):** Local `<img>` via zero-CGO `gdiplus.dll` with `HBITMAP` cache, owner-drawn rounded colored `progress` bars, `EDIT` focus & caret preservation (`EM_GETSEL`/`EM_SETSEL`), `textarea` `EM_SETMARGINS`, `Disabled` on inputs/selects, `WM_CTLCOLORLISTBOX` dark dropdowns, `WM_SYSKEYDOWN`, `STATIC`/`winBox` `on:click`, and `AdjustWindowRectEx` in `resizeWindow`.
- **Linux (`driver_linux.go`):** Window shortcuts (`key-press-event`), file drag-and-drop (`text/uri-list`), `size-allocate` resize re-layout, `input`/`textarea` focus & cursor preservation, root window background & `progress` CSS, `Disabled` on inputs/selects, `GtkEventBox` clicks, `g_object_unref` provider cleanup, and `go vet`-clean typed `purego` pointer signatures.

### Fixed
- **Windows:** Convert multiline `textarea` newlines between LF and CRLF (`winCRLF` / `readHwndText`).
- **Android:** Skip redundant full re-renders in `setOnApplyWindowInsetsListener` when system bar insets are unchanged.
- **Mobile protocol:** Serialize `img` `Src` and container `PadBottom` (`pb`).

## v0.2.1 — 2026-12-28

### Fixed
- **Windows:** Owner-draw rounded Tailwind buttons and centered badges, inherit `parentBg` on `STATIC`/rounded corners, `WS_BORDER` dark inputs, `RedrawWindow` child invalidation, and skip `sf:` icon boxes.

## v0.2.0 — 2026-12-28

### Added
- **Windows (`driver_windows.go`)** and **Linux (`driver_linux.go`)** native desktop backends with 3-OS GitHub Actions CI.
- **iOS UIKit driver (`driver_ios.go`)** compiling via `iPhoneOS18.5.sdk`, Windows DWM dark title bar, Linux `GTK_THEME` dark detection, and tag-triggered Release workflow.

### Fixed
- Skip POSIX exec-bit assertion in `cmd/tailnative-bundle/main_test.go` on Windows NTFS.

## v0.1 — Core macOS Framework

- Pure Go (`CGO_ENABLED=0`) AppKit driver via `purego`, zero WebView, zero helper processes.
- `platformDriver` / `hostController` boundary, optional `-tags tailnative_web` offline preview backend, and `cmd/tailnative-bundle` `.app` bundler.
- Live `--watch` / `RunFile` hot reload, `eq`/`ne`/`else if` templates, menubar popovers, `NSVisualEffectView` vibrancy, `OpenWindow`, `OnGlobalKey` (Carbon), `OnDrop`, `Menu`, clipboard, dialogs, `SaveFile`, viewport-virtualized lists (>24 rows), and `ParseStyle`/AppKit object caches.
