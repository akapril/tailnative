# TailNative

[![CI](https://github.com/akapril/tailnative/actions/workflows/ci.yml/badge.svg)](https://github.com/akapril/tailnative/actions/workflows/ci.yml)
![Platform](https://img.shields.io/badge/platform-macOS%20%7C%20Windows%20%7C%20Linux-black)
![CGO](https://img.shields.io/badge/CGO-disabled-10b981)
![License](https://img.shields.io/badge/license-Apache--2.0-blue)

**Zero WebView. Zero Chromium. Zero CGO. Build ~2.5 MB, ~18 MiB-RAM native macOS apps with HTML + Tailwind and pure Go.**

TailNative maps a focused HTML + Tailwind CSS subset directly onto real **macOS AppKit** controls (`NSTextField`, `NSButton`, `NSSwitch`, `NSPopUpButton`, `NSScrollView`, `NSImageView`, SF Symbols, `CALayer`) via `purego` — no WebKit, no JS engine, no Node build step, and `CGO_ENABLED=0`.

![TailNative vs WKWebView Benchmark](docs/screenshots/benchmark.svg)

| Menubar Pulse (Dark, Vibrancy) | System Pulse (Dark) | ImageKit (Light) | Hello (Dark) |
| :---: | :---: | :---: | :---: |
| ![Menubar Dark](docs/screenshots/menubar-dark.png) | ![System Pulse Dark](docs/screenshots/sysmon-dark.png) | ![ImageKit Light](docs/screenshots/imagekit-light.png) | ![Hello Dark](docs/screenshots/hello-dark.png) |

## Benchmark: TailNative vs WKWebView (Apple M4)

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

## What's Included in v0.1

- **Tags:** `div`, `section`, `h1`–`h3`, `p`, `span`, `label`, `input` (`type="password"`, `placeholder`), `textarea`, `button`, `checkbox`, `toggle` (`NSSwitch`), `select` (`NSPopUpButton`), `progress`, `img` (local files or `sf:<symbol>` SF Symbols)
- **Tailwind subset:** `flex`, `flex-row`, `flex-col`, `flex-1`, `grid`, `grid-cols-*`, `gap-*`, `p/px/py/pt/pr/pb/pl-*`, `w/h/min-w/min-h/max-w-*`, `w-full`, `h-full`, `items-*`, `justify-*`, `overflow-y-auto`, `bg-*`, `text-*`, `border`, `border-*`, `rounded-*`, `shadow-sm/md`, `backdrop-blur`, `font-normal/medium/semibold/bold`, `font-mono`, `truncate`, `opacity-*`, `hidden`, `dark:*`
- **Zero-bloat template engine:** lightweight built-in `{{.Field}}`, `{{if [not] .Cond}}...{{else if ...}}...{{else}}...{{end}}`, `{{if eq/ne .A .B}}`, and `{{range .Slice}}...{{end}}` with automatic XML escaping (no `html/template`, `net/url`, or `encoding/json`)
- **Native integration:** menubar status-bar popovers (`app.Menubar(icon, title)` + `app.SetMenubarTitle`), frosted-glass vibrancy (`app.Vibrancy(true)` via `NSVisualEffectView`), live window resize re-layout (`MinSize` / `Resize` / `SetTitle`), secondary windows (`app.OpenWindow`), automatic dark mode (`effectiveAppearance` + `windowDidBecomeKey:`), Tailwind-styled primary buttons via `CALayer`, scrollable `NSTextView` `textarea`, styled & auto-virtualized `overflow-y-auto` containers, native menu declarations (`app.Menu`), file drag-and-drop (`app.OnDrop`), system clipboard (`CopyText` / `PasteText`), native dialogs (`Alert` / `Confirm`), native `⌘Q / ⌘C / ⌘V / ⌘X / ⌘A` menu, window shortcuts (`app.OnKey` / `app.OnKeyWhen`), permissionless global hotkeys (`app.OnGlobalKey` via Carbon), `NSOpenPanel` / `NSSavePanel` (`app.PickFolder` / `app.PickFile` / `app.SaveFile`), race-free `app.Dispatch(fn)` for background goroutines, in-place view patching (10 fixed Objective-C delegate callbacks total)

## What This Is NOT

- **Not a browser.** Arbitrary HTML, CSS Grid spanning, keyframes, pseudo-elements, and JavaScript are intentionally out of scope.
- **Not cross-platform yet?** Desktop backends now exist for **macOS `darwin/arm64` (AppKit)**, **Windows (Win32, pure `syscall`, DWM dark title bar)**, and **Linux (GTK3 via `purego.Dlopen`)**, plus an **iOS `arm64` (UIKit)** driver (`CGO_ENABLED=1`) and an optional offline `-tags tailnative_web` backend. **macOS `darwin/arm64`** is benchmarked and screenshot-verified on Apple Silicon hardware; **Windows** and **Linux** pass full unit tests and headless `--bench` smoke launches on GitHub Actions CI (`windows-latest`, `ubuntu-latest` + `xvfb`). iOS `c-archive` compiles cleanly with Xcode SDK (`iPhoneOS18.5.sdk`) but has not been run on a simulator/device yet.
- **Not a replacement for Wails/Tauri/MyGo** if you need full web ecosystems or mature 3-OS production apps today.

## Roadmap

**Done**
- Pure Go (`CGO_ENABLED=0`) AppKit driver via `purego`, zero WebView / zero helper processes
- Decoupled `platformDriver` / `hostController` backend boundary
- Focused HTML + Tailwind subset with live dark mode, `grid-cols-*`, menubar popovers, and `NSVisualEffectView` vibrancy
- Race-free `app.Dispatch`, `//go:embed ui.html` support, `--watch` / `app.RunFile` live hot reload, and `eq`/`ne`/`else if` templates
- `NSSavePanel` (`SaveFile`), `OnKey`/`OnKeyWhen`, `OnGlobalKey` (Carbon, no Accessibility permission), `OnDrop` file drag-and-drop, native `app.Menu` declarations, clipboard & native dialogs, secondary windows (`OpenWindow`), scrollable `NSTextView` `textarea`, viewport-virtualized `overflow-y-auto` lists (>24 rows), and `.app` bundler (`cmd/tailnative-bundle`)

**Next (driven by real issues & use cases)**
- 10-second demo GIF comparing TailNative vs WKWebView launch & memory

**Non-goals**
- Full browser CSS/DOM parity or JavaScript runtime
- Custom GPU widget rendering (staying on real AppKit keeps binaries ~2.5 MB and controls native)

## Development

```sh
export GOWORK=off CGO_ENABLED=0
go test -v ./...
go vet ./...
```

## License

[Apache-2.0](LICENSE)
