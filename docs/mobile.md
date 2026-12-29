# TailNative Mobile Guide (Android & iOS)

TailNative keeps desktop builds free of `encoding/json` by placing the mobile JSON layout protocol in a separate Go package (`github.com/akapril/tailnative/mobile`).

## 1. JSON Tree Protocol (`mobile/protocol.go`)

`mobile.MarshalTree(html string, width, height float64, dark bool) (string, error)` parses HTML, runs `tailnative.Layout`, and serializes the resolved tree with packed ARGB colors (`0xAARRGGBB`).

Key `RenderNode` fields:

| Key | Type | Meaning |
| --- | --- | --- |
| `t` | `string` | Tag (`div`, `h1`–`h3`, `p`, `span`, `label`, `button`, `input`, `textarea`, `select`, `toggle`, `checkbox`, `progress`, `img`, `canvas`). |
| `tx`, `v`, `ph`, `ty`, `op`, `src` | `string` | Text, value, placeholder, input type, select options, image path. |
| `ck`, `dis` | `bool` | Checked and disabled states. |
| `pr` | `float64` | Progress percentage (`0..100`). |
| `x`, `y`, `w`, `h`, `pb` | `float64` | Layout rectangle and scroll bottom padding (`dp`). |
| `bg`, `bd`, `c` | `uint32` | Background, border, and foreground ARGB colors. |
| `bw`, `r`, `fs`, `fw`, `al` | number | Border width, corner radius, font size, font weight, alignment. |
| `mo`, `sy`, `wr`, `tr`, `hop`, `opac` | bool / num | Monospace, vertical scroll, wrap, truncate, opacity. |
| `ov` | `string` | Optional [panel kind](overlays.md) on a root child. One of `dialog`, `toast`, `popover` or `menu`. Go resolves its frame. Android uses it for stacking and hit testing. |
| `ev` | `map[string]string` | Event bindings (`click`, `contextmenu`, `change`, `submit`, `toggle`). |
| `ch` | `[]RenderNode` | Visible children (hidden nodes are stripped). |

[DatePicker](datepicker.md) and [choice widgets](choice.md) expand into existing controls. Compile templates before calling `mobile.Session`. The Go layout moves each nested panel to the root. Android places the active picker above its owning dialog and blocks background controls. Use tap targets for navigation and dismissal. Arrow and Escape bindings target desktop editors. The [protocol tests](../mobile/pickers_test.go) cover all four fields at 360 × 740. The Pixel 6a renderer test uses sample frames to check touches, focus and editing.

Bind `on:contextmenu` on a button for long press. Keep a visible alternate action for touch and keyboard users. The [Android renderer test](../mobile/android/testdata/overlay/main.go) checks gestures and panel hit testing with isolated sample frames.

### Incremental updates

Use one `mobile.Session` per mounted tree. `RenderFull` returns a JSON tree with stable integer IDs. `RenderPatch` returns a full tree on first use or root replacement, an array for incremental changes and an empty string for an unchanged frame. Check the Go error before consuming the result. Parse and encoding errors leave the last successfully encoded tree and ID counter intact.

Apply the operations in order. Remove (`r`) drops a subtree by ID. Move (`m`) detaches its node before reinserting it. Create (`c`) inserts a subtree. For both operations, `idx` is the zero-based insertion position among the current children of `pid`. An omitted index means zero. Update (`u`) changes an existing node. Compatible keyed nodes retain their IDs. Changing between plain and secure input remounts the control.

For the string-only Android bridge, use [android.Render](../mobile/android/render.go). It returns an empty payload on failure. A failed full request resets the session so the next successful request starts from a full tree. Android preserves the visible controls on an empty payload or unparseable JSON and can show an initial error when no valid frame exists. A syntactically valid batch that fails during a native operation has no transactional rollback guarantee. The [Android Hello](../examples/android-hello/main.go) and [TailNotes](../examples/android-notes/main.go) bridges use this adapter.

### Charts and node diagrams

