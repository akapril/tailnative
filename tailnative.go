package tailnative

import (
	"flag"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
)

// Event describes a user interaction emitted by a native control.
type Event struct {
	Name    string
	Value   string
	Checked bool
}

// Handler handles a named template event (on:click, on:contextmenu, on:change, on:toggle, on:submit).
type Handler func(Event)

type keyBinding struct {
	active func() bool
	fn     Handler
}

// Menu declares a native top-level menu in the application menu bar.
type Menu struct {
	Title string
	Items []MenuItem
}

// MenuItem declares one item inside a native menu.
// Leaving Title empty inserts a separator line.
// Shortcut is a key equivalent for Command+<key> on macOS or Ctrl+<key> on Windows/Linux (e.g. "o", "s", "n", ",").
type MenuItem struct {
	Title    string
	Shortcut string
	OnClick  func()
}

// Window represents a secondary native window opened via App.OpenWindow.
// All methods are safe to call from any goroutine.
type Window struct {
	app *App
}

// Update schedules a thread-safe re-render of the app and its open windows.
func (w *Window) Update() {
	if w != nil && w.app != nil {
		w.app.Update()
	}
}

// Close closes this secondary window without quitting the main application.
func (w *Window) Close() {
	if w == nil || w.app == nil {
		return
	}
	w.app.Dispatch(func() {
		w.app.mu.Lock()
		fn := w.app.closeWinFn
		w.app.mu.Unlock()
		if fn != nil {
			fn(w)
		}
	})
}

// SetTitle updates the title bar text of this secondary window.
func (w *Window) SetTitle(title string) {
	if w == nil || w.app == nil {
		return
	}
	w.app.Dispatch(func() {
		w.app.mu.Lock()
		fn := w.app.subTitleFn
		w.app.mu.Unlock()
		if fn != nil {
			fn(w, title)
		}
	})
}

// App owns one main native window and optional secondary windows bound to HTML/Tailwind-subset templates.
type App struct {
	title       string
	width       float64
	height      float64
	minWidth    float64
	minHeight   float64
	handlers    map[string]Handler
	keyHandlers map[string]keyBinding
	globalKeys  []globalKeyBinding
	dropHandler func(paths []string)
	menus       []Menu
	tpl         string
	compiler    func(string) (string, error)
	data       any
	darkMode   string // "auto", "dark", "light"
	menubar    bool
	mbIcon     string
	mbTitle    string
	vibrancy   bool
	bench      bool
	shotPath   string
	shotDelay  int
	watchPath  string

	mu            sync.Mutex
	updatePending bool
	hasPendingTpl bool
	pendingTpl    string
	queue         []func()
	wakeFn      func()
	pickerFn    func(title string, dir bool) string
	saveFn      func(title, defaultName string) string
	mbTitleFn   func(title string)
	winTitleFn  func(title string)
	resizeFn    func(w, h float64)
	copyTextFn  func(text string)
	pasteFn     func() string
	alertFn     func(title, msg string)
	confirmFn   func(title, msg string) bool
	openWinFn   func(spec *subWindowSpec)
	closeWinFn  func(w *Window)
	subTitleFn  func(w *Window, title string)
	pendingWins []*subWindowSpec
	quitFn      func()
	lifecycle   lifecycleHooks
}

// New creates an application window with the given title and initial size (points).
func New(title string, width, height float64) *App {
	return &App{
		title:       title,
		width:       width,
		height:      height,
		handlers:    map[string]Handler{},
		keyHandlers: map[string]keyBinding{},
		darkMode:    "auto",
	}
}

// On registers a callback for a named event attribute in the template.
func (a *App) On(name string, fn Handler) *App {
	a.handlers[name] = fn
	return a
}

// OnKey registers a window-level keyboard shortcut callback (e.g. "space", "1", "z").
// Shortcuts are ignored while a text input or textarea has editing focus.
func (a *App) OnKey(key string, fn Handler) *App {
	return a.OnKeyWhen(key, nil, fn)
}

