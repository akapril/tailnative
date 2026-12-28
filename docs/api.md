# TailNative API & Feature Matrix

Concise reference for `github.com/akapril/tailnative` (`v0.3.0`).

## App Lifecycle & Window Control

| Method | Purpose |
| --- | --- |
| `New(title string, width, height float64) *App` | Create main window (`darkMode: "auto"`). |
| `Run(tpl string, data any) error` | Render template and start native event loop. |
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
| `Quit()` | Close the event loop cleanly. |

## Events, Menus & System Integration

| Method | Purpose |
| --- | --- |
| `On(name string, fn Handler) *App` | Handle `on:click`, `on:change`, `on:toggle`, `on:submit`. |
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

- Interpolation: `{{.Field}}` (XML-escaped automatically)
- Conditionals: `{{if .Cond}}...{{else if .Other}}...{{else}}...{{end}}`, `{{if not .Cond}}`, `{{if eq .A .B}}`, `{{if ne .A .B}}`
- Loops: `{{range .Slice}}...{{end}}`

## HTML Tags & Attributes

| Tag | Notes |
| --- | --- |
| `div`, `section` | Flex/grid container; supports `overflow-y-auto` and `on:click`. |
| `h1`, `h2`, `h3`, `p`, `span`, `label` | Text & pill badges; supports `truncate`, `align`, `on:click`. |
| `input` | Single-line text; `type="password"`, `placeholder`, `value`, `disabled`, `on:change`, `on:submit`. |
| `textarea` | Multiline text; `value`, `placeholder`, `disabled`, `on:change`. |
| `button` | `value`, `disabled`, `on:click`. |
| `checkbox`, `toggle` | `checked`, `disabled`, `on:toggle` / `on:change`. |
| `select` | `options="A\|B\|C"` (or newline-separated), `value`, `disabled`, `on:change`. |
| `progress` | `progress="0..100"`; track via `bg-*`, fill via `text-*`. |
| `img` | Local file path or `sf:<symbol>` (SF Symbols on macOS). |

## Tailwind Subset

- **Layout:** `flex`, `flex-row`, `flex-col`, `flex-1`, `grid`, `grid-cols-*`, `gap-*`, `items-*`, `justify-*`, `overflow-y-auto`
- **Spacing & Sizing:** `p/px/py/pt/pr/pb/pl-*`, `w/h/min-w/min-h/max-w-*`, `w-full`, `h-full`
- **Color & Surface:** `bg-*`, `text-*`, `border`, `border-*`, `rounded-*`, `shadow-sm/md`, `backdrop-blur`, `opacity-*`, `hidden`, `dark:*`
- **Typography:** `font-normal/medium/semibold/bold`, `font-mono`, `truncate`, `text-*`

## Cross-Platform Feature Matrix

| Feature | macOS (`AppKit`) | Windows (`Win32`) | Linux (`GTK3`) | Android (`mobile/android`) | iOS (`UIKit`) |
| --- | :---: | :---: | :---: | :---: | :---: |
| `CGO_ENABLED=0` | ✅ | ✅ | ✅ | NDK (`CGO_ENABLED=1`) | `CGO_ENABLED=1` |
| Core widgets (`text`, `button`, `input`, `textarea`, `select`, `toggle`, `checkbox`, `progress`) | ✅ | ✅ | ✅ | ✅ | ✅ |
| Local `<img>` | ✅ | ✅ (GDI+) | ✅ | ✅ (`LruCache`) | ✅ |
| SF Symbols (`sf:*`) | ✅ | Skipped | Fallback icon | Skipped | ✅ |
| Dark mode | ✅ (live) | ✅ (DWM title bar + dark controls) | ✅ (`GTK_THEME` + root CSS) | ✅ (live `onConfigurationChanged`) | ✅ |
| Rounded colored `progress` | ✅ | ✅ (owner-draw) | ✅ (CSS trough/progress) | ✅ (`LayerDrawable`) | ✅ |
| Focus & cursor preservation on re-render | ✅ (in-place patch) | ✅ (`Reconciler` in-place + `EM_GETSEL`) | ✅ (`Reconciler` in-place + cursor) | ✅ (`Session` in-place patch) | ✅ (`Reconciler` in-place) |
| `overflow-y-auto` virtualization (`>24` rows) | ✅ | Scrollable | Scrollable | ✅ (`160dp` overscan) | Scrollable |
| `on:click` on non-buttons | ✅ | ✅ (`SS_NOTIFY` / `WM_LBUTTONUP`) | ✅ (`GtkEventBox`) | ✅ | ✅ |
| `OnKey` / `OnKeyWhen` | ✅ | ✅ (incl. `WM_SYSKEYDOWN`) | ✅ (`key-press-event`) | — | — |
| `OnDrop` file drag-and-drop | ✅ | ✅ (`WM_DROPFILES`) | ✅ (`text/uri-list`) | — | — |
| Native `Menu` / dialogs / clipboard / `OpenWindow` | ✅ | ✅ | ✅ | Host Activity / Bridge | Basic dialogs |
| `Menubar` / `Vibrancy` / `OnGlobalKey` | ✅ | — | — | — | — |
| Device / Runtime verification | Apple M4 + CI | Windows 11 host + CI | `xvfb-run` + race CI | Pixel 6a (Android 16) + CI | iPhone 13 (real device) |

## Build Flags

| Tag / Flag | Effect |
| --- | --- |
| *(default)* | Native OS driver (`CGO_ENABLED=0` on macOS/Windows/Linux). |
| `-tags tailnative_dev` | Enables `--screenshot <path>` capture flag (excluded from prod builds). |
| `-tags tailnative_web` | Optional zero-dependency offline `net/http` + SSE preview backend (`TAILNATIVE_ADDR`). |
