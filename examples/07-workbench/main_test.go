package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
)

func setup(t *testing.T, dir string, dark bool) (*workspace, *tn.Headless, func(string, ...string)) {
	t.Helper()
	w, err := newWorkspace(dir)
	if err != nil {
		t.Fatal(err)
	}
	h, err := w.app.Headless(ui, &w.v, dark)
	if err != nil {
		t.Fatal(err)
	}
	return w, h, func(id string, value ...string) {
		t.Helper()
		n := h.Find(id)
		if n == nil || n.W <= 0 || n.H <= 0 {
			t.Fatalf("unavailable %s: %+v", id, n)
		}
		ev, data := "click", tn.Event{}
		if len(value) > 0 {
			ev, data.Value = "change", value[0]
		}
		if err := h.Send(id, ev, data); err != nil {
			t.Fatal(err)
		}
	}
}

func TestIndependentDraftsCloseAndReopen(t *testing.T) {
	dir := t.TempDir()
	w, h, send := setup(t, dir, false)
	if files, _ := os.ReadDir(dir); len(files) != 0 {
		t.Fatal("startup wrote example files")
	}
	if w.v.ID != "brief" || h.Find("nav-select-brief") == nil {
		t.Fatal("initial document not revealed")
	}
	original := h.Find("body").Value
	const first = "草稿 <note> & A\n第二段"
	send("body", first)
	send("nav-select-notes")
	send("body", "another draft")
	send("docs-activate-brief")
	if h.Find("body").Value != first || !w.v.Dirty || w.v.Unsaved != 2 {
		t.Fatal("draft identity lost")
	}
	send("docs-close-notes")
	if w.v.ID != "notes" || h.Find("body").Value != "another draft" || h.Find("discard") == nil {
		t.Fatal("dirty close should review exactly the requested document")
	}
	send("cancel")
	if !w.v.Dirty || h.Find("discard") != nil {
		t.Fatal("cancel lost changes")
	}
	send("docs-close-notes")
	send("discard")
	if w.v.Unsaved != 1 {
		t.Fatal("discard lost unrelated changes")
	}
	send("docs-activate-brief")
	send("body", original)
	if w.v.Dirty {
		t.Fatal("restoring original did not clear dirty flag")
	}
	send("body", first)
	send("docs-close-brief")
	send("save-close")
	if h.Find("docs-activate-brief") != nil || w.v.Unsaved != 0 {
		t.Fatal("clean tab should close after saving")
	}
	_, h, _ = setup(t, dir, true)
	if h.Find("body").Value != first {
		t.Fatal("saved text missing after restart")
	}
}

func TestConflictKeepsDirtyTabAndOtherWriter(t *testing.T) {
	dir := t.TempDir()
	w, h, send := setup(t, dir, true)
	_, _, write := setup(t, dir, false)
	send("body", "local")
	write("body", "other")
	write("save")
	send("docs-close-brief")
	send("save-close")
	if !w.v.Dirty || w.v.ID != "brief" || h.Find("body").Value != "local" || !strings.Contains(w.v.Message, "冲突") {
		t.Fatalf("conflict lost draft: %q", w.v.Message)
	}
	if b, err := os.ReadFile(filepath.Join(dir, "brief.md")); err != nil || string(b) != "other" {
		t.Fatal("overwrote conflicting file")
	}
	send("discard")
	send("nav-select-brief")
	if h.Find("body").Value != "other" {
		t.Fatal("reopen reused stale data")
	}
}

func TestNavigationFilterAndOverflow(t *testing.T) {
	w, h, send := setup(t, t.TempDir(), false)
	send("nav-toggle-project")
	if h.Find("nav-select-brief") != nil || w.v.ID != "brief" {
		t.Fatal("collapse must hide child without closing tab")
	}
	send("query", "项目简报")
	if h.Find("nav-select-brief") == nil || h.Find("nav-toggle-project") != nil || h.Find("nav-select-notes") != nil {
		t.Fatal("filtered tree should show matching paths")
	}
	send("clear")
	if h.Find("nav-select-brief") != nil {
		t.Fatal("lost previous expansion state")
	}
	send("reveal")
	if h.Find("nav-select-brief") == nil {
		t.Fatal("cannot locate active document")
	}
	send("expand")
	send("nav-next")
	if w.v.Tree.Page != 2 {
		t.Fatal("second tree page not reached")
	}
	send("nav-prev")
	send("nav-select-notes")
	send("nav-select-plan")
	send("nav-select-design")
	send("nav-select-research")
	if h.Find("docs-next") == nil || h.Find("docs-activate-research") == nil || len(w.v.Tabs.Items) != 4 {
		t.Fatal("overflow tab must be visible")
	}
	send("docs-next")
	if w.v.ID != "brief" || h.Find("nav-select-brief") == nil {
		t.Fatal("tab navigation lost selection")
	}
	send("docs-prev")
	if w.v.ID != "research" {
		t.Fatal("previous tab did not wrap")
	}
	send("query", "missing document")
	if h.Find("nav-empty") == nil || h.Find("body") == nil {
		t.Fatal("no matches hid editor")
	}
}

func TestCloseLastTabAndFailedLoad(t *testing.T) {
	dir := t.TempDir()
	w, h, send := setup(t, dir, false)
	for len(w.v.Tabs.Items) > 0 {
		send("docs-close-" + w.v.ID)
	}
	if h.Find("body") != nil || h.Find("docs-empty") == nil || w.v.ID != "" {
		t.Fatal("last close should leave the tree available")
	}
	if err := os.WriteFile(filepath.Join(dir, "brief.md"), []byte{255}, 0600); err != nil {
		t.Fatal(err)
	}
	send("nav-select-brief")
	if w.v.ID != "" || w.v.Message == "" {
		t.Fatal("invalid source opened for editing")
	}
	if err := os.WriteFile(filepath.Join(dir, "brief.md"), []byte("bad\x01control"), 0600); err != nil {
		t.Fatal(err)
	}
	send("nav-select-brief")
	if w.v.ID != "" {
		t.Fatal("render-incompatible source replaced the editor")
	}
	send("nav-select-notes")
	if w.v.ID != "notes" || h.Find("body") == nil {
		t.Fatal("cannot open another document")
	}
}