// OnKeyWhen registers a conditional keyboard shortcut callback. When active returns false,
// the event is NOT consumed and no re-render occurs.
func (a *App) OnKeyWhen(key string, active func() bool, fn Handler) *App {
	k := strings.ToLower(strings.TrimSpace(key))
	if k != "" && fn != nil {
		a.keyHandlers[k] = keyBinding{active: active, fn: fn}
	}
	return a
}

// OnGlobalKey registers a system-wide global hotkey (e.g. "cmd+shift+space",
// "ctrl+opt+k", "cmd+shift+f1"). Currently implemented on macOS via Carbon
// RegisterEventHotKey, which requires no Accessibility permission.
func (a *App) OnGlobalKey(spec string, fn func()) *App {
	s := strings.TrimSpace(spec)
	if s != "" && fn != nil {
		a.globalKeys = append(a.globalKeys, globalKeyBinding{spec: s, fn: fn})
	}
	return a
}

// OnDrop registers a callback invoked when the user drops one or more files or
// folders onto the application window.
func (a *App) OnDrop(fn func(paths []string)) *App {
	a.dropHandler = fn
	return a
}

// Menu appends a custom native menu to the application menu bar
// (macOS menu bar, Windows HMENU, or Linux GtkMenuBar).
func (a *App) Menu(title string, items ...MenuItem) *App {
	copied := make([]MenuItem, len(items))
	copy(copied, items)
	a.menus = append(a.menus, Menu{Title: title, Items: copied})
	return a
}

func (a *App) dispatchKey(key string) bool {
	kb, ok := a.keyHandlers[strings.ToLower(key)]
	if !ok || kb.fn == nil {
		return false
	}
	if kb.active != nil && !kb.active() {
		return false
	}
	kb.fn(Event{Name: strings.ToLower(key)})
	return true
}

func splitSelectOptions(raw string) []string {
	sep := "|"
	if strings.Contains(raw, "\n") {
		sep = "\n"
	}
	var out []string
	for _, opt := range strings.Split(raw, sep) {
		opt = strings.TrimSpace(opt)
		if opt != "" {
			out = append(out, opt)
		}
	}
	return out
}

// Menubar configures the app as a macOS status bar popover utility.
// icon accepts an SF Symbol name prefixed with "sf:" (e.g. "sf:cpu.fill").
func (a *App) Menubar(icon, title string) *App {
	a.menubar = true
	a.mbIcon = icon
	a.mbTitle = title
	return a
}

// Vibrancy enables macOS frosted-glass NSVisualEffectView behind the window/popover.
func (a *App) Vibrancy(enabled bool) *App {
	a.vibrancy = enabled
	return a
}

// Watch enables live hot reload from path when the file changes on disk.
// Can also be passed at runtime via --watch <path>.
func (a *App) Watch(path string) *App {
	a.watchPath = path
	return a
}

// MinSize constrains the minimum content size (points) for a resizable window.
func (a *App) MinSize(width, height float64) *App {
	a.minWidth = width
	a.minHeight = height
	return a
}

// SetTitle updates the native window title bar text.
func (a *App) SetTitle(title string) {
	a.mu.Lock()
	a.title = title
	fn := a.winTitleFn
	a.mu.Unlock()
	if fn != nil {
		fn(title)
	}
}

// Resize updates the native window content size (points).
func (a *App) Resize(width, height float64) {
	if width <= 0 || height <= 0 {
		return
	}
	a.mu.Lock()
	a.width = width
	a.height = height
	fn := a.resizeFn
	a.mu.Unlock()
	if fn != nil {
		fn(width, height)
	}
}

// CopyText writes plain UTF-8 text to the system clipboard.
func (a *App) CopyText(text string) {
	a.mu.Lock()
	fn := a.copyTextFn
	a.mu.Unlock()
	if fn != nil {
		fn(text)
	}
}

// PasteText reads plain UTF-8 text from the system clipboard.
func (a *App) PasteText() string {
	a.mu.Lock()
	fn := a.pasteFn
	a.mu.Unlock()
	if fn == nil {
		return ""
	}
	return fn()
}

