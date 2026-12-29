#!/usr/bin/env bash
# Run the native assertions on an isolated simulator. Never reuse an open device.
set -euo pipefail

here="$(cd "$(dirname "$0")" && pwd)"
bundle_id=dev.tailnative.ios.probe
build_log="$(mktemp)"
device=""
cleanup() {
    if [[ -n "$device" ]]; then
        xcrun simctl shutdown "$device" >/dev/null 2>&1 || true
        xcrun simctl delete "$device"
    fi
    rm -f "$build_log"
}
trap cleanup EXIT

PROBE_BUNDLE_ID="$bundle_id" bash "$here/build.sh" iphonesimulator | tee "$build_log"
app="$(sed -n 's/^PROBE_BUILT //p' "$build_log")"
test -f "$app/Info.plist"
codesign --force --sign - --timestamp=none "$app"

# simctl chooses the newest installed iOS runtime supporting this model.
device="$(xcrun simctl create "TailNative-$$" com.apple.CoreSimulator.SimDeviceType.iPhone-13)"
echo "Starting UIKit checks on $device"
xcrun simctl bootstatus "$device" -b
xcrun simctl install "$device" "$app"
xcrun simctl launch "$device" "$bundle_id"
data="$(xcrun simctl get_app_container "$device" "$bundle_id" data)"
report="$data/Documents/tn-probe.txt"
for ((i=0; i<60; i++)); do
    if [[ -f "$report" ]] && grep -Eq '^TN_PROBE (PASS|FAIL|FILE_ERROR) ' "$report"; then
        break
    fi
    sleep 1
done
if [[ ! -s "$report" ]]; then
    echo 'UIKit did not produce a test report within 60 seconds.' >&2
    exit 1
fi
cat "$report"
python3 "$here/verify.py" "$app" "$report"
