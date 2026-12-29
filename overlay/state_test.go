package overlay_test

import (
	"github.com/akapril/tailnative/overlay"
	"testing"
	"time"
)

func TestMenuOwnershipAndSelection(t *testing.T) {
	var s overlay.State
	items := []overlay.Item{{ID: "copy", Label: "Copy", Disabled: true}, {ID: "move", Label: "Move"}, {ID: "archive", Label: "Archive", Danger: true}}
	if s.Move(1) || s.Current() != "" || s.Dismiss() {
		t.Fatal("empty state accepted action")
	}
	if err := s.OpenMenu("row-4", items); err != nil {
		t.Fatal(err)
	}
	items[1].ID = "changed"
	if !s.Menu || s.Current() != "move" || !s.Items[1].Active || s.Anchor != "row-4" {
		t.Fatal("wrong initial selection")
	}
	if !s.Move(-1) || s.Current() != "archive" || !s.Move(1) || s.Current() != "move" || s.Move(0) {
		t.Fatal("wrong wrapping selection")
	}
	if s.Choose("copy") || s.Choose("other") || !s.Menu || !s.Choose("archive") || s.Menu || s.Choose("archive") || s.Anchor != "" {
		t.Fatal("invalid choice accepted or action replayed")
	}
	if err := s.OpenMenu("all", items[:1]); err != nil || s.Current() != "" || s.Move(-1) || s.Choose("copy") {
		t.Fatal("disabled menu")
	}
	s.OpenPopover("settings")
	if s.Menu || !s.Popover || s.Anchor != "settings" || len(s.Items) != 0 {
		t.Fatal("stale menu")
	}
	s.OpenDialog()
	if !s.Dialog || s.Popover || s.Anchor != "" || !s.Dismiss() || s.Dialog || s.Dismiss() {
		t.Fatal("dialog dismissal")
	}
}

func TestInvalidMenuKeepsOldPanel(t *testing.T) {
	var s overlay.State
	s.OpenDialog()
	for _, items := range [][]overlay.Item{nil, {{ID: " ", Label: "X"}}, {{ID: "a", Label: " "}}, {{ID: "a", Label: "X"}, {ID: "a", Label: "Y"}}} {
		if s.OpenMenu("x", items) == nil || !s.Dialog {
			t.Fatalf("invalid menu changed state: %v", items)
		}
	}
}

func TestExpiredToastNeverClearsReplacement(t *testing.T) {
	var s overlay.State
	jobs := make(chan func(), 2)
	post := func(f func()) { jobs <- f }
	next := func() func() {
		t.Helper()
		select {
		case f := <-jobs:
			return f
		case <-time.After(2 * time.Second):
			t.Fatal("timeout did not post")
			return nil
		}
	}
	s.Notify("first", time.Millisecond, post)
	stale := next()
	if s.Toast != "first" {
		t.Fatal("timer mutated UI outside dispatch")
	}
	s.Notify("new", time.Millisecond, post)
	stale()
	s.OpenDialog()
	if s.Toast != "new" {
		t.Fatal("old timeout cleared new notification")
	}
	next()()
	if s.Toast != "" || !s.Dialog {
		t.Fatal("toast expired wrong surface")
	}
	s.Notify("persistent", 0, post)
	if !s.Dismiss() || s.Toast != "persistent" {
		t.Fatal("toast should be independent")
	}
	s.Notify("x", time.Hour, post)
	s.ClearToast()
	if s.Toast != "" {
		t.Fatal("manual dismissal ignored")
	}
}
