// Package android connects a single TailNativeView.HostActivity to Go.
package android

import (
	"sync"

	"github.com/akapril/tailnative"
)

// MaxStateBytes limits this host's contribution to the Activity state Bundle.
// Empty or larger snapshots are omitted. Store durable data separately.
const MaxStateBytes = 64 << 10

type lifecycleHost struct {
	mu                      sync.Mutex
	app                     *tailnative.App
	resumed, dark, hasTheme bool
}

var activity lifecycleHost

// BindLifecycle directs HostActivity callbacks to app. Call it from init
// before the first Activity is created. Pass nil to detach the app.
func BindLifecycle(app *tailnative.App) {
	activity.mu.Lock()
	defer activity.mu.Unlock()
	activity.app = app
	activity.resumed = false
	activity.hasTheme = false
}

// Called on the Activity thread. Never hold a bridge lock during user code.
func (h *lifecycleHost) update(resumed, dark bool) {
	h.mu.Lock()
	app := h.app
	themeChanged := h.hasTheme && h.dark != dark
	activeChanged := h.resumed != resumed
	h.resumed, h.dark, h.hasTheme = resumed, dark, true
	h.mu.Unlock()
	if app == nil {
		return
	}
	if themeChanged {
		app.TriggerThemeChange(dark)
	}
	if activeChanged {
		if resumed {
			app.TriggerResume()
		} else {
			app.TriggerPause()
		}
	}
}

func (h *lifecycleHost) boundApp() *tailnative.App {
	h.mu.Lock()
	defer h.mu.Unlock()
	return h.app
}

func (h *lifecycleHost) save() string {
	if app := h.boundApp(); app != nil {
		if s := app.SaveState(); len(s) <= MaxStateBytes {
			return s
		}
	}
	return ""
}

func (h *lifecycleHost) restore(s string) {
	if app := h.boundApp(); app != nil && s != "" && len(s) <= MaxStateBytes {
		app.RestoreState(s)
	}
}
