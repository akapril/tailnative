package main

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	tn "github.com/akapril/tailnative"
)

func board(t *testing.T, path string, dark bool) (*queue, *tn.Headless, func(string, string, string)) {
	t.Helper()
	q, err := newQueue(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := q.app.Headless(ui, &q.v, dark)
	if err != nil {
		t.Fatal(err)
	}
	return q, h, func(id, key, value string) {
		t.Helper()
		if key == "drop" {
			err = h.Drop(id, value)
		} else {
			err = h.Send(id, key, tn.Event{Value: value})
		}
		if err != nil {
			t.Fatal(id, key, err)
		}
	}
}
func TestSchedule(t *testing.T) {
	path := filepath.Join(t.TempDir(), "agenda.json")
	q, h, send := board(t, path, false)
	if !q.v.Clean || q.v.End != "10:25" || h.Find("save") != nil {
		t.Fatal(q.v)
	}
	send("pick-demo", "drop", "waiting")
	if !q.v.Clean || !q.v.NoUndo {
		t.Fatal("same zone changed order")
	}
	send("plan-drag-intro", "drop", "plan-row-coffee")
	if !slices.Equal(q.order(), []string{"design", "coffee", "intro", "panel"}) || h.Find("at-intro").Text != "09:40" {
		t.Fatal(q.order())
	}
	send("plan-drag-intro", "drop", "waiting")
	if h.Find("pick-intro") == nil || q.v.Count != 3 {
		t.Fatal("return")
	}
	send("pick-intro", "drop", "append")
	send("plan-up-intro", "click", "")
	send("undo", "click", "")
	if q.order()[3] != "intro" {
		t.Fatal("undo")
	}
	send("plan-down-design", "click", "")
	send("plan-select-intro", "click", "")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("early write")
	}
	send("save", "click", "")
	b, _, _ := board(t, path, true)
	if !slices.Equal(b.order(), q.order()) || q.v.Failed || !q.v.Clean {
		t.Fatal("reopen")
	}
	b.run("reset")
	b.run("save")
	q.run("demo")
	q.run("save")
	if !q.v.Failed || q.v.Count != 5 {
		t.Fatal("conflict")
	}
}

func TestPaletteWorkflow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "schedule.json")
	q, h, send := board(t, path, true)
	send("open", "click", "")
	if _, ok := q.keys.Resolve("Mod+K"); ok || h.Find("cmd-query") == nil || h.Find("add-demo") != nil {
		t.Fatal("modal scope")
	}
	send("cmd-query", "change", "现场")
	if q.pal.Current() != "demo" {
		t.Fatal(q.pal.Current())
	}
	send("cmd-query", "submit", "现场")
	if h.Find("cmd-query") != nil || h.Find("plan-row-demo") == nil || q.v.End != "10:45" {
		t.Fatal("submit")
	}
	send("open", "click", "")
	send("cmd-query", "change", "no such command")
	send("cmd-query", "submit", "no such command")
	if !q.pal.IsOpen() {
		t.Fatal("unintended choice")
	}
	send("cmd-query", "escape", "")
	send("open", "click", "")
	send("cmd-query", "change", "undo")
	send("cmd-opt-undo", "click", "")
	if !q.v.Clean || q.v.Count != 4 {
		t.Fatal("undo")
	}
	send("add-questions", "click", "")
	if id, ok := q.keys.Resolve("Mod+S"); !ok || id != "save" {
		t.Fatal("shortcut")
	}
	send("remove", "click", "")
	for !q.v.Empty {
		send("remove", "click", "")
	}
	send("save", "click", "")
	q, _, _ = board(t, path, false)
	if !q.v.Empty || len(q.v.Waiting) != 6 {
		t.Fatal("empty reload")
	}
	for _, data := range []string{"null", "{}", "[] trailing", `["bad"]`, `["intro","intro"]`} {
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := newQueue(path); err == nil {
			t.Fatal(data)
		}
	}
}
