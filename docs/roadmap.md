# TailNative Roadmap

TailNative targets native applications with shared Go logic and optional, reusable components. The [Hello size budgets](../AGENTS.md) protect the minimal desktop build. Track larger examples and their memory use separately in the [verification record](release-check.md).

## Architecture Principle

Keep logic, layout and diffing in pure Go. Use system text measurement, native controls and platform animations.

## Phases

### P0 — Unified Diff/Patch Engine (`Reconciler`)
- [x] Replay all 4,225 ordered subset pairs of four keyed siblings, including removals, moves and insertions. Verify Android view order and offscreen list recovery on Pixel 6a.
- [x] Keep the last encoded mobile tree on render errors and remount controls when the secure input class changes.
- [x] `reconcile.go`: stable `(Tag, Key)` ID assignment and minimal `PatchOp` diff (`x`, `c`, `r`, `m`, `u`).
- [x] `mobile/protocol.go`: `Session` (`RenderFull` / `RenderPatch`) and `PatchOp` wire format.
- [x] Android `TailNativeView.java`: in-place view patching verified on Pixel 6a (`patch ops=2..5`, focus preserved).
- [x] Windows `driver_windows.go`: in-place `Reconciler` patching (no full `clearControls` on updates).
- [x] Linux `driver_linux.go`: in-place `Reconciler` patching (no full `containerRemove` on updates).
- [x] iOS `driver_ios.go`: in-place `Reconciler` patching verified on iPhone 13.

