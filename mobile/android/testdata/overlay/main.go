//go:build android && cgo

// Build this isolated test APK with the normal Android toolchain.
//
//	go run ./cmd/tailnative-android -pkg ./mobile/android/testdata/overlay -id dev.tailnative.overlaycheck -out /tmp/tn-check/check.apk
//
// Launch .TailNativeActivity and check its OverlayCheck log. The Activity
// supplies fixed wire snapshots to the real renderer without a JNI bridge.
package main

import "C"

func main() {}
