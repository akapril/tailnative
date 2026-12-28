package tailnative

import "testing"

func TestLifecycleAndStateContract(t *testing.T) {
	app := New("Lifecycle Test", 320, 240)
	var events []string
	var saved string
	var restored string

	// Safe no-ops before hooks are registered.
	app.TriggerPause()
	app.TriggerResume()
	app.TriggerThemeChange(true)
	if got := app.SaveState(); got != "" {
		t.Fatalf("expected empty state without hook, got %q", got)
	}
	app.RestoreState("ignored")

	app.
		OnPause(func() { events = append(events, "pause") }).
		OnResume(func() { events = append(events, "resume") }).
		OnThemeChange(func(dark bool) {
			if dark {
				events = append(events, "dark")
			} else {
				events = append(events, "light")
			}
		}).
		OnSaveState(func() string {
			saved = `{"route":"/edit"}`
			return saved
		}).
		OnRestoreState(func(s string) {
			restored = s
		})

	app.TriggerPause()
	snap := app.SaveState()
	app.TriggerResume()
	app.RestoreState(snap)
	app.TriggerThemeChange(true)
	app.TriggerThemeChange(false)

	want := []string{"pause", "resume", "dark", "light"}
	if len(events) != len(want) {
		t.Fatalf("events=%v want=%v", events, want)
	}
	for i := range want {
		if events[i] != want[i] {
			t.Fatalf("events[%d]=%q want=%q", i, events[i], want[i])
		}
	}
	if restored != saved || restored == "" {
		t.Fatalf("restore mismatch: saved=%q restored=%q", saved, restored)
	}

	// Verify optional interface satisfaction.
	if _, ok := any(app).(lifecycleController); !ok {
		t.Fatal("App must satisfy lifecycleController")
	}
}

func TestHostLifecycleTransitions(t *testing.T) {
	var life hostLifecycle
	app := New("Lifecycle", 320, 240)
	var events string
	app.OnResume(func() {
		events += "R"
		// Reenter through the host during a callback (e.g. opening a dialog).
		life.setActive(app, true)
		app.Update()
	}).OnPause(func() { events += "P" }).OnThemeChange(func(dark bool) {
		if dark {
			events += "D"
		} else {
			events += "L"
		}
		life.setTheme(app, dark)
	})
	life.setActive(app, false)
	life.setTheme(app, true)
	life.setTheme(app, true)
	if events != "" {
		t.Fatalf("unexpected startup events %q", events)
	}
	life.setActive(app, true)
	life.setActive(app, true)
	life.setTheme(app, false)
	life.setActive(app, false)
	life.setActive(app, false)
	life.setTheme(app, false)
	life.setTheme(app, true)
	life.setActive(app, true)
	if events != "RLPDR" || !app.drainQueue() {
		t.Fatalf("events = %q, want RLPDR and a queued update", events)
	}
	// An independent host must deliver its own initial activation.
	var second hostLifecycle
	second.setActive(app, true)
	second.setTheme(app, false)
	if events != "RLPDRR" {
		t.Fatalf("events leaked across hosts: %q", events)
	}
}

func TestHostLifecycleOptionalController(t *testing.T) {
	// A minimal hostController does not opt into lifecycle notifications.
	var host struct{ hostController }
	var life hostLifecycle
	life.setActive(host, true)
	life.setTheme(host, false)
	life.setTheme(host, true)
	life.setActive(host, false)
}
