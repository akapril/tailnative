#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SDK="$(xcrun --sdk iphoneos --show-sdk-path)"
OUT="$REPO_ROOT/dist/ios"
WORK="$OUT/work"
APP="$OUT/TailNativeHello.app"

rm -rf "$WORK" "$APP"
mkdir -p "$WORK" "$APP"

echo "[1/3] Building libtailnative.a (Go ios/arm64, c-archive)..."
(cd "$REPO_ROOT" && GOWORK=off GOOS=ios GOARCH=arm64 CGO_ENABLED=1 \
  CGO_CFLAGS="-isysroot $SDK -miphoneos-version-min=15.0" \
  CGO_LDFLAGS="-isysroot $SDK -miphoneos-version-min=15.0" \
  go build -trimpath -ldflags="-s -w" -buildmode=c-archive -o "$WORK/libtailnative.a" ./examples/ios-hello)

echo "[2/3] Compiling & linking ObjC UIKit host..."
xcrun --sdk iphoneos clang \
  -arch arm64 -isysroot "$SDK" -miphoneos-version-min=15.0 \
  -fobjc-arc -framework UIKit -framework Foundation -framework CoreGraphics \
  -framework QuartzCore -lresolv \
  -o "$APP/TailNativeHello" "$SCRIPT_DIR/main.m" "$WORK/libtailnative.a"

cp "$SCRIPT_DIR/Info.plist" "$APP/Info.plist"

echo "[3/3] Signing bundle..."
if [ -n "${IOS_SIGN_IDENTITY:-}" ]; then
  if [ -n "${IOS_PROVISION_PROFILE:-}" ]; then
    cp "$IOS_PROVISION_PROFILE" "$APP/embedded.mobileprovision"
  fi
  codesign --force --sign "$IOS_SIGN_IDENTITY" --timestamp=none "$APP"
else
  echo "  (unsigned: set IOS_SIGN_IDENTITY and IOS_PROVISION_PROFILE for physical iPhone install)"
fi

ls -lh "$APP/TailNativeHello" "$WORK/libtailnative.a"
echo "IOS_APP_OK: $APP"
