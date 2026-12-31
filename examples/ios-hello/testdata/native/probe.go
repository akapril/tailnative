//go:build ios && arm64 && cgo

package main

import "C"

import "strconv"
import tn "github.com/akapril/tailnative"

var probeList func(int)
var probePatch func(string, bool)

func runProbe(app *tn.App, s *state) error {
	data := &struct {
		*state
		ProbeSource, ProbeType string
		Rows                   []string
	}{s, "sf:star.fill", "text", nil}
	probePatch = func(src string, secure bool) {
		app.Dispatch(func() {
			data.ProbeSource = src
			data.ProbeType = "text"
			if secure {
				data.ProbeType = "password"
			}
		})
	}
	probeList = func(start int) {
		app.Dispatch(func() {
			data.Rows = nil
			for i := start; i < 100; i++ {
				data.Rows = append(data.Rows, strconv.Itoa(i))
			}
		})
	}
	const list = `<div id="probe-list" key="list" class="overflow-y-auto">{{range .Rows}}<button id="probe-row-{{.}}" key="{{.}}" class="h-10">{{.}}</button>{{end}}</div>`
	return app.Run("{{if .Rows}}"+list+"{{else}}"+ui+"{{end}}", data)
}

//export TNProbePatch
func TNProbePatch(path *C.char, secure C.int) {
	probePatch(C.GoString(path), secure != 0)
	tn.IOSProbeFlush()
}

//export TNProbeView
func TNProbeView(name *C.char) C.ulonglong {
	return C.ulonglong(tn.IOSProbeView(C.GoString(name)))
}

//export TNProbeID
func TNProbeID(name *C.char) C.uint {
	return C.uint(tn.IOSProbeNodeID(C.GoString(name)))
}

//export TNProbeList
func TNProbeList(first C.int) {
	probeList(int(first))
	tn.IOSProbeFlush()
}
