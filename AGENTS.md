# TailNative Engineering Rules

## 1. Core Red Lines

- Desktop core builds (`darwin`, `windows`, `linux`) stay **`CGO_ENABLED=0`**, zero WebView, and zero JS engine.
- Root package (`github.com/akapril/tailnative`) must not import `encoding/json`, `html/template`, `net/url`, or heavy third-party frameworks.
- On macOS, `otool -L` on `01-hello` must link only `/usr/lib/libSystem.B.dylib` and `/usr/lib/libresolv.9.dylib`.
- Reuse OS-native engines for rendering, text measurement, and animations instead of embedding Chromium, Skia, HarfBuzz, or FreeType.

## 2. Size & Performance Budgets

CI enforces maximum stripped artifact sizes (`-trimpath -ldflags="-s -w"`):

| Target | Budget |
| --- | ---: |
| `01-hello` (`darwin/arm64`) | `<= 3,145,728 B` (3.0 MiB) |
| `01-hello` (`windows/amd64`, `linux/amd64`) | `<= 2,800,000 B` |
| `tailnative-hello.apk` (`android/arm64-v8a`) | `<= 2,936,012 B` (2.8 MiB) |

## 3. Cross-Platform Feature Rules

- **Shared core first:** Parsing, Tailwind styling, layout, `Reconciler` diff/patch, routing, and static checks live in shared Go code; platform drivers stay thin executors.
- **Three capability tiers:**
  - **Core (all 5 OSes):** Basic widgets, events, `Reconciler` in-place updates, dark mode, `disabled`, local `<img>`, focus/scroll retention.
  - **Desktop (macOS/Windows/Linux):** `Menu`, `OnDrop`, `OnKey`/`OnKeyWhen`, `OpenWindow`, clipboard, open/save dialogs, `Alert`/`Confirm`.
  - **Platform-specific (explicit fallback):** `Menubar`, `Vibrancy`, `OnGlobalKey`, `sf:*` icons must safely no-op or degrade on unsupported OSes and be marked in `docs/api.md`.
- **Non-goals:** Full CSS/JS/Web compatibility, custom pixel-drawn UI toolkits, or bundled font/browser engines.

## 4. Definition of Done

1. Unit tests cover new core, layout, reconciler, or protocol behavior.
2. `GOWORK=off CGO_ENABLED=0 go test -count=1 ./...` passes.
3. `go vet ./...` passes for `darwin`, `windows`, and `linux` targets.
4. `docs/api.md` matrix is updated when platform behavior changes.
5. Runtime verification is reported per platform, explicitly calling out any unverified platform.

## 5. Local Verification Commands

```sh
export GOWORK=off CGO_ENABLED=0
go test -count=1 ./...
go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=linux GOARCH=amd64 go vet ./...
# Android (requires JDK 17 + ANDROID_HOME)
go run ./cmd/tailnative-android -pkg ./examples/android-hello -out dist/android/tailnative-hello.apk
# iOS (macOS + Xcode)
bash examples/ios-hello/build.sh
```
