package tailnative

// platformDriver defines the minimal OS backend contract implemented by each platform.
// All template parsing, Tailwind styling, layout calculation, state queuing, and file
// watching live in the shared platform-independent package.
type platformDriver interface {
	run(host hostController) error
}

// hostController exposes the narrow runtime surface a platformDriver needs from App.
type hostController interface {
	windowConfig() windowConfig
	renderTree(dark bool) (*Node, error)
	tryReloadTemplate(next string, dark bool) (*Node, error)
	drainQueue() bool
	takePendingTpl() (string, bool)
	emitEvent(name string, ev Event) bool
	emitKey(key string) bool
	emitDrop(paths []string) bool
	hasKeyHandlers() bool
	hasDropHandler() bool
	watchFilePath() string
	queueReload(next string)
	attachCallbacks(cb hostCallbacks)
}

type windowConfig struct {
	title     string
	width     float64
	height    float64
	darkMode  string
	menubar   bool
	mbIcon    string
	mbTitle   string
	vibrancy  bool
	bench     bool
	shotPath  string
	shotDelay int
	menus     []Menu
}

type hostCallbacks struct {
	wake    func()
	pick    func(title string, dir bool) string
	save    func(title, defaultName string) string
	mbTitle func(title string)
	quit    func()
}
