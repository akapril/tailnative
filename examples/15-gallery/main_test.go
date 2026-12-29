package main

import (
	"os"
	"strconv"
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/widgets"
)

func galleryForTest(t *testing.T, tag string) (*gallery, *tn.Headless) {
	t.Helper()
	g := newGallery(tag)
	h, err := g.app.Headless(ui, g, false)
	if err != nil {
		t.Fatal(err)
	}
	return g, h
}

func TestGalleryCatalog(t *testing.T) {
	lib := widgets.All()
	names := map[string]bool{}
	for _, def := range lib {
		names[def.Name] = true
	}
	for _, group := range pages {
		for _, it := range group {
			if !names[it.Tag] {
				t.Fatal("duplicate or unregistered", it.Tag)
			}
			delete(names, it.Tag)
			if _, err := os.Stat("../../docs/" + it.Doc + ".md"); err != nil {
				t.Fatal(err)
			}
			src := snippet(ui, it.Tag)
			if !strings.HasPrefix(src, "<"+it.Tag+" ") {
				t.Fatal("missing example", it.Tag)
			}
			if _, err := lib.Compile(src); err != nil {
				t.Fatal(it.Tag, err)
			}
		}
	}
	if len(names) > 0 {
		t.Fatal("missing demos", names)
	}
}

func TestGalleryNavigation(t *testing.T) {
	g, h := galleryForTest(t, "ui-chart")
	for _, dark := range []bool{false, true} {
		g.app.TriggerThemeChange(dark)
		var err error
		h, err = g.app.Headless(ui, g, dark)
		if err != nil {
			t.Fatal(err)
		}
		send := sender(t, h)
		for i, items := range pages {
			send("group-" + strconv.Itoa(i))
			for _, it := range items {
				send("nav-" + it.Tag)
				demo := h.Find("demo")
				if g.Tag != it.Tag || demo == nil || demo.W != 760 || demo.H != 440 || len(demo.Children) != 1 {
					t.Fatalf("%s: unexpected preview geometry: %+v", it.Name, demo)
				}
				send("show-code")
				if !g.Code || g.Source == "" {
					t.Fatal("empty code for", it.Tag)
				}
				send("reset")
				if g.Code || h.Find("demo").Key == demo.Key {
					t.Fatal("did not remount", it.Tag)
				}
			}
		}
	}
}

func sender(t *testing.T, h *tn.Headless) func(...string) {
	t.Helper()
	return func(actions ...string) {
		t.Helper()
		for _, action := range actions {
			parts := strings.SplitN(action, " ", 3)
			event, value := "click", ""
			if len(parts) > 1 {
				event = parts[1]
			}
			if len(parts) > 2 {
				value = parts[2]
			}
			if err := h.Send(parts[0], event, tn.Event{Value: value}); err != nil {
				t.Fatal(action, err)
			}
		}
	}
}

func TestSearchAndBasicControls(t *testing.T) {
	g, h := galleryForTest(t, "ui-chart")
	send := sender(t, h)
	send("find change heLLo", "start-over", "find change 徽标", "find submit")
	if g.Tag != "ui-badge" {
		t.Fatal(g.Tag)
	}
	send("approve", "clear")
	if !g.Basic.Approved {
		t.Fatal("badge not updated")
	}
	send("nav-ui-field", "title change <b>海边</b>")
	if h.Find("echo").Text != "预览   /   <b>海边</b>" {
		t.Fatal(h.Find("echo").Text)
	}
	send("nav-ui-search", "search change 手记", "submit")
	if !strings.Contains(g.Basic.Result, "找到 2 条") {
		t.Fatal(g.Basic.Result)
	}
	send("erase", "nav-ui-pager", "next", "next")
	if h.Find("next") != nil || h.Find("story").Text != "城市夜色" {
		t.Fatal("end of pager")
	}
	send("prev", "nav-ui-empty-state", "create", "copy")
	if !g.Basic.Created || g.Status == "" || !strings.Contains(g.Source, `<slot name="actions">`) {
		t.Fatal(g.Source)
	}
	send("remove", "find change ui-GRAPH", "find submit")
	if g.Tag != "ui-graph" || g.Basic.Created {
		t.Fatal(g.Tag)
	}
}

func TestGalleryOverlays(t *testing.T) {
	g, h := galleryForTest(t, "ui-dialog")
	send := sender(t, h)
	send("trigger", "dialog-cancel", "trigger", "dialog-confirm")
	if !g.Basic.Archived || g.Basic.Open {
		t.Fatal(g.Basic)
	}
	send("restore", "nav-ui-toast", "trigger", "undo")
	if g.Basic.Archived || g.Basic.Open {
		t.Fatal(g.Basic)
	}
	send("trigger", "nav-ui-popover", "trigger", "green")
	if g.Basic.Color != "绿色" || h.Find("toast-close") != nil {
		t.Fatal(g.Basic)
	}
	send("nav-ui-context-menu", "trigger contextmenu", "menu-item-archive")
	if !g.Basic.Archived || g.Basic.Open {
		t.Fatal(g.Basic)
	}
	send("nav-ui-command-palette", "commands", "cmd-query change Chart", "cmd-query submit")
	if g.Tag != "ui-chart" || g.Palette.Open {
		t.Fatal(g.Tag)
	}
}
