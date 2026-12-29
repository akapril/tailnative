package main

import (
	tn "github.com/akapril/tailnative"
	"os"
	"path/filepath"
	"testing"
)

func openFolio(t *testing.T, path string, dark bool) (*catalog, func(string, string, string), *tn.Headless) {
	t.Helper()
	c, err := newCatalog(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := c.app.Headless(ui, &c.view, dark)
	if err != nil {
		t.Fatal(err)
	}
	send := func(id, key, value string) {
		t.Helper()
		if key == "" {
			key = "click"
		}
		if err := h.Send(id, key, tn.Event{Value: value}); err != nil {
			t.Fatal(id, key, err)
		}
	}
	return c, send, h
}

func TestWindowAndReadingList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pins.json")
	c, send, h := openFolio(t, path, false)
	if len(c.view.List.Rows) != 10 || c.view.Pages.Pages != 400 || h.Find("item-11") != nil {
		t.Fatal("unbounded list")
	}
	send("items", "scroll", "11616")
	if h.Find("item-250") == nil || h.Find("item-1") != nil || len(c.view.List.Rows) > 13 {
		t.Fatal("wrong end")
	}
	send("item-250", "", "")
	if c.view.Book.ID != 250 {
		t.Fatal("misdirected click")
	}
	send("pin", "", "")
	send("pages-next", "", "")
	if h.Find("item-251") == nil || c.view.List.Top != 0 || c.view.Book.ID != 251 {
		t.Fatal("new page did not start at top")
	}
	send("pages-jump", "submit", "400")
	send("items", "scroll", "12000")
	send("item-100000", "", "")
	send("pin", "", "")
	send("shelf", "", "")
	if c.view.Pages.Total != 2 || h.Find("item-250") == nil || h.Find("item-100000") == nil {
		t.Fatal("reading list")
	}
	_, again, hh := openFolio(t, path, true)
	again("shelf", "", "")
	again("item-250", "", "")
	again("pin", "", "")
	if hh.Find("item-250") != nil || hh.Find("item-100000") == nil {
		t.Fatal("remove")
	}
	send("pin", "", "")
	if !c.view.Failed || c.view.Pages.Total != 2 {
		t.Fatal("conflict")
	}
}

func TestHierarchyAndSearch(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pins.json")
	c, send, h := openFolio(t, path, true)
	send("category", "", "")
	send("category-toggle-art", "", "")
	send("category-opt-design", "", "")
	if c.view.Pages.Total == 0 || c.view.Pages.Total == records || c.view.Book.Kind != "设计" {
		t.Fatal("category")
	}
	send("area", "", "")
	send("area-opt-east", "", "")
	send("area-back", "", "")
	send("area-opt-east", "", "")
	send("area-opt-sh", "", "")
	if c.view.Area.Open || c.view.Book.Region != "上海" || c.view.Book.Kind != "设计" {
		t.Fatal("location")
	}
	send("category", "", "")
	send("category-query", "change", "摄影")
	send("category-query", "submit", "摄影")
	if c.view.Book.Kind != "摄影" || c.view.Category.Open {
		t.Fatal("search")
	}
	send("area", "", "")
	send("category", "", "")
	if h.Find("area-panel") != nil || h.Find("category-panel") == nil {
		t.Fatal("two popovers")
	}
	send("category-query", "escape", "")
	send("reset", "", "")
	send("query", "change", "F-100000")
	send("search", "", "")
	if c.view.Pages.Total != 1 || c.view.Book.ID != 100000 {
		t.Fatal("id query")
	}
	send("query", "submit", "不存在的刊物")
	if c.view.Pages.Total != 0 || h.Find("items-empty") == nil || h.Find("pin") != nil {
		t.Fatal("empty result")
	}
	send("reset", "", "")
	if c.view.Pages.Total != records || h.Find("item-1") == nil {
		t.Fatal("reset")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("filter created file")
	}
}

func TestInvalidShelf(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pins.json")
	for _, raw := range []string{"bad", "[111111]", "[1,1]", "[0]", "null"} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := newCatalog(path); err == nil {
			t.Fatal("invalid shelf", raw)
		}
	}
}

func TestEveryJournalInEveryRegion(t *testing.T) {
	pairs := map[[2]string]bool{}
	for i := 1; i <= len(branches)*len(journals); i++ {
		title, city := source(i)
		pairs[[2]string{title.id, city.ID}] = true
	}
	if len(pairs) != len(branches)*len(journals) {
		t.Fatal("missing pairs", len(pairs))
	}
}

func TestPinRemovalAndInvalidJump(t *testing.T) {
	path := filepath.Join(t.TempDir(), "pins.json")
	c, send, h := openFolio(t, path, false)
	send("pages-jump", "submit", "401")
	if c.view.Pages.Page != 1 || !c.view.Failed {
		t.Fatal("invalid jump")
	}
	send("pages-jump", "submit", "2")
	if c.view.Failed || h.Find("item-251") == nil {
		t.Fatal("recover from invalid jump")
	}
	send("pin", "", "")
	send("shelf", "", "")
	send("pin", "", "")
	if c.view.Pages.Total != 0 || h.Find("items-empty") == nil {
		t.Fatal("empty shelf")
	}
	c, _, _ = openFolio(t, path, false)
	if c.view.Count != 0 {
		t.Fatal("last entry survived")
	}
}