// Alert shows a native modal informational dialog.
func (a *App) Alert(title, message string) {
	a.mu.Lock()
	fn := a.alertFn
	a.mu.Unlock()
	if fn != nil {
		fn(title, message)
	}
}

// OpenWindow opens a secondary native window with its own template and state.
// Event handlers are shared with the parent App. Calling OpenWindow before Run
// queues it to open at launch. Calling it after Run opens it on the UI thread.
// If a registered template compiler fails, OpenWindow reports the error to
// stderr and returns nil without opening or queueing a window.
func (a *App) OpenWindow(title string, width, height float64, tpl string, data any) *Window {
	tpl, err := a.compile(tpl)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[tailnative] cannot open %q: %v\n", title, err)
		return nil
	}
	w := &Window{app: a}
	spec := &subWindowSpec{
		title:  title,
		width:  width,
		height: height,
		tpl:    tpl,
		data:   data,
		handle: w,
	}
	a.mu.Lock()
	openFn := a.openWinFn
	if openFn == nil {
		a.pendingWins = append(a.pendingWins, spec)
		a.mu.Unlock()
		return w
	}
	a.mu.Unlock()
	a.Dispatch(func() { openFn(spec) })
	return w
}

// Confirm shows a native modal OK/Cancel dialog and returns true when confirmed.
func (a *App) Confirm(title, message string) bool {
	a.mu.Lock()
	fn := a.confirmFn
	a.mu.Unlock()
	if fn == nil {
		return false
	}
	return fn(title, message)
}

// SetMenubarTitle updates the text next to the menu bar status icon.
func (a *App) SetMenubarTitle(title string) {
	a.mu.Lock()
	a.mbTitle = title
	fn := a.mbTitleFn
	a.mu.Unlock()
	if fn != nil {
		fn(title)
	}
}

// Quit closes the application event loop cleanly.
func (a *App) Quit() {
	a.mu.Lock()
	fn := a.quitFn
	a.mu.Unlock()
	if fn != nil {
		fn()
	}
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

// SaveFile opens a native save dialog and returns "" if canceled.
func (a *App) SaveFile(title, defaultName string) string {
	a.mu.Lock()
	fn := a.saveFn
	a.mu.Unlock()
	if fn == nil {
		return ""
	}
	return fn(title, defaultName)
}

func (a *App) queueReload(next string) {
	a.mu.Lock()
	a.pendingTpl = next
	a.hasPendingTpl = true
	a.updatePending = true
	wake := a.wakeFn
	a.mu.Unlock()
	if wake != nil {
		wake()
	}
}

func (a *App) takePendingTpl() (string, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.hasPendingTpl {
		return "", false
	}
	tpl := a.pendingTpl
	a.pendingTpl = ""
	a.hasPendingTpl = false
	return tpl, true
}

func (a *App) tryReloadTemplate(next string, dark bool) (*Node, error) {
	next, err := a.compile(next)
	if err != nil {
		return nil, err
	}
	rendered, err := renderTemplate(next, a.data)
	if err != nil {
		return nil, err
	}
	root, err := ParseHTML(rendered, dark)
	if err != nil {
		return nil, err
	}
	if root == nil {
		return nil, fmt.Errorf("template produced no root element")
	}
	a.tpl = next
	return root, nil
}

func (a *App) renderTree(dark bool) (*Node, error) {
	rendered, err := renderTemplate(a.tpl, a.data)
	if err != nil {
		return nil, err
	}
	root, err := ParseHTML(rendered,dark)
	if err == nil && root == nil {return nil,fmt.Errorf("template produced no root element")}
	return root,err
}

// RunFile reads an HTML template from path, enables live hot reload on save,
// and enters the OS event loop.
func (a *App) RunFile(path string, data any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read template %s: %w", path, err)
	}
	a.watchPath = path
	return a.Run(string(b), data)
}

