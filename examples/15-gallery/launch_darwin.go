//go:build !ios && !tailnative_web

package main

import "runtime"

// Reading the network before App.Run can move the main goroutine off
// the startup thread. AppKit needs that thread even after blocking I/O.
func init() {
	runtime.LockOSThread()
}