The [chart](chart.md), [graph, diagram](graph.md) and [node editor](nodeeditor.md) use existing layout coordinates, canvas values, button events and [local drag pairs](dragdrop.md). Compile the widgets before producing frames. The Go layout resolves local coordinates in a stage. The renderer receives the canvas first, followed by the foreground controls. Keep the widget ID and backdrop stable between snapshots.

The chart needs at least 600 × 280 logical units. Each editor cell needs 176 × 88. Reserve a suitable landscape or tablet area and recompute the layouts when the viewport changes. A smaller graph may use a compact grid. Long presses and drag capture are host behaviors. Keep the empty-cell buttons available. [Protocol tests](../mobile/visualization_test.go) check selection, scene updates and stable IDs independently of device input.

The Pixel 6a renderer check used a separate host with real Go frames in light and dark appearances. Graph, Diagram and NodeEditor ran in a 360 × 616 area. The host scaled a 600 × 320 Chart to fit the phone. Touch selection, moving a card and updating the plot retained native handles. Flow itself has a desktop layout.

### Documents and drawings

Compile [RichText and Markdown](richtext.md) into native text and button nodes. Measure at the available content width, from 96 to 4096 logical units, and rebuild the view after width changes. Link targets travel as button values. Validate them before navigation. [CodeEditor](codeeditor.md) uses a multiline field, controls and a separate preview. Its default toolbar needs a 500 × 440 area. Use a wider layout or a custom toolbar on narrow screens.

A [Canvas](canvas.md) leaf uses `t="canvas"` and carries its complete C1 stream in `v`. Keep the node identity stable across updates. Clearing the value or sending an invalid frame removes the drawing. A size change refits the scene. The Android renderer uses a native view and UIKit uses shape layers. [Protocol tests](../mobile/content_test.go) cover document and editor updates. The [Android test activity](../mobile/android/testdata/overlay/src/TailNativeActivity.java) checks drawing pixels independently of the desktop Ink example.

### Commands and local drag and drop

The [command palette](commands.md) uses a search input, native buttons and pagination. Choose a page size that leaves room for the software keyboard. Provide visible actions on touch devices. Window shortcut dispatch and automatic search focus target the desktop. [Protocol tests](../mobile/commands_test.go) check a 360 × 740 layout and preserve the editor ID across queries.

[DragDrop and SortableList](dragdrop.md) use `drag-source` and `drop-target` in `ty`. Both endpoints carry a value and the same `ev.drop` binding. Decode the source and target in Go with `dragdrop.Decode`. Use `ev.dragover` for transient feedback and update the order only on a valid release. Keep grips outside scroll containers and offer button controls. [Session tests](../mobile/dragdrop_test.go) check row identities across moves. Pixel 6a tests covered the Android renderer with isolated frames. The UIKit path has build coverage only.

### Split layouts

[AppShell and Toolbar](shell.md) and [Sidebar and Breadcrumb](sidebar.md) expand into existing views. Pick compact widths or collapse the sidebar when space is limited. [SplitPane](splitpane.md) adds a divider with type `split-x` or `split-y` and an `ev.drag` binding. Pass the decimal position to `Pane.Action`, refresh the snapshot and return a patch. Provide buttons to adjust the split without dragging.

The [session tests](../mobile/shell_test.go) exercise the five components at 360 × 740. The Android renderer coalesces touch moves and clears pending updates when a drag is cancelled. The Pixel 6a checks use isolated sample frames. The UIKit pan gesture has build coverage only. Proof is a desktop example.

### Windowed lists

[VirtualList](virtuallist.md) sends a normal `sy` container with `ev.scroll` and a small set of rows between optional spacers. Each scroll event carries a decimal vertical offset in logical units. Keep the bound handler in place while a list is mounted. On the Android bridge, pass its value to `list.Scroll`, update the bound view and return a session patch. Call `Reset` after replacing the source so the native container starts at the top.

The [mobile tests](../mobile/hierarchy_test.go) exercise hierarchy pickers in a 360 × 740 dialog and a paged list at 320 × 640. The Pixel 6a test checks the Android renderer independently with sample frames, including handler changes, disabled state and offsets after patches. The iOS scroll delegate has build coverage only.

## 2. Android (`mobile/android/TailNativeView.java`)

