package tailnative

import (
	"flag"
	"os"
	"sync"
)

// Event describes a user interaction emitted by a native control.
type Event struct {
	Name    string
	Value   string
	Checked bool
}

// Handler handles a named template event (on:click, on:change, on:toggle, on:submit).
type Handler func(Event)

// App owns one native window bound to an HTML/Tailwind-subset template.
type App struct {
	title     string
	width     float64
	height    float64
	handlers  map[string]Handler
	tpl       string
	data      any
	darkMode  string // "auto", "dark", "light"
	bench     bool
	shotPath  string
	shotDelay int

	mu            sync.Mutex
	updatePending bool
	queue         []func()
	wakeFn        func()
	pickerFn      func(title string, dir bool) string
}

// New creates an application window with the given title and initial size (points).
func New(title string, width, height float64) *App {
	return &App{
		title:    title,
		width:    width,
		height:   height,
		handlers: map[string]Handler{},
		darkMode: "auto",
	}
}

// On registers a callback for a named event attribute in the template.
func (a *App) On(name string, fn Handler) *App {
	a.handlers[name] = fn
	return a
}

// Update schedules a thread-safe re-render on the UI thread.
func (a *App) Update() {
	a.mu.Lock()
	a.updatePending = true
	wake := a.wakeFn
	a.mu.Unlock()
	if wake != nil {
		wake()
	}
}

// Dispatch runs fn on the UI thread and then re-renders the view.
// Use this from background goroutines to mutate state without data races.
func (a *App) Dispatch(fn func()) {
	a.mu.Lock()
	if fn != nil {
		a.queue = append(a.queue, fn)
	}
	a.updatePending = true
	wake := a.wakeFn
	a.mu.Unlock()
	if wake != nil {
		wake()
	}
}

func (a *App) drainQueue() bool {
	a.mu.Lock()
	q := a.queue
	a.queue = nil
	pending := a.updatePending
	a.updatePending = false
	a.mu.Unlock()
	for _, fn := range q {
		fn()
	}
	return pending || len(q) > 0
}

// PickFolder opens a native folder selection dialog and returns "" if canceled.
func (a *App) PickFolder(title string) string {
	a.mu.Lock()
	fn := a.pickerFn
	a.mu.Unlock()
	if fn == nil {
		return ""
	}
	return fn(title, true)
}

// PickFile opens a native file selection dialog and returns "" if canceled.
func (a *App) PickFile(title string) string {
	a.mu.Lock()
	fn := a.pickerFn
	a.mu.Unlock()
	if fn == nil {
		return ""
	}
	return fn(title, false)
}

func (a *App) renderTree(dark bool) (*Node, error) {
	rendered, err := renderTemplate(a.tpl, a.data)
	if err != nil {
		return nil, err
	}
	return ParseHTML(rendered, dark)
}

// Run parses the template, opens the native window, and enters the OS event loop.
func (a *App) Run(tpl string, data any) error {
	fs := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	dark := fs.Bool("dark", false, "force dark appearance")
	light := fs.Bool("light", false, "force light appearance")
	bench := fs.Bool("bench", false, "print READY pid=<pid> and exit when stdin closes")
	shot := fs.String("screenshot", "", "capture window screenshot to path and exit")
	shotDelay := fs.Int("screenshot-delay-ms", 250, "delay before screenshot capture")
	_ = fs.Parse(os.Args[1:])

	if *dark {
		a.darkMode = "dark"
	} else if *light {
		a.darkMode = "light"
	}
	a.bench = *bench
	a.shotPath = *shot
	a.shotDelay = *shotDelay

	a.tpl = tpl
	a.data = data
	return a.runPlatform()
}
