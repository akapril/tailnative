package tailnative

// TemplateCompiler installs a source transformation for Run, RunFile,
// Headless, OpenWindow and live reload. Register it before using the app.
// It runs once per template load, before dynamic data is bound. The function
// must be safe to call concurrently if windows are opened from goroutines.
// Passing nil restores the default template path.
func (a *App) TemplateCompiler(fn func(string) (string, error)) *App {
	a.compiler = fn
	return a
}

func (a *App) compile(src string) (string, error) {
	if a.compiler != nil {
		return a.compiler(src)
	}
	return src, nil
}
