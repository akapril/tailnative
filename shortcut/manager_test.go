package shortcut

import (
	"runtime"
	"testing"

	tn "github.com/akapril/tailnative"
)

func TestNormalize(t *testing.T) {
	for _, tc := range []struct{ platform, key, want string }{
		{"darwin", " Shift + option + Mod + CTRL + K ", "cmd+ctrl+alt+shift+k"},
		{"darwin", "Mod+K", "cmd+k"},
		{"darwin", "Command+Opt+4", "cmd+alt+4"},
		{"linux", "Mod+K", "ctrl+k"},
		{"windows", "alt + Control + SHIFT + Enter", "ctrl+alt+shift+enter"},
		{"windows", "Esc", "escape"},
		{"linux", "Return", "enter"},
		{"darwin", "Space", "space"},
		{"linux", "up", "up"},
		{"windows", "down", "down"},
		{"android", "Mod+K", "ctrl+k"},
		{"ios", "Mod+K", "cmd+k"},
	} {
		if got, err := Normalize(tc.platform, tc.key); err != nil || got != tc.want {
			t.Fatalf("%s %q = %q %v", tc.platform, tc.key, got, err)
		}
	}
	for _, bad := range []string{"", " ", "Cmd+K", "mod", "opt", "ctrl++k", "ctrl+", "+k", "K+M", "q+ctrl", "Mod+Ctrl+k", "ctrl+ALT+alt+a", "Win+K", "F12", "K,M", "中文", "Ctrl+!"} {
		if _, err := Normalize("windows", bad); err == nil {
			t.Errorf("accepted %q", bad)
		}
	}
	if _, err := Normalize("plan9", "Mod+K"); err == nil {
		t.Fatal("unsupported platform")
	}
	if _, err := NewForOS("plan9", nil); err == nil {
		t.Fatal("unsupported platform with empty bindings")
	}
}

func TestConflictsAndScopes(t *testing.T) {
	for _, bad := range [][]Binding{
		{{ID: " ", Key: "K"}}, {{ID: "missing", Key: "mod+"}},
		{{ID: "a", Key: "Mod+K"}, {ID: "b", Key: "CMD + k"}},
		{{ID: "a", Key: "Esc", Scope: "modal"}, {ID: "b", Key: "Escape", Scope: " modal "}},
	} {
		if _, err := NewForOS("darwin", bad); err == nil {
			t.Fatal("accepted invalid binding", bad)
		}
	}
	var enabled bool
	bindings := []Binding{
		{ID: "open", Key: "mod+k"},
		{ID: "jump", Key: "Cmd+K", Scope: "board", Enabled: func() bool { return enabled }},
		{ID: "save", Key: "Mod+Shift+S", Scope: "board"},
		{ID: "open", Key: "escape", Scope: "palette"},
		{ID: "home", Key: "1"},
	}
	m, err := NewForOS("darwin", bindings)
	if err != nil {
		t.Fatal(err)
	}
	bindings[0].ID = "oops"
	if id, ok := m.Resolve("cmd+k"); !ok || id != "open" || m.Scope() != "" || m.Label("open") != "Cmd+K" {
		t.Fatal("initial mapping", id, m.Label("open"))
	}
	m.SetScope(" board ")
	if m.Scope() != "board" || m.Label("open") != "" || m.Label("jump") != "Cmd+K" || m.Label("save") != "Cmd+Shift+S" || m.Label("home") != "1" {
		t.Fatal("scope labels")
	}
	if id, ok := m.Resolve("Cmd+K"); ok || id != "" {
		t.Fatal("disabled binding leaked to global action")
	}
	enabled = true
	if id, ok := m.Resolve("mod+k"); !ok || id != "jump" {
		t.Fatal("binding should be active")
	}
	m.SetScope("palette")
	if m.Label("open") != "Esc" || m.Label("save") != "" || m.Label("unknown") != "" {
		t.Fatal("scope should take priority")
	}
	for _, spec := range []string{"Z", "Mod+Shift+S", "Cmd+Bad"} {
		if id, ok := m.Resolve(spec); ok || id != "" {
			t.Fatal("invalid or inactive", spec, id)
		}
	}
	m.SetScope("unrelated")
	if id, ok := m.Resolve("mod+k"); !ok || id != "open" {
		t.Fatal("global fallback")
	}
}

func TestBind(t *testing.T) {
	enabled := true
	evaluations := 0
	m, err := New([]Binding{
		{ID: "choose", Key: "mod+k"},
		{ID: "run", Key: "Mod+K", Scope: "selection", Enabled: func() bool { evaluations++; return enabled }},
		{ID: "close", Key: "Esc"},
	})
	if err != nil {
		t.Fatal(err)
	}
	app := tn.New("Keys", 320, 480)
	var called []string
	run := func(id string) { called = append(called, id) }
	if m.Bind(nil, run) == nil || m.Bind(app, nil) == nil || m.Bind(app, run) != nil {
		t.Fatal("binding target")
	}
	handlers := map[string]func() bool{}
	m.bind(func(key string, active func() bool, fn tn.Handler) *tn.App {
		if handlers[key] != nil {
			t.Fatal("duplicate registration", key)
		}
		handlers[key] = func() bool {
			if !active() {
				return false
			}
			fn(tn.Event{Name: key})
			return true
		}
		return app
	}, run)
	key, err := Normalize(runtime.GOOS, "mod+k")
	if err != nil || len(handlers) != 2 || !handlers[key]() || !handlers["escape"]() {
		t.Fatal("missing registration")
	}
	m.SetScope("selection")
	if !handlers[key]() || evaluations != 1 {
		t.Fatal("enabled shortcut must evaluate once")
	}
	enabled = false
	if handlers[key]() || evaluations != 2 || len(called) != 3 || called[0] != "choose" || called[1] != "close" || called[2] != "run" {
		t.Fatal("disabled shortcut consumed or stale routing", called)
	}
}
