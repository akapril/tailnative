// This test app checks Dispatch before mount, from a worker, and inside Dispatch.
package main

import (
	"github.com/akapril/tailnative"
	"github.com/ebitengine/purego/objc"
)

func onMainThread() bool {
	return objc.Send[bool](objc.ID(objc.GetClass("NSThread")), objc.RegisterName("isMainThread"))
}

func main() {
	app := tailnative.New("Dispatch", 390, 844)
	state := &struct{ Text string }{"not mounted"}
	app.Dispatch(func() {
		if onMainThread() {
			state.Text = "mounted"
		}
	})
	if err := app.Run(`<div><span>{{.Text}}</span></div>`, state); err != nil {
		panic(err)
	}
	if state.Text != "mounted" {
		return
	}
	go func() {
		if onMainThread() {
			return
		}
		app.Dispatch(func() {
			if !onMainThread() {
				return
			}
			returned := false
			app.Dispatch(func() {
				if returned && onMainThread() {
					state.Text = "dispatched"
				}
			})
			returned = true
		})
	}()
}
