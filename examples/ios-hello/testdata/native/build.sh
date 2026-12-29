#!/usr/bin/env bash
# Cross-compile only. The caller chooses where to install and run the app.
set -euo pipefail
HERE="$(cd "$(dirname "$0")" && pwd -P)"
ROOT="$(cd "$HERE/../../../.." && pwd -P)"
MODE="${1:-iphonesimulator}"
case "$MODE" in
  iphoneos)        TARGET=arm64-apple-ios15.0;           PLATFORM=IOS ;;
  iphonesimulator) TARGET=arm64-apple-ios15.0-simulator; PLATFORM=IOSSIMULATOR ;;
  *) echo "Expected iphoneos or iphonesimulator" >&2; exit 2 ;;
esac

SDK="$(xcrun --sdk "$MODE" --show-sdk-path)"
TMP="${TMPDIR:-/tmp}"
OUT="$(mktemp -d "${TMP%/}/tn-uikit-$MODE.XXXXXXXX")"
APP="$OUT/TNProbe.app"
mkdir "$APP"
python3 -B "$HERE/overlay.py" "$OUT" "${PROBE_BUNDLE_ID:-dev.tailnative.ios.probe}"

cd "$ROOT"
FLAGS="-target $TARGET -isysroot $SDK"
GOWORK=off GOOS=ios GOARCH=arm64 CGO_ENABLED=1 CGO_CFLAGS="$FLAGS" CGO_LDFLAGS="$FLAGS" \
  go build -mod=readonly -trimpath -overlay "$OUT/overlay.json" -ldflags="-s -w" \
    -buildmode=c-archive -o "$OUT/libtailnative.a" ./examples/ios-hello
xcrun --sdk "$MODE" clang -target "$TARGET" -isysroot "$SDK" -fobjc-arc -I"$HERE" -I"$OUT" \
  -framework UIKit -framework Foundation -framework CoreGraphics -framework QuartzCore -lresolv \
  -o "$APP/TNProbe" "$OUT/probe_host.m" "$OUT/libtailnative.a"

plutil -lint "$APP/Info.plist"
xcrun lipo "$APP/TNProbe" -verify_arch arm64
xcrun vtool -show-build "$APP/TNProbe" | grep -E "platform[[:space:]]+$PLATFORM$"
echo "PROBE_BUILT $APP"
