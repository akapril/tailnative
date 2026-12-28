//go:build !ios && !tailnative_web

package main

import "runtime"

// Loading a large board before App.Run can move the main goroutine off
// the startup thread. AppKit needs that thread even after blocking I/O.
func init() {
	runtime.LockOSThread()
}
