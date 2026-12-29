package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
)

func loadProof(t *testing.T, path string, dark bool) (*studio, *tn.Headless, func(string, string, string)) {
	t.Helper()
	p, err := newStudio(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := p.app.Headless(ui, &p.v, dark)
	if err != nil {
		t.Fatal(err)
	}
	return p, h, func(id, key, value string) {
		t.Helper()
		if key == "" {
			key = "click"
		}
		if err := h.Send(id, key, tn.Event{Value: value}); err != nil {
			t.Fatal(id, key, err)
		}
	}
}

func TestEditingAndLayout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "proof.json")
	p, h, send := loadProof(t, path, false)
	send("headline", "change", "海风 <Q&A>")
	if h.Find("cover").Text != "海风 <Q&A>" || p.v.Changed != 1 {
		t.Fatal("live title")
	}
	send("nav-item-light", "", "")
	send("headline", "change", "向海而生")
	send("crumb-item-sea", "", "")
	if p.nav.Selected() != "sea" {
		t.Fatal("breadcrumb")
	}
	send("nav-item-tide", "", "")
	if p.v.Doc.Title != "海风 <Q&A>" || p.v.Changed != 2 {
		t.Fatal("lost draft")
	}
	initial := h.Find("work-second").W
	send("nav-toggle", "", "")
	if p.nav.Selected() != "tide" || h.Find("work-second").W <= initial {
		t.Fatal("collapse")
	}
	send("work-divider", "drag", "420")
	if h.Find("work-first").W != 420 {
		t.Fatal("drag")
	}
	send("tools-action-preview", "", "")
	if h.Find("headline") != nil || h.Find("work-divider") != nil || h.Find("smaller") != nil {
		t.Fatal("preview mode")
	}
	send("tools-action-write", "", "")
	if h.Find("cover") != nil || h.Find("headline").Value != "海风 <Q&A>" {
		t.Fatal("editor mode")
	}
	send("tools-action-split", "", "")
	send("smaller", "", "")
	if h.Find("work-first").W != 388 {
		t.Fatal("smaller")
	}
	send("larger", "", "")
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("early save")
	}
	send("tools-action-save", "", "")
	if p.v.Failed || p.v.Changed != 0 || h.Find("tools-action-save") != nil {
		t.Fatal("save", p.v.Status)
	}
	q, hh, send2 := loadProof(t, path, true)
	if q.v.Doc.Title != "海风 <Q&A>" || hh.Find("work-first").W != 420 || !q.v.Nav.Collapsed {
		t.Fatal("not restored")
	}
	send2("nav-item-light", "", "")
	if q.v.Doc.Title != "向海而生" {
		t.Fatal("missing second draft")
	}
	send2("defaults", "", "")
	if hh.Find("work-first").W != initialWidth || !q.v.LayoutChanged || q.v.Changed != 0 || hh.Find("tools-action-save") == nil {
		t.Fatal("reset")
	}
}

func TestValidationAndConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "proof.json")
	a, h, send := loadProof(t, path, true)
	b, _, send2 := loadProof(t, path, false)
	for _, bad := range []string{"   ", strings.Repeat("林", 16), "a\tb"} {
		send("headline", "change", bad)
		if h.Find("tools-action-save") != nil || a.v.Warning == "" {
			t.Fatal("invalid title")
		}
	}
	send("nav-item-light", "", "")
	if h.Find("tools-action-save") != nil {
		t.Fatal("hidden invalid draft")
	}
	send("nav-item-tide", "", "")
	send("headline", "change", "群山之外")
	send("tools-action-save", "", "")
	if a.v.Failed {
		t.Fatal("save")
	}
	send2("headline", "change", "新月")
	send2("tools-action-save", "", "")
	if !b.v.Failed || b.v.Doc.Title != "新月" || b.v.Changed != 1 {
		t.Fatal("lost draft on conflict")
	}
	c, _, _ := loadProof(t, path, true)
	if c.v.Doc.Title != "群山之外" {
		t.Fatal("overwritten")
	}
	if err := os.WriteFile(path, []byte("{}"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := newStudio(path); err == nil {
		t.Fatal("invalid file silently reset")
	}
}
