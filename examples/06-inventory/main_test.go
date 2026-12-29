package main

import (
	tn "github.com/akapril/tailnative"
	"testing"
)

func inventoryUI(t *testing.T, dark bool) (*inventory, *tn.Headless, func(string, ...string)) {
	t.Helper()
	w, err := newInventory()
	if err != nil {
		t.Fatal(err)
	}
	h, err := w.app.Headless(ui, &w.v, dark)
	if err != nil {
		t.Fatal(err)
	}
	return w, h, func(id string, value ...string) {
		t.Helper()
		if n := h.Find(id); n == nil || n.W <= 0 || n.H <= 0 {
			t.Fatalf("no usable %s: %+v", id, n)
		}
		event, ev := "click", tn.Event{}
		if len(value) != 0 {
			event, ev.Value = "change", value[0]
		}
		if err := h.Send(id, event, ev); err != nil {
			t.Fatal(err)
		}
	}
}

func TestDraftValidationAndSave(t *testing.T) {
	w, h, send := inventoryUI(t, false)
	before := w.items[0]
	send("name", "   ")
	send("stock", "4")
	send("reserved", "5")
	send("limit", "-1")
	send("save")
	for _, id := range []string{"name-error", "reserved-error", "limit-error"} {
		if n := h.Find(id); n == nil || n.Text == "" {
			t.Fatalf("missing %s", id)
		}
	}
	send("stock", " 8 ")
	if h.Find("reserved-error").Text != "" {
		t.Fatal("stale cross-field error")
	}
	send("grid-open-WH-00002")
	if w.items[0] != before || h.Find("stock").Value != " 8 " || w.table.Active() != "WH-00001" || !w.v.Dirty {
		t.Fatal("invalid draft committed or lost")
	}
	send("name", "机身 <Pro> & 充电器")
	send("limit", "6")
	send("save")
	if w.v.Dirty || w.items[0].Stock != 8 || w.items[0].Reserved != 5 || !w.items[0].low() || w.items[0].Name != "机身 <Pro> & 充电器" {
		t.Fatalf("bad saved row %+v", w.items[0])
	}
	send("grid-open-WH-00002")
	send("name", "discard")
	send("reset")
	send("grid-open-WH-00001")
	if h.Find("name").Value != "机身 <Pro> & 充电器" || h.Find("limit").Value != "6" {
		t.Fatal("saved values lost")
	}
}

func TestSearchSelectionAndNavigation(t *testing.T) {
	w, h, send := inventoryUI(t, true)
	if w.table.Count() != 10000 || w.table.Pages() != 1000 || h.Find("grid-open-WH-00011") != nil {
		t.Fatal("expected 1000 pages of 10 rows")
	}
	send("grid-toggle-WH-00001")
	send("grid-next")
	send("grid-all")
	if w.v.Selected != 11 {
		t.Fatal("page selection lost previous page")
	}
	w.move(1)
	if w.table.Active() != "WH-00011" || w.v.ID != "WH-00011" {
		t.Fatal("keyboard navigation did not update editor")
	}
	send("grid-sort-stock")
	send("grid-sort-stock")
	if w.v.Table.Rows[0].Cells[2].Text == "0" || w.table.Page() != 1 {
		t.Fatal("descending sort failed")
	}
	send("query", "wh-00001")
	send("search")
	if w.v.Matches != 1 || h.Find("grid-toggle-WH-00001").Text != "✓" || w.v.Selected != 11 {
		t.Fatal("filtered selection lost")
	}
	send("query", "not in inventory")
	send("search")
	if h.Find("grid-empty") == nil || h.Find("grid-next") != nil {
		t.Fatal("invalid empty page")
	}
	send("clear")
	send("low")
	if w.v.Matches == 0 || w.v.Matches != w.v.Low {
		t.Fatal("incorrect low-stock filter")
	}
	send("deselect")
	if w.v.Selected != 0 {
		t.Fatal("hidden selections not cleared")
	}
	send("locate")
	if h.Find("grid-open-WH-00011") == nil {
		t.Fatal("locate did not restore active row")
	}
}

func TestEditingRowOutsideFilter(t *testing.T) {
	w, h, send := inventoryUI(t, true)
	send("name", "Fresh item")
	send("query", "WH-09999")
	send("search")
	w.move(1)
	if w.table.Active() != "WH-00001" || !w.v.Dirty {
		t.Fatal("navigation replaced a dirty draft")
	}
	send("save")
	if w.items[0].Name != "Fresh item" || h.Find("grid-open-WH-09999") == nil || w.v.Matches != 1 {
		t.Fatal("save targeted another row or reset search")
	}
	send("locate")
	if h.Find("grid-open-WH-00001") == nil {
		t.Fatal("active row was lost")
	}
}

func TestJumpPageKeepsDraftAndRejectsOutOfRange(t *testing.T) {
	w, h, send := inventoryUI(t, false)
	send("name", "A new draft")
	send("page", "1000")
	send("jump")
	if h.Find("grid-open-WH-10000") == nil || h.Find("grid-next") != nil || !w.v.Dirty || h.Find("name").Value != "A new draft" {
		t.Fatal("cannot jump with an editor open")
	}
	send("page", "1001")
	send("jump")
	if w.v.Message == "" || w.table.Page() != 1000 {
		t.Fatal("invalid destination changed the page without notice")
	}
	send("page", "1")
	send("jump")
	if h.Find("grid-prev") != nil || w.v.Message != "" || w.table.Page() != 1 {
		t.Fatal("cannot recover from invalid page")
	}
}

func TestSortedSaveUpdatesSameSelectionAndTotals(t *testing.T) {
	w, h, send := inventoryUI(t, false)
	original := w.v.Available
	send("grid-toggle-WH-00001")
	send("grid-sort-stock")
	send("stock", "99999")
	send("save")
	if w.v.Table.Page != 1000 || h.Find("grid-toggle-WH-00001") == nil || w.v.SelectedUnits != 99982 || w.v.Available != original+99999-83 {
		t.Fatal("save changed the wrong record, lost the active row or kept stale totals")
	}
}