// Run starts the application. On desktop it owns the event loop. In a
// generated mobile host it returns once the application is attached.
func (a *App) Run(tpl string, data any) error {
	// Mobile hosts enter Go through a library callback. They own argv and
	// may have no command line at all.
	if runtime.GOOS != "android" && runtime.GOOS != "ios" {
		fs := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
		dark := fs.Bool("dark", false, "force dark appearance")
		light := fs.Bool("light", false, "force light appearance")
		bench := fs.Bool("bench", false, "print READY pid=<pid> and exit when stdin closes")
		shot := fs.String("screenshot", "", "capture window screenshot to path and exit")
		shotDelay := fs.Int("screenshot-delay-ms", 250, "delay before screenshot capture")
		watch := fs.String("watch", "", "watch HTML template file and hot-reload on save")
		_ = fs.Parse(os.Args[1:])

		if *dark {
			a.darkMode = "dark"
		} else if *light {
			a.darkMode = "light"
		}
		a.bench = *bench
		a.shotPath = *shot
		a.shotDelay = *shotDelay
		if *watch != "" {
			a.watchPath = *watch
		}
	}
	if a.watchPath != "" {
		b, err := os.ReadFile(a.watchPath)
		if err != nil {
			return fmt.Errorf("read watch template %s: %w", a.watchPath, err)
		}
		tpl = string(b)
	}

	tpl, err := a.compile(tpl)
	if err != nil {
		return err
	}
	a.tpl = tpl
	a.data = data
	return newPlatformDriver().run(a)
}

// hostController implementation (narrow boundary between App and platformDriver).
func (a *App) windowConfig() windowConfig {
	menus := make([]Menu, len(a.menus))
	for i, m := range a.menus {
		items := make([]MenuItem, len(m.Items))
		copy(items, m.Items)
		menus[i] = Menu{Title: m.Title, Items: items}
	}
	gks := make([]globalKeyBinding, len(a.globalKeys))
	copy(gks, a.globalKeys)
	return windowConfig{
		title:      a.title,
		width:      a.width,
		height:     a.height,
		minWidth:   a.minWidth,
		minHeight:  a.minHeight,
		darkMode:   a.darkMode,
		menubar:    a.menubar,
		mbIcon:     a.mbIcon,
		mbTitle:    a.mbTitle,
		vibrancy:   a.vibrancy,
		bench:      a.bench,
		shotPath:   a.shotPath,
		shotDelay:  a.shotDelay,
		menus:      menus,
		globalKeys: gks,
	}
}

func (a *App) emitEvent(name string, ev Event) bool {
	fn, ok := a.handlers[name]
	if !ok || fn == nil {
		return false
	}
	fn(ev)
	return true
}

func (a *App) emitKey(key string) bool { return a.dispatchKey(key) }

func (a *App) emitDrop(paths []string) bool {
	if a.dropHandler == nil || len(paths) == 0 {
		return false
	}
	a.dropHandler(paths)
	return true
}

func (a *App) hasKeyHandlers() bool { return len(a.keyHandlers) > 0 }

func (a *App) hasDropHandler() bool { return a.dropHandler != nil }

func (a *App) watchFilePath() string { return a.watchPath }

func (a *App) takePendingWins() []*subWindowSpec {
	a.mu.Lock()
	out := a.pendingWins
	a.pendingWins = nil
	a.mu.Unlock()
	return out
}

func (a *App) attachCallbacks(cb hostCallbacks) {
	a.mu.Lock()
	a.wakeFn = cb.wake
	a.pickerFn = cb.pick
	a.saveFn = cb.save
	a.mbTitleFn = cb.mbTitle
	a.winTitleFn = cb.winTitle
	a.resizeFn = cb.resize
	a.copyTextFn = cb.copyText
	a.pasteFn = cb.paste
	a.alertFn = cb.alert
	a.confirmFn = cb.confirm
	a.openWinFn = cb.openWin
	a.closeWinFn = cb.closeWin
	a.subTitleFn = cb.subTitle
	a.quitFn = cb.quit
	a.mu.Unlock()
}

// mobileFrame is called on the Android UI thread. Dispatch callbacks can
// enqueue more work without reentering the current frame.
func (a *App) mobileFrame(ev Event, dark bool) (*Node, error) {
	if ev.Name != "" {
		a.emitEvent(ev.Name, ev)
	}
	a.drainQueue()
	return a.renderTree(dark)
}
