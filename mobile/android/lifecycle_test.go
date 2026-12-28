package android

import (
	"slices"
	"strings"
	"testing"

	"github.com/akapril/tailnative"
)

func TestActivityLifecycle(t *testing.T) {
	var events []string
	app := tailnative.New("Test", 0, 0).
		OnResume(func() { events = append(events, "resume") }).
		OnPause(func() { events = append(events, "pause") }).
		OnThemeChange(func(dark bool) {
			if dark {
				events = append(events, "dark")
			} else {
				events = append(events, "light")
			}
		})
	BindLifecycle(app)
	defer BindLifecycle(nil)

	// First appearance seeds the theme. Configuration changes can also
	// arrive while the activity is paused, e.g. in multi-window mode.
	activity.update(false, true)
	activity.update(true, true)
	activity.update(true, true)
	activity.update(true, false)
	activity.update(false, false)
	activity.update(false, true)
	activity.update(true, true)
	if want := []string{"resume", "light", "pause", "dark", "resume"}; !slices.Equal(events, want) {
		t.Fatalf("events=%v want=%v", events, want)
	}
}

func TestActivityState(t *testing.T) {
	const state = "draft\x00📝 草稿"
	var restored []string
	app := tailnative.New("Test", 0, 0).
		OnSaveState(func() string { return state }).
		OnRestoreState(func(s string) { restored = append(restored, s); BindLifecycle(nil) })
	BindLifecycle(app)
	defer BindLifecycle(nil)
	activity.restore("")
	activity.restore(strings.Repeat("x", MaxStateBytes+1))
	activity.restore(activity.save())
	activity.restore("detached")
	if !slices.Equal(restored, []string{state}) || activity.save() != "" {
		t.Fatalf("restored=%q", restored)
	}
	BindLifecycle(app.OnSaveState(func() string { return strings.Repeat("x", MaxStateBytes+1) }))
	if activity.save() != "" {
		t.Fatal("oversized state should be omitted")
	}
}
