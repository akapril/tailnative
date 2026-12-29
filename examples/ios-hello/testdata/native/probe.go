//go:build ios && arm64 && cgo

package main

import "C"

import tn "github.com/akapril/tailnative"

var probePatch func(string, bool)

func runProbe(app *tn.App, s *state) error {
	data := &struct {
		*state
		ProbeSource, ProbeType string
	}{s, "sf:star.fill", "text"}
	probePatch = func(src string, secure bool) {
		app.Dispatch(func() {
			data.ProbeSource = src
			data.ProbeType = "text"
			if secure {
				data.ProbeType = "password"
			}
		})
	}
	return app.Run(ui, data)
}

//export TNProbePatch
func TNProbePatch(path *C.char, secure C.int) {
	probePatch(C.GoString(path), secure != 0)
}

//export TNProbeView
func TNProbeView(name *C.char) C.ulonglong {
	return C.ulonglong(tn.IOSProbeView(C.GoString(name)))
}

//export TNProbeID
func TNProbeID(name *C.char) C.uint {
	return C.uint(tn.IOSProbeNodeID(C.GoString(name)))
}
