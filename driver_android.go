//go:build android && !tailnative_web

package tailnative

import "fmt"

type androidDriver struct{}

func newPlatformDriver() platformDriver { return androidDriver{} }

// RegisterAndroidHost is used by the generated Android entry point before
// main runs. The host calls render on the Activity thread. An empty event
// requests a frame without invoking an application handler.
func RegisterAndroidHost(bind func(*App, func(Event, bool) (*Node, error)), wake, quit func()) {
	androidHost.bind, androidHost.wake, androidHost.quit = bind, wake, quit
}

var androidHost struct {
	bind       func(*App, func(Event, bool) (*Node, error))
	wake, quit func()
}

func (androidDriver) run(host hostController) error {
	if androidHost.bind == nil {
		return fmt.Errorf("tailnative: build this Go application with tailnative-android")
	}
	app := host.(*App)
	app.attachCallbacks(hostCallbacks{wake: androidHost.wake, quit: androidHost.quit})
	androidHost.bind(app, app.mobileFrame)
	return nil
}
