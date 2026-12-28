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
