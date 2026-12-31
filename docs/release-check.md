# Local checks for v0.4.0

The local measurements below cover `acc096c` on 2026-12-29. Its [four hosted platform jobs](https://github.com/akapril/tailnative/actions/runs/52463315700) passed. Later commits add the repeatable Win32 and UIKit checks described below. See [CI](https://github.com/akapril/tailnative/actions/workflows/ci.yml) for the result on each revision.

## What to try

Run `CGO_ENABLED=0 go run ./examples/15-gallery` from the repository root. The [Gallery guide](../examples/15-gallery/) maps 38 live examples to their Go handlers. [Triage](../examples/05-triage/) exercises shared GUI and CLI operations. [Flow](../examples/14-flow/) combines a node editor, two graph layouts, charts and local persistence.

## Stability checks

| Area | Check and result |
| --- | --- |
| Patch order | The former stream failed 1,080 of 4,225 sequential replays across all ordered subsets of four keys. [The regression test](../reconcile_order_test.go) now passes all pairs. It checks the result after actually applying the operations. A single rotation in either direction takes one move. |
| Input identity | Plain and secure fields use different native input types. Both root and nested changes now remount the field. Compatible controls can retain focus. |
| Templates | [Tests](../template_safety_test.go) cover apostrophes in quoted attributes, duplicate `else` branches, incompatible map keys, private fields, nil embedded pointers and cyclic pointer chains. Templates should refer to exported Go fields. |
| Measurements | In-flight text results cannot populate a new measurer's cache. Cached text owns a small copy so a short span does not hold its source document in memory. |
| Desktop lifetimes | AppKit limits cached colors and fonts, releases closed child windows and keeps editor shortcuts local. GTK frees owned strings and handles switch signals with the right arguments. Win32 retires child references during window destruction. |
| Mobile frames | [Session](mobile.md#incremental-updates) advances only after successful encoding. The Android adapter retries a failed full request as a fresh tree. Device tests cover invalid JSON, new events on reused controls, indexed insertion, moved inputs, nested views and offscreen rows. |
| Optional web preview | Event handlers may change the window title or size without holding the notification lock. A race test exercises dispatch and rendering together. |

## Native coverage

| Platform | Evidence for this revision |
| --- | --- |
| macOS arm64 | AppKit exercised all 38 previews in both themes, including template view and reset. Native clicks and editing covered the chart, dialogs, toast undo, popover, context menu, command search and fields. The bundled Gallery passed ad hoc signature verification and reached `READY`. |
| Linux arm64 | GTK3 under Xvfb started and exited all 38 examples in both themes, 76 runs in total. Interactions included sorting, paging, list scrolling, tree selection, date and choice controls, error correction, canceling a dialog, template inspection and search. Linux amd64 was cross-built. |
| Windows amd64 and arm64 | Cross-builds and vet passed. The amd64 test executables compiled. For native controls and window teardown, see the later Win32 job. Scaled displays and IME behavior need a separate desktop run. |
| Android arm64 | An isolated renderer test app passed on Pixel 6a and was uninstalled. Hello and TailNotes APKs built and passed signature verification. Gallery itself targets desktops. |
| iOS arm64 | Built the unsigned Hello app and compiled host tests with the iPhone SDK. Image clearing was also checked with a test double. Physical-device testing is pending for this revision. |

An AppKit stress probe changed styles over 1,800 cycles. Before the cache change it retained 28,800 color entries and 1,800 font entries. After the change those counts stayed within 512 and 128. In a separate fixed-style run, resident memory was 76,944 KiB at cycle 300 and 80,080 KiB at cycle 3,600. The recorded binding counts returned to one root view, zero clip observers and zero secondary windows. The run does not establish a constant memory footprint.

## Repeating native UI checks

On a Windows desktop, run the following PowerShell commands to exercise the Win32 message loop. The test reorders two fields, verifies the native selection, focus and text, switches ordinary and secure edit controls, then closes four secondary windows. The CI job requires the named test to pass and rejects a skip.

```powershell
$env:CGO_ENABLED = '0'
$env:GOWORK = 'off'
$env:TN_WINDOWS_NATIVE = '1'
go test -count=1 -timeout=60s -v -run '^TestWindowsNativeUI$' .
```

On Apple Silicon with Xcode and a compatible iOS simulator runtime, use the following command. It creates a temporary iPhone 13 simulator, runs [38 checks on iOS 17+ and 35 on iOS 15–16](../examples/ios-hello/testdata/native/verify.py) on UIKit controls in the Hello example, verifies the exact trace and deletes that simulator on exit.

```sh
bash examples/ios-hello/testdata/native/simulator.sh
```

The probe exercises four-edge safe areas, bounds changes, Dynamic Type on iOS 17+, text edits, cursor retention, image replacement and clearing, secure input, stale events, submit, toggling, reset, a bounded list window, button reuse and scroll anchoring. A Go overlay adds test bindings without changing the production driver. For a device build, run `bash examples/ios-hello/testdata/native/build.sh iphoneos` and sign the resulting test bundle with its own development profile. Pass the app path and its `Documents/tn-probe.txt` to `verify.py`. These tests deliver events directly to native controls. Physical touch, IME composition and visual appearance still require a separate device check.

## Display scaling checks

These checks cover the local P3 changes, separately from the historical measurements above.

- AppKit exercised additional safe-area insets on a native view and a label resized at 1.5×. Moving a visible window between Retina and non-Retina displays remains unverified.
- On Linux amd64, run `GDK_SCALE=2 xvfb-run -a go test -count=1 -run '^TestGTKNativeTextScale$' .` and repeat at 1×. Both passed with process-local GTK text DPI changes at 144, 192 and 96.
- On Windows, run `go test -count=1 -run '^TestWinDisplayChangesPreserveMountedControls$' .`. The hidden-window test cross-compiled. Native execution and dragging windows between monitors remain pending.
- The [Android probe](../mobile/android/testdata/viewport/) passed on Pixel 6a with injected system bar, cutout and IME insets, 2× text and a density change. It checks native selection and composition. Real keyboard transitions and the API 26–29 fallback remain unverified.
- The iPhone 13 simulator passed 38 checks on iOS 18.5, including swapped controller dimensions and an accessibility text category. Physical rotation, hardware and the iOS 15–16 fallback remain unverified.

## Size budgets

Desktop builds used `-trimpath -ldflags="-s -w"`. The Android limit applies to the Hello APK. Gallery measurements are informational.

| Target | Hello bytes | Budget bytes | Gallery executable bytes |
| --- | ---: | ---: | ---: |
| macOS arm64 | 2,760,290 | 3,145,728 | 3,421,490 |
| Windows amd64 | 2,343,424 | 2,800,000 | 3,084,800 |
| Linux amd64 | 2,314,532 | 2,800,000 | 3,043,620 |
| Android arm64 | 2,519,567 | 2,936,012 | — |

TailNotes measured 2,650,609 bytes as an APK. The unsigned iOS Hello executable measured 2,760,928 bytes. Both macOS Hello and Gallery linked only `libSystem.B.dylib` and `libresolv.9.dylib` in `otool -L`.

## Startup and idle memory

Measured on Apple M4, macOS 15.8.3 and Go 1.25.0. [compare.py](../bench/compare.py) measures process start until `READY`, one initial launch followed by 20 warm launches per executable. Idle memory is the mean of eight samples after a three-second settling period. RSS includes shared pages. The first launch depends on the local system cache and signing checks.

| App | Initial ms | Warm P50 ms | Warm P95 ms | Physical footprint MiB | RSS MiB |
| --- | ---: | ---: | ---: | ---: | ---: |
| Hello rebuilt from `f07eb74` | 428.34 | 112.32 | 124.50 | 20.50 | 68.87 |
| Hello after fixes | 148.69 | 113.36 | 122.60 | 18.00 | 60.21 |
| Gallery | 159.54 | 135.69 | 154.51 | 25.00 | 85.32 |

Hello grew by 16,912 bytes. The warm median changed by 1.04 ms in this run. All three runs reported zero WebKit helpers. These are local samples and should be repeated on comparable hardware before drawing a performance trend.

## Repeatable checks

```sh
export GOWORK=off CGO_ENABLED=0
go test -count=1 ./...
go test -count=1 -tags tailnative_web ./...
CGO_ENABLED=1 go test -race -count=1 ./...
CGO_ENABLED=1 go test -race -count=1 -tags tailnative_web .
go run ./cmd/tailnative-check
GOOS=darwin GOARCH=arm64 go vet ./...
GOOS=windows GOARCH=amd64 go vet ./...
GOOS=linux GOARCH=amd64 go vet ./...
```

All commands above passed locally. The checker scanned 18 example directories. The first complete program in each of 22 Go guides compiled and ran, including 20 GUI smoke launches and two console programs. An additional coverage run measured 73.2% of statements across packages and 89.5% for Gallery. The downloaded Go toolchain lacked `covdata`, so this run used a temporary tool directory with `cmd/covdata` built from the same Go sources.

On Linux with GTK3 and Xvfb installed, run `xvfb-run -a go test -count=1 -run '^TestGTKNative' .` for the native switch, checkbox, text scale and list tests. The [workflow](../.github/workflows/ci.yml) includes this step, the web race check and a Gallery launch on each desktop platform. See the [roadmap](roadmap.md) for remaining work on accessibility and additional device tests.
