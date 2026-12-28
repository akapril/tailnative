# TailNative Mobile Guide (Android & iOS)

TailNative keeps desktop builds free of `encoding/json` by placing the mobile JSON layout protocol in a separate Go package (`github.com/akapril/tailnative/mobile`).

## 1. JSON Tree Protocol (`mobile/protocol.go`)

`mobile.MarshalTree(html string, width, height float64, dark bool) (string, error)` parses HTML, runs `tailnative.Layout`, and serializes the resolved tree with packed ARGB colors (`0xAARRGGBB`).

Key `RenderNode` fields:

| Key | Type | Meaning |
| --- | --- | --- |
| `t` | `string` | Tag (`div`, `h1`–`h3`, `p`, `span`, `label`, `button`, `input`, `textarea`, `select`, `toggle`, `checkbox`, `progress`, `img`). |
| `tx`, `v`, `ph`, `ty`, `op`, `src` | `string` | Text, value, placeholder, input type, select options, image path. |
| `ck`, `dis` | `bool` | Checked and disabled states. |
| `pr` | `float64` | Progress percentage (`0..100`). |
| `x`, `y`, `w`, `h`, `pb` | `float64` | Layout rectangle and scroll bottom padding (`dp`). |
| `bg`, `bd`, `c` | `uint32` | Background, border, and foreground ARGB colors. |
| `bw`, `r`, `fs`, `fw`, `al` | number | Border width, corner radius, font size, font weight, alignment. |
| `mo`, `sy`, `wr`, `tr`, `hop`, `opac` | bool / num | Monospace, vertical scroll, wrap, truncate, opacity. |
| `ev` | `map[string]string` | Event bindings (`click`, `change`, `submit`, `toggle`). |
| `ch` | `[]RenderNode` | Visible children (hidden nodes are stripped). |

## 2. Android (`mobile/android/TailNativeView.java`)

Zero WebView, zero AndroidX. `dev.tailnative.TailNativeView` extends `FrameLayout` and renders `RenderNode` JSON directly into native Android Views:

- `TextView` (text & pill badges, `wr`/`tr`), `Button` (`RippleDrawable`), `EditText` (single-line & multiline `textarea` with focus/selection preservation), `Spinner` (`select`), `Switch` (`toggle`), `CheckBox`, tinted `ProgressBar` (`LayerDrawable`), `ImageView` (bounded `LruCache<String, Bitmap>`), and `ScrollView` (viewport virtualization when `ch.length() > 24`, `160dp` overscan).
- `setInsets(topPx, bottomPx)` returns `boolean` so Activities only call `render()` when system bar insets actually change (avoids full rebuilds during IME animations).

Minimal Activity wiring (see `examples/android-hello/src/dev/tailnative/hello/TailNativeActivity.java`):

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

*Note:* `dist/ios/TailNativeHello.app` links only UIKit, Foundation, CoreGraphics, QuartzCore, and system libs (`2.5 MB` binary, zero WebKit); physical iPhone runtime verification is pending.
