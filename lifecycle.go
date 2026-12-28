package tailnative

// lifecycleController is optionally implemented by hostController (App) so
// platform drivers can deliver OS lifecycle and theme notifications without
// breaking minimal test doubles.
type lifecycleController interface {
	emitPause()
	emitResume()
	emitThemeChange(dark bool)
}

type lifecycleHooks struct {
	onPause        func()
	onResume       func()
	onThemeChange  func(dark bool)
	onSaveState    func() string
	onRestoreState func(state string)
}

// OnPause registers a callback invoked when the app moves to the background.
func (a *App) OnPause(fn func()) *App {
	a.mu.Lock()
	a.lifecycle.onPause = fn
	a.mu.Unlock()
	return a
}

// OnResume registers a callback invoked when the app returns to the foreground.
func (a *App) OnResume(fn func()) *App {
	a.mu.Lock()
	a.lifecycle.onResume = fn
	a.mu.Unlock()
	return a
}

// OnThemeChange registers a callback invoked when OS appearance switches between light and dark.
func (a *App) OnThemeChange(fn func(dark bool)) *App {
	a.mu.Lock()
	a.lifecycle.onThemeChange = fn
	a.mu.Unlock()
	return a
}

// OnSaveState registers a serializer invoked when the host persists app state
// (e.g. Android onSaveInstanceState or desktop clean shutdown).
func (a *App) OnSaveState(fn func() string) *App {
	a.mu.Lock()
	a.lifecycle.onSaveState = fn
	a.mu.Unlock()
	return a
}

// OnRestoreState registers a deserializer invoked when the host restores saved app state.
func (a *App) OnRestoreState(fn func(state string)) *App {
	a.mu.Lock()
	a.lifecycle.onRestoreState = fn
	a.mu.Unlock()
	return a
}

// TriggerPause notifies the app's OnPause callback (safe to call from host shells).
func (a *App) TriggerPause() { a.emitPause() }

// TriggerResume notifies the app's OnResume callback (safe to call from host shells).
func (a *App) TriggerResume() { a.emitResume() }

// TriggerThemeChange notifies the app's OnThemeChange callback when dark mode changes.
func (a *App) TriggerThemeChange(dark bool) { a.emitThemeChange(dark) }

// SaveState invokes OnSaveState if registered and returns the serialized snapshot.
func (a *App) SaveState() string {
	a.mu.Lock()
	fn := a.lifecycle.onSaveState
	a.mu.Unlock()
	if fn == nil {
		return ""
	}
	return fn()
}

// RestoreState invokes OnRestoreState if registered with the given snapshot.
func (a *App) RestoreState(state string) {
	a.mu.Lock()
	fn := a.lifecycle.onRestoreState
	a.mu.Unlock()
	if fn != nil {
		fn(state)
	}
}

func (a *App) emitPause() {
	a.mu.Lock()
	fn := a.lifecycle.onPause
	a.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (a *App) emitResume() {
	a.mu.Lock()
	fn := a.lifecycle.onResume
	a.mu.Unlock()
	if fn != nil {
		fn()
	}
}

func (a *App) emitThemeChange(dark bool) {
	a.mu.Lock()
	fn := a.lifecycle.onThemeChange
	a.mu.Unlock()
	if fn != nil {
		fn(dark)
	}
}
