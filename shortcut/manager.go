// Package shortcut routes window shortcuts to command IDs. It has no
// system-wide hotkeys or keyboard hooks.
package shortcut

import (
	"fmt"
	"runtime"
	"strings"

	tn "github.com/akapril/tailnative"
)

// Binding maps one chord to an application command. An empty Scope applies
// across the window. Enabled is evaluated at dispatch time on the UI thread.
type Binding struct {
	ID, Key, Scope string
	Enabled        func() bool
}

// Manager owns a snapshot of bindings for one window. Serialize access on
// the UI goroutine. The application owns the command implementations.
type Manager struct {
	mod, scope string
	keys       map[string]map[string]Binding
	byID       map[string][]Binding
}

// New uses the current OS for the platform modifier.
func New(bindings []Binding) (*Manager, error) { return NewForOS(runtime.GOOS, bindings) }

// NewForOS builds a shortcut table for the named GOOS. Bindings with the
// same normalized chord in a single scope are rejected before installation.
func NewForOS(platform string, bindings []Binding) (*Manager, error) {
	mod, err := platformMod(platform)
	if err != nil {
		return nil, err
	}
	m := &Manager{mod: mod, keys: make(map[string]map[string]Binding), byID: make(map[string][]Binding)}
	for _, b := range bindings {
		if strings.TrimSpace(b.ID) == "" {
			return nil, fmt.Errorf("shortcut: blank command ID")
		}
		key, err := normalize(mod, b.Key)
		if err != nil {
			return nil, err
		}
		b.Scope, b.Key = strings.TrimSpace(b.Scope), key
		if m.keys[key] == nil {
			m.keys[key] = make(map[string]Binding)
		}
		if old, ok := m.keys[key][b.Scope]; ok {
			return nil, fmt.Errorf("shortcut: %q conflicts in scope %q for %q and %q", key, b.Scope, old.ID, b.ID)
		}
		m.keys[key][b.Scope] = b
		m.byID[b.ID] = append(m.byID[b.ID], b)
	}
	return m, nil
}

// Normalize returns the canonical OnKeyWhen spelling of one chord.
// Mod means Cmd on Apple platforms and Ctrl on Windows, Linux and Android.
func Normalize(platform, spec string) (string, error) {
	mod, err := platformMod(platform)
	if err != nil {
		return "", err
	}
	return normalize(mod, spec)
}

func platformMod(platform string) (string, error) {
	switch platform {
	case "darwin", "ios":
		return "cmd", nil
	case "linux", "windows", "android":
		return "ctrl", nil
	default:
		return "", fmt.Errorf("shortcut: unsupported platform %q", platform)
	}
}

func normalize(mod, spec string) (string, error) {
	parts := strings.Split(strings.ToLower(spec), "+")
	key := strings.TrimSpace(parts[len(parts)-1])
	switch key {
	case "esc":
		key = "escape"
	case "return":
		key = "enter"
	case "up", "down", "escape", "space", "enter":
	default:
		if len(key) != 1 || !(key[0] >= 'a' && key[0] <= 'z' || key[0] >= '0' && key[0] <= '9') {
			return "", fmt.Errorf("shortcut: unsupported key in %q", spec)
		}
	}
	mods := map[string]bool{}
	for _, part := range parts[:len(parts)-1] {
		k := strings.TrimSpace(part)
		switch k {
		case "mod":
			k = mod
		case "control":
			k = "ctrl"
		case "opt", "option":
			k = "alt"
		case "command", "cmd":
			if mod != "cmd" {
				return "", fmt.Errorf("shortcut: Cmd requires an Apple platform")
			}
			k = "cmd"
		case "ctrl", "alt", "shift":
		default:
			return "", fmt.Errorf("shortcut: unsupported modifier in %q", spec)
		}
		if mods[k] {
			return "", fmt.Errorf("shortcut: repeated modifier in %q", spec)
		}
		mods[k] = true
	}
	var out strings.Builder
	for _, k := range []string{"cmd", "ctrl", "alt", "shift"} {
		if mods[k] {
			out.WriteString(k)
			out.WriteByte('+')
		}
	}
	out.WriteString(key)
	return out.String(), nil
}

// SetScope selects one named context. Use "" for window bindings alone.
func (m *Manager) SetScope(scope string) { m.scope = strings.TrimSpace(scope) }
func (m *Manager) Scope() string         { return m.scope }

// Label returns the first applicable shortcut for an ID, preferring the
// current scope. Disabled commands retain their hints. Missing ones return "".
func (m *Manager) Label(id string) string {
	key := ""
	for _, b := range m.byID[id] {
		if b.Scope == m.scope {
			key = b.Key
			break
		}
		if b.Scope == "" && key == "" {
			if _, shadowed := m.keys[b.Key][m.scope]; !shadowed {
				key = b.Key
			}
		}
	}
	if key == "" {
		return ""
	}
	parts := strings.Split(key, "+")
	for i, k := range parts {
		if k == "escape" {
			k = "esc"
		}
		parts[i] = strings.ToUpper(k[:1]) + k[1:]
	}
	return strings.Join(parts, "+")
}

// Resolve returns the currently enabled command. A disabled binding in the
// current scope masks any window binding of the same key.
func (m *Manager) Resolve(spec string) (string, bool) {
	key, err := normalize(m.mod, spec)
	if err != nil {
		return "", false
	}
	return m.resolve(key)
}

func (m *Manager) resolve(key string) (string, bool) {
	group := m.keys[key]
	b, ok := group[m.scope]
	if !ok {
		b, ok = group[""]
	}
	if !ok || b.Enabled != nil && !b.Enabled() {
		return "", false
	}
	return b.ID, true
}

// Bind installs one conditional window handler per physical chord. Call
// before App.Run. Scope and availability can change without rebinding.
func (m *Manager) Bind(app *tn.App, run func(string)) error {
	if app == nil || run == nil {
		return fmt.Errorf("shortcut: app and command handler are required")
	}
	m.bind(app.OnKeyWhen, run)
	return nil
}

func (m *Manager) bind(register func(string, func() bool, tn.Handler) *tn.App, run func(string)) {
	for key := range m.keys {
		// OnKeyWhen invokes the handler immediately after its guard. Preserve
		// the exact command checked and evaluate Enabled only once per key.
		var id string
		register(key, func() bool {
			var ok bool
			id, ok = m.resolve(key)
			return ok
		}, func(tn.Event) { run(id) })
	}
}