Zero WebView, zero AndroidX. `dev.tailnative.TailNativeView` extends `FrameLayout` and renders `RenderNode` JSON directly into native Android Views:

- `TextView` (text & pill badges, `wr`/`tr`), `Button` (`RippleDrawable`), `EditText` (single-line & multiline `textarea` with focus/selection preservation), `Spinner` (`select`), `Switch` (`toggle`), `CheckBox`, tinted `ProgressBar` (`LayerDrawable`), `ImageView` (bounded `LruCache<String, Bitmap>`), and `ScrollView` (viewport virtualization for unbound lists when `ch.length() > 24`, `160dp` overscan).
- `setInsets(topPx, bottomPx)` returns `boolean` so Activities only call `render()` when system bar insets actually change (avoids full rebuilds during IME animations).

### Activity lifecycle

For a single Activity, extend `TailNativeView.HostActivity`, load the Go shared library, and implement `createBridge()`. Register the Go callbacks during package initialization and bind the app before the Activity starts.

```go
var app = tailnative.New("Notes", 0, 0)

func init() {
    app.OnSaveState(saveDraft).OnRestoreState(restoreDraft)
    android.BindLifecycle(app)
}
```

Import `github.com/akapril/tailnative/mobile/android` for the JNI entry points. The adapter forwards activation and light/dark changes, restores the saved string before the first render, and omits empty snapshots or snapshots larger than 65,536 bytes. Bind one app per process. Calling `android.BindLifecycle(nil)` detaches the handlers.

[Hello](../examples/android-hello/main.go) saves its form. [TailNotes](../examples/android-notes/main.go) saves filters and the active editor draft. Saved notes remain in `notes.json`. Activity state is temporary. Save durable work separately.

Existing Activities can keep using the view and provide their own lifecycle handling.

```java
TailNativeView view = new TailNativeView(this, new TailNativeView.Bridge() {
    @Override public String render(float w, float h, boolean dark) { return nativeRender(w, h, dark); }
    @Override public String event(String name, String val, boolean chk, float w, float h, boolean dark) {
        return nativeEvent(name, val, chk, w, h, dark);
    }
});
view.setDark(isNightMode());
setContentView(view);
view.post(view::render);
```

### Build & Install (`examples/android-hello`)

Requires JDK 17 and Android SDK/NDK (`platforms;android-35`, `build-tools;35.0.0`, `ndk;27.0.12077973`).

```sh
export ANDROID_HOME=/path/to/android/sdk
# Using the pure-Go CLI (recommended):
go run ./cmd/tailnative-android -pkg ./examples/android-hello -out dist/android/tailnative-hello.apk
# Or via shell script:
bash examples/android-hello/build.sh
adb install -r dist/android/tailnative-hello.apk
```

Optional overrides for `build.sh`: `ANDROID_NDK_HOME`, `BUILD_TOOLS`, `ANDROID_PLATFORM`, `ANDROID_CC`. The script detects `darwin-x86_64` and `linux-x86_64` NDK prebuilt toolchains automatically and reuses `dist/android/debug.keystore` for stable incremental installs.

## 3. iOS (`driver_ios.go`)

`driver_ios.go` targets `ios && arm64 && !tailnative_web` using UIKit via `purego/objc` and requires `CGO_ENABLED=1` (upstream `purego` requirement on iOS).

Cross-compile and package `examples/ios-hello` on macOS with Xcode installed:

```sh
bash examples/ios-hello/build.sh
# For physical iPhone wireless/USB install, provide signing credentials:
# IOS_SIGN_IDENTITY="Apple Development: ..." IOS_PROVISION_PROFILE=/path/to/profile.mobileprovision bash examples/ios-hello/build.sh
# xcrun devicectl device install app --device <UDID> dist/ios/TailNativeHello.app
```

The example mounts once on first activation, after the launch controller appears. UIApplication notifications drive pause and resume. The root view observes style changes on iOS 17 and later. A view controller override handles iOS 15–16. State persistence stays with the host.

On iPhone 13 the test window switched to the opposite appearance and back. The background returned to its initial color and the top inset stayed at 47 pt. The older trait fallback still needs a device check.
