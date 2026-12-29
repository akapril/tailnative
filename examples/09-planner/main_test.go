package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
)

func start(t *testing.T, path, today string, dark bool) (*planner, *tn.Headless) {
	t.Helper()
	p, err := newPlanner(path, today)
	if err != nil {
		t.Fatal(err)
	}
	h, err := p.app.Headless(ui, &p.view, dark)
	if err != nil {
		t.Fatal(err)
	}
	return p, h
}

func send(t *testing.T, h *tn.Headless, id, event, value string) {
	t.Helper()
	if err := h.Send(id, event, tn.Event{Value: value}); err != nil {
		t.Fatal(id, event, err)
	}
}
func click(t *testing.T, h *tn.Headless, id string) {
	t.Helper()
	send(t, h, id, "click", "")
}

func TestPlanWorkflow(t *testing.T) {
	path := filepath.Join(t.TempDir(), "studio", "plan.json")
	p, h := start(t, path, "2028-02-16", false)
	click(t, h, "date")
	if h.Find("date-day-2028-02-15") != nil {
		t.Fatal("date earlier than today")
	}
	click(t, h, "date-day-2028-02-29")
	click(t, h, "room")
	send(t, h, "room-query", "change", "south")
	send(t, h, "room-query", "submit", "south")
	if p.view.Room.Label != "南窗工作室" || h.Find("room-panel") != nil {
		t.Fatal("room selection")
	}
	send(t, h, "topic", "change", "分享")
	send(t, h, "topic", "submit", "分享")
	if p.view.Topic.Query != "摄影分享会" || h.Find("topic-panel") != nil {
		t.Fatal("suggestion not accepted")
	}
	send(t, h, "topic", "change", "印刷 <Q&A> · 春")
	if h.Find("topic-empty") == nil {
		t.Fatal("expected custom topic")
	}
	send(t, h, "topic", "escape", "")
	click(t, h, "people")
	click(t, h, "people-clear")
	for _, id := range []string{"lin", "chen", "zhou"} {
		click(t, h, "people-opt-"+id)
	}
	if h.Find("people-limit") == nil || h.Find("people-opt-lu") != nil {
		t.Fatal("multi limit not enforced")
	}
	click(t, h, "people-opt-chen")
	click(t, h, "people-opt-lu")
	click(t, h, "people-close")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("eager write")
	}
	click(t, h, "save")
	if !p.view.Saved {
		t.Fatal("save", p.view.Status)
	}
	r, _ := start(t, path, "2028-02-17", true)
	if r.view.Date.Value != "2028-02-29" || r.view.Topic.Query != "印刷 <Q&A> · 春" || r.view.Room.Label != "南窗工作室" || !slices.Equal(r.people.IDs(), []string{"lin", "zhou", "lu"}) {
		t.Fatal("data lost on re-open")
	}
	expired, _ := start(t, path, "2029-01-01", true)
	if expired.view.Date.Value != "" || expired.view.DateError == "" {
		t.Fatal("expired date needs correction")
	}
}

func TestValidationAndConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plan.json")
	p, h := start(t, path, "2027-12-25", true)
	click(t, h, "reset")
	click(t, h, "save")
	if p.view.Saved || p.view.RoomError == "" || p.view.PeopleError == "" || p.view.DateError == "" || p.view.TopicError == "" {
		t.Fatal("missing errors")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("invalid form persisted")
	}
	p, h = start(t, path, "2027-12-25", false)
	click(t, h, "save")
	if !p.view.Saved {
		t.Fatal("initial save failed")
	}
	if err := os.WriteFile(path, []byte("external"), 0600); err != nil {
		t.Fatal(err)
	}
	send(t, h, "topic", "change", "A new topic")
	click(t, h, "save")
	if b, err := os.ReadFile(path); err != nil || string(b) != "external" || p.view.Saved || p.view.Topic.Query != "A new topic" || p.view.Status == "" {
		t.Fatal("lost edit on conflict")
	}
	if _, err := newPlanner(path, "2027-12-25"); err == nil {
		t.Fatal("silently ignored malformed file")
	}
}

func TestExclusivePanelsAndKeyboard(t *testing.T) {
	p, h := start(t, filepath.Join(t.TempDir(), "plan.json"), "2027-01-01", false)
	click(t, h, "date")
	click(t, h, "date-next")
	if h.Find("date-day-2027-02-10") == nil {
		t.Fatal("calendar did not advance")
	}
	click(t, h, "date-prev")
	click(t, h, "date-today")
	click(t, h, "topic-toggle")
	click(t, h, "room")
	if h.Find("topic-panel") != nil || h.Find("room-panel") == nil {
		t.Fatal("stale panel")
	}
	click(t, h, "room-next")
	click(t, h, "room-prev")
	send(t, h, "room-query", "down", "")
	send(t, h, "room-query", "up", "")
	send(t, h, "room-query", "escape", "")
	if p.view.Room.Open {
		t.Fatal("escape")
	}
	click(t, h, "people")
	send(t, h, "people-query", "change", "no-such-name")
	if h.Find("people-empty") == nil {
		t.Fatal("search not applied")
	}
	click(t, h, "date")
	if h.Find("people-panel") != nil || p.view.People.Query != "" {
		t.Fatal("did not close search")
	}
	click(t, h, "date-clear")
	if p.view.DateError == "" {
		t.Fatal("missing required feedback")
	}
}

func TestTopicKeysStayWithEditor(t *testing.T) {
	p, h := start(t, filepath.Join(t.TempDir(), "plan.json"), "2027-01-01", false)
	send(t, h, "topic", "down", p.view.Topic.Query)
	if !p.view.Topic.Open {
		t.Fatal("down should open suggestions")
	}
	send(t, h, "topic", "escape", "")
	click(t, h, "room")
	send(t, h, "room-query", "change", "south")
	send(t, h, "topic", "submit", p.view.Topic.Query)
	if p.view.Room.Label != "中庭会客厅" {
		t.Fatal("submit in topic unexpectedly selected a room")
	}
	send(t, h, "topic", "up", p.view.Topic.Query)
	if !p.view.Topic.Open || p.view.Room.Open {
		t.Fatal("up should open the focused editor and close the room panel")
	}
}

func TestTopicRoundTripValidation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "plan.json")
	p, h := start(t, path, "2027-01-01", false)
	for _, input := range []string{"A\tB", strings.Repeat("策", 500)} {
		send(t, h, "topic", "change", input)
		click(t, h, "save")
		if p.view.TopicError == "" || p.view.Saved {
			t.Fatal("accepted an invalid topic")
		}
		if _, err := os.Stat(path); !os.IsNotExist(err) {
			t.Fatal("invalid topic was saved")
		}
		if !h.Find("summary").Style.Truncate || p.view.Topic.Query != input {
			t.Fatal("bound only the preview, keep the full draft")
		}
	}
}

func TestRoomPanelClearsFooter(t *testing.T) {
	_, h := start(t, filepath.Join(t.TempDir(), "plan.json"), "2027-01-01", false)
	click(t, h, "room")
	panel := h.Find("room-panel")
	if panel.Y+panel.H > h.Root().H-44 {
		t.Fatal("room panel obscures the footer")
	}
}
