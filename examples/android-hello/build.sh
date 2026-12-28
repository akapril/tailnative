#!/usr/bin/env bash
set -euo pipefail

SCRIPT_DIR="$(cd "$(dirname "$0")" && pwd)"
REPO_ROOT="$(cd "$SCRIPT_DIR/../.." && pwd)"
SDK="${ANDROID_HOME:-${ANDROID_SDK_ROOT:-/Volumes/akapril/software/android/sdk}}"
NDK="${ANDROID_NDK_HOME:-$SDK/ndk/27.0.12077973}"
BT="${BUILD_TOOLS:-$SDK/build-tools/35.0.0}"
PLATFORM="${ANDROID_PLATFORM:-$SDK/platforms/android-35/android.jar}"
case "$(uname -s)" in
  Darwin*) HOST_TAG="darwin-x86_64" ;;
  Linux*)  HOST_TAG="linux-x86_64" ;;
  *) echo "Unsupported host OS: $(uname -s)" >&2; exit 1 ;;
esac
CC="${ANDROID_CC:-$NDK/toolchains/llvm/prebuilt/$HOST_TAG/bin/aarch64-linux-android35-clang}"
OUT="$REPO_ROOT/dist/android"
WORK="$OUT/work"

rm -rf "$WORK"
mkdir -p "$WORK/lib/arm64-v8a" "$WORK/classes" "$WORK/dex"

echo "[1/5] Building libtailnative.so (Go arm64-v8a, c-shared)..."
(cd "$REPO_ROOT" && GOWORK=off GOOS=android GOARCH=arm64 CGO_ENABLED=1 CC="$CC" \
  go build -trimpath -ldflags="-s -w" -buildmode=c-shared -o "$WORK/lib/arm64-v8a/libtailnative.so" ./examples/android-hello)
rm -f "$WORK/lib/arm64-v8a/libtailnative.h"

echo "[2/5] Compiling TailNativeView + TailNativeActivity..."
javac --release 11 -cp "$PLATFORM" -d "$WORK/classes" \
  "$REPO_ROOT/mobile/android/TailNativeView.java" \
  "$SCRIPT_DIR/src/dev/tailnative/hello/TailNativeActivity.java"

echo "[3/5] Converting bytecode with d8..."
"$BT/d8" --min-api 26 --lib "$PLATFORM" --output "$WORK/dex" \
  "$WORK/classes/dev/tailnative/"*.class \
  "$WORK/classes/dev/tailnative/hello/"*.class

echo "[4/5] Packaging APK with aapt2 + zipalign..."
"$BT/aapt2" link -I "$PLATFORM" \
  --manifest "$SCRIPT_DIR/AndroidManifest.xml" \
  -o "$WORK/base.apk"

(cd "$WORK/dex" && zip -q "$WORK/base.apk" classes.dex)
(cd "$WORK" && zip -q -0 "$WORK/base.apk" lib/arm64-v8a/libtailnative.so)
"$BT/zipalign" -f 4 "$WORK/base.apk" "$WORK/aligned.apk"

echo "[5/5] Signing debug APK..."
KEYSTORE="$OUT/debug.keystore"
if [ ! -f "$KEYSTORE" ]; then
  keytool -genkeypair -v -keystore "$KEYSTORE" -storepass android -alias androiddebugkey \
    -keypass android -keyalg RSA -keysize 2048 -validity 10000 \
    -dname "CN=TailNative,O=TailNative,C=US" >/dev/null 2>&1
fi

"$BT/apksigner" sign --ks "$KEYSTORE" --ks-pass pass:android --key-pass pass:android \
  --out "$OUT/tailnative-hello.apk" "$WORK/aligned.apk"

ls -lh "$OUT/tailnative-hello.apk" "$WORK/lib/arm64-v8a/libtailnative.so"
echo "APK_OK: $OUT/tailnative-hello.apk"