### P1 — Native Text Measurement & Golden Layout Tests
- [x] Add `MeasureText` interface with bounded cache (`measure.go`, `512` entries).
- [x] Wire native OS measurers on macOS and iOS (`NSString.boundingRectWithSize:`), Windows (`GDI DrawTextW`) and Linux (`Pango`).
- [x] Connect Android `StaticLayout` to Go layout through `HostActivity` and [measure the JNI path on Pixel 6a](mobile.md#android-text-measurement).
- [x] Add cross-platform Golden JSON snapshot tests (`golden_test.go`, `testdata/golden/*.json`) covering `ParseHTML -> Layout -> Reconcile -> PatchOp`.

### P2 — Reusable Lists, Routing & Static Checker
- [x] Bound Go row generation with [VirtualList](virtuallist.md), fixed heights, stable window keys and native vertical offset events.
- [x] Add [native row recycling and scroll anchoring](virtuallist.md#native-row-recycling) for long keyed `overflow-y-auto` lists without an application scroll handler.
- [x] Add thin Go `Router` stack (`router.go`: `Push`, `Pop`, `Replace`, `Reset`, `OnChange`).
- [x] Add `cmd/tailnative-check` static checker for HTML/Tailwind templates (unbalanced blocks, unsupported tags, unregistered `on:*` handlers).

### P3 — Lifecycle, Native Transitions, A11y & Canvas
- [x] Unify lifecycle & state contract (`lifecycle.go`: `OnPause`, `OnResume`, `OnThemeChange`, `OnSaveState`, `OnRestoreState`).
- [x] Connect activation and effective appearance callbacks on all five native hosts.
- [ ] Verify the new Win32 activation and live theme behavior on a Windows desktop.
- [x] Restore Android Hello form state and TailNotes drafts via the Activity Bundle. Other hosts keep application-managed persistence.
- [x] Align [safe areas, text preferences and DPI scaling](api.md#display-scaling-and-safe-areas) across the five drivers. [Hardware checks](release-check.md#display-scaling-checks) remain open.
- [ ] Declarative `transition` flags mapped to `CALayer` / `ViewPropertyAnimator` / `UIView.animate`.
- [ ] Default accessibility labels/roles/focus order and resilient error boundaries (preserve last valid UI frame).
- [x] Add a bounded [Canvas](canvas.md) command stream for lines, filled rectangles and ellipses with five native renderers.

### P4 — Application workflows
- [x] Build [one Go main](mobile.md#one-go-main-on-five-platforms) for all five platforms with generated Android and iOS hosts. Keep custom hosts available.
- [x] Provide a searchable [Gallery](../examples/15-gallery/) with live controls, template inspection and reset for every registered widget.
- [ ] Complete the [remaining release checks](release-check.md) on Windows, iOS and hosted CI.
- [x] Share [Go component libraries](components.md) with attributes, default and named slots, event forwarding, and load-time expansion.
- [x] Use five optional widgets in Triage and check expanded application templates through `tailnative-check`.
- [ ] Verify component-driven updates on physical Android and iOS devices, including focus and IME preservation.
- [x] Share reversible actions between native controls and a CLI through [`action.Session`](actions.md).
- [x] Exercise real templates, layout and event bindings in Go tests through `App.Headless`.
- [x] Deliver a [desktop task board](../examples/05-triage/) with filtering, editing, batch review, undo, redo, local storage and conflict detection.
- [x] Verify batch review, deletion, undo, redo and reloading on macOS and Linux arm64 under Xvfb.
- [ ] Run the same native workflow on Windows. Test long notes, IME composition and scaled desktop displays across systems.
- [x] Use [form validation](form.md), draft protection and desktop keyboard navigation in [Inventory](../examples/06-inventory/).
- [x] Exercise [data tables](datatable.md) with 10,000 in-memory rows, stable selection across pages, sortable columns and ten rows per view.
- [x] Use [TreeView and Tabs](navigation.md) in [Workbench](../examples/07-workbench/) with live filtering, independent drafts and per-document file conflict checks.
- [x] Add [Dialog, Toast, Popover and ContextMenu](overlays.md) with shared placement, guarded actions and a [desktop inbox](../examples/08-inbox/).
- [x] Deliver [DatePicker](datepicker.md), [ComboBox, AutoComplete and MultiSelect](choice.md) in [Planner](../examples/09-planner/) with paged results, desktop input bindings and local validation.
- [x] Share a native stage and routed edges between [Graph and Diagram](graph.md) and [NodeEditor](nodeeditor.md). Connect them to live [Chart](chart.md) data in [Flow](../examples/14-flow/). Verify the workflow on macOS and Linux arm64 and test individual components on Pixel 6a.
- [ ] Exercise Flow on Windows at multiple display scales and validate chart selection, node placement and drags on a physical iOS device.
- [x] Edit a local report with [RichText and Markdown](richtext.md), [CodeEditor](codeeditor.md) and [Canvas](canvas.md) in [Ink](../examples/13-ink/). Verify the desktop editing and save workflow on macOS and Linux arm64, and Canvas pixels on Android.
- [ ] Exercise drawing and editor input on Windows and iOS hardware. Verify compact editor layouts and IME composition on phones.
- [x] Use [CommandPalette and ShortcutManager](commands.md) alongside [DragDrop and SortableList](dragdrop.md) in [Queue](../examples/12-queue/). Verify schedule edits, keyboard commands, undo and reopening on macOS and Linux arm64.
- [ ] Verify dragging and command input on Windows hardware and a compact touch layout on iOS. Evaluate scroll-aware targets and edge scrolling separately.
- [x] Build [Proof](../examples/11-proof/) with [AppShell and Toolbar](shell.md), [Sidebar and Breadcrumb](sidebar.md) and [SplitPane](splitpane.md). Preserve drafts across navigation and persist the layout with the document.
- [ ] Verify divider capture on Windows at multiple display scales and on iOS hardware. Exercise a compact mobile editor with the keyboard open.
- [x] Combine [TreeSelect and Cascader](hierarchy.md), [Pagination](pagination.md) and a fixed-height window in [Folio](../examples/10-folio/). Verify the full search and reading list flow on macOS and Linux arm64.
- [ ] Check windowed scrolling on Windows at multiple display scales, secondary desktop windows and physical iOS devices. Exercise dynamic type and screen readers.
- [ ] Verify Planner on Windows with IME composition. Run the full picker workflow on Android and iOS, including keyboard insets and compact windows.
- [ ] Verify overlay interactions on Windows and iOS devices. Test screen-reader focus, outside-click dismissal and scrolling anchors.
- [ ] Check screen-reader announcements for selected tabs, tree depth and disclosure changes. Verify touch interaction on compact devices.
- [ ] Verify table and form accessibility with screen readers, including sort state, selection and validation messages. Check compact layouts and touch interaction on devices.

## Non-Goals

- Full browser HTML/CSS parity or JavaScript runtime.
- Custom Skia/Impeller-style reimplementation of OS controls.
- Embedded font shaping engines (HarfBuzz/FreeType).
