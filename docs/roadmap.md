# TailNative Roadmap

Goal: evolve TailNative into a general-purpose, multi-platform native UI framework capable of complex apps while keeping desktop binaries ~2–3 MB, RAM ~15–20 MiB, zero WebView, and zero CGO on desktop.

## Architecture Principle

Put logic, layout, and diffing in pure Go; borrow text measurement, native controls, and GPU-accelerated animations directly from each OS.

## Phases

### P0 — Unified Diff/Patch Engine (`Reconciler`)
- [x] `reconcile.go`: stable `(Tag, Key)` ID assignment and minimal `PatchOp` diff (`x`, `c`, `r`, `m`, `u`).
- [x] `mobile/protocol.go`: `Session` (`RenderFull` / `RenderPatch`) and `PatchOp` wire format.
- [x] Android `TailNativeView.java`: in-place view patching verified on Pixel 6a (`patch ops=2..5`, focus preserved).
- [x] Windows `driver_windows.go`: in-place `Reconciler` patching (no full `clearControls` on updates).
- [x] Linux `driver_linux.go`: in-place `Reconciler` patching (no full `containerRemove` on updates).
- [x] iOS `driver_ios.go`: in-place `Reconciler` patching verified on iPhone 13.

### P1 — Native Text Measurement & Golden Layout Tests
- [x] Add `MeasureText` interface with bounded LRU cache (`measure.go`, `512` entries).
- [x] Wire native OS measurers on macOS (`NSString.boundingRectWithSize:`), Windows (`GDI DrawTextW`), iOS (`NSString.boundingRectWithSize:`), Linux (`Pango`), and Android (`StaticLayout` helper in `TailNativeView.java`).
- [x] Add cross-platform Golden JSON snapshot tests (`golden_test.go`, `testdata/golden/*.json`) covering `ParseHTML -> Layout -> Reconcile -> PatchOp`.

### P2 — Reusable Lists, Routing & Static Checker
- Upgrade long `overflow-y-auto` lists to keyed view recycling pools with scroll anchoring.
- [x] Add thin Go `Router` stack (`router.go`: `Push`, `Pop`, `Replace`, `Reset`, `OnChange`).
- [x] Add `cmd/tailnative-check` static checker for HTML/Tailwind templates (unbalanced blocks, unsupported tags, unregistered `on:*` handlers).

### P3 — Lifecycle, Native Transitions, A11y & Canvas
- [x] Unify lifecycle & state contract (`lifecycle.go`: `OnPause`, `OnResume`, `OnThemeChange`, `OnSaveState`, `OnRestoreState`).
- [ ] Wire host lifecycle callbacks, safe-area / Dynamic Type / DPI scale constants across all 5 drivers.
- [ ] Declarative `transition` flags mapped to `CALayer` / `ViewPropertyAnimator` / `UIView.animate`.
- [ ] Default accessibility labels/roles/focus order and resilient error boundaries (preserve last valid UI frame).
- [ ] Optional minimal `<canvas>` command stream for charts and custom drawings.

## Non-Goals

- Full browser HTML/CSS parity or JavaScript runtime.
- Custom Skia/Impeller-style reimplementation of OS controls.
- Embedded font shaping engines (HarfBuzz/FreeType).
