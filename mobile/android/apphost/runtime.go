//go:build android && cgo && !tailnative_web

// Package apphost connects a regular Go main to TailNativeView.HostActivity.
// The Android builder imports it only for apps using the generated host.
package apphost

import (
	"log"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/mobile"
	"github.com/akapril/tailnative/mobile/android"
)

// Bind and frame are serialized by the Activity's main looper.
var session mobile.Session
var render func(tn.Event, bool) (*tn.Node, error)

func init() {
	tn.RegisterAndroidHost(func(app *tn.App, draw func(tn.Event, bool) (*tn.Node, error)) {
		android.BindLifecycle(app)
		render = draw
		session.Reset()
	}, wake, quit)
}

func frame(name, value string, checked bool, width, height float64, dark, full bool) string {
	if render == nil {
		log.Print("tailnative: main must call App.Run")
		return ""
	}
	if full {
		session.Reset()
	}
	root, err := render(tn.Event{Name: name, Value: value, Checked: checked}, dark)
	if err == nil {
		tn.Layout(root, width, height)
		var out string
		out, err = session.RenderTree(root)
		if err == nil {
			return out
		}
	}
	log.Printf("tailnative: render: %v", err)
	return ""
}
