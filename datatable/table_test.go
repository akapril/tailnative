package datatable_test

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/akapril/tailnative/datatable"
)

type item struct {
	id    string
	stock int
}

func itemID(i item) string { return i.id }

func itemColumns() []datatable.Column[item] {
	return []datatable.Column[item]{
		{Key: "id", Title: "ID", Text: itemID, Compare: func(a, b item) int { return cmp.Compare(a.id, b.id) }},
		{Key: "stock", Title: "Stock", Width: 80, Text: func(i item) string { return strconv.Itoa(i.stock) }, Compare: func(a, b item) int { return cmp.Compare(a.stock, b.stock) }},
		{Key: "note", Title: "Note", Text: itemID},
	}
}

func newItems(t testing.TB, rows []item, size int) *datatable.Table[item] {
	t.Helper()
	tab, err := datatable.New(itemColumns(), itemID, size)
	if err != nil {
		t.Fatal(err)
	}
	if err = tab.SetRows(rows); err != nil {
		t.Fatal(err)
	}
	return tab
}

func wantPage(t *testing.T, tab *datatable.Table[item], page, pages, count int, ids ...string) {
	t.Helper()
	got := []string{}
	for _, i := range tab.Rows() {
		got = append(got, i.id)
	}
	if tab.Page() != page || tab.Pages() != pages || tab.Count() != count || !slices.Equal(got, ids) {
		t.Fatalf("got page %d/%d count %d rows %v, want page %d/%d count %d rows %v", tab.Page(), tab.Pages(), tab.Count(), got, page, pages, count, ids)
	}
}

func TestRejectInvalidDefinition(t *testing.T) {
	c := itemColumns()[0]
	for _, bad := range [][]datatable.Column[item]{
		nil, {c, c}, {{Key: " ", Text: itemID}}, {{Key: "a", Width: -1, Text: itemID}}, {{Key: "a"}},
	} {
		if _, err := datatable.New(bad, itemID, 1); err == nil {
			t.Errorf("accepted columns %v", bad)
		}
	}
	if _, err := datatable.New(itemColumns(), nil, 1); err == nil {
		t.Error("accepted nil row key")
	}
	for _, size := range []int{-1, 0} {
		if _, err := datatable.New(itemColumns(), itemID, size); err == nil {
			t.Errorf("accepted page size %d", size)
		}
	}
}

func TestPageCopiesAndBounds(t *testing.T) {
	cols := itemColumns()
	tab, err := datatable.New(cols, itemID, 2)
	if err != nil {
		t.Fatal(err)
	}
	wantPage(t, tab, 1, 1, 0)
	if tab.AllSelected() || tab.Toggle("z") || tab.Move(1) || tab.Activate("z") {
		t.Fatal("empty table accepted a row")
	}
	cols[0].Key = "changed"
	tab.Columns()[0].Key = "mutated"
	if tab.Columns()[0].Key != "id" {
		t.Fatal("column config aliased")
	}
	data := []item{{"a", 1}, {"b", 2}, {"c", 3}}
	if err = tab.SetRows(data); err != nil {
		t.Fatal(err)
	}
	data[1].id = "changed"
	tab.Rows()[0].id = "mutated"
	wantPage(t, tab, 1, 2, 3, "a", "b")
	if !tab.GoTo(2) || tab.GoTo(0) || tab.GoTo(3) || tab.ID(tab.Rows()[0]) != "c" {
		t.Fatal("invalid page navigation")
	}
	wantPage(t, tab, 2, 2, 3, "c")
	wantPage(t, newItems(t, data, math.MaxInt), 1, 1, 3, "a", "changed", "c")
}

func TestStableSortFilterAndReset(t *testing.T) {
	tab := newItems(t, []item{{"c", 2}, {"b", 10}, {"d", 2}, {"a", 10}}, 2)
	if key, desc := tab.SortState(); key != "" || desc {
		t.Fatalf("unexpected initial sort %q %v", key, desc)
	}
	tab.GoTo(2)
	if !tab.Sort("stock") {
		t.Fatal("stock is sortable")
	}
	wantPage(t, tab, 1, 2, 4, "c", "d")
	if !tab.Sort("stock") {
		t.Fatal("could not reverse")
	}
	wantPage(t, tab, 1, 2, 4, "b", "a")
	tab.GoTo(2)
	if tab.Sort("note") || tab.Sort("missing") {
		t.Fatal("sorted unsortable column")
	}
	if key, desc := tab.SortState(); key != "stock" || !desc {
		t.Fatalf("lost sort %q %v", key, desc)
	}
	wantPage(t, tab, 2, 2, 4, "c", "d")
	tab.Filter(func(i item) bool { return i.id != "b" })
	wantPage(t, tab, 1, 2, 3, "a", "c")
	tab.Sort("id")
	wantPage(t, tab, 1, 2, 3, "a", "c")
	tab.Filter(func(item) bool { return false })
	wantPage(t, tab, 1, 1, 0)
	tab.Filter(nil)
	wantPage(t, tab, 1, 2, 4, "a", "b")
	// A different previous sort must not change tie order.
	tab.Sort("stock")
	wantPage(t, tab, 1, 2, 4, "c", "d")
}

func TestPageSelectionPersistsAcrossFilteringAndSorting(t *testing.T) {
	tab := newItems(t, []item{{"c", 2}, {"b", 10}, {"d", 2}, {"a", 10}}, 2)
	if !tab.Toggle("b") || tab.Toggle("wrong") || tab.AllSelected() {
		t.Fatal("single selection")
	}
	tab.TogglePage()
	if !tab.AllSelected() || !tab.Selected("c") {
		t.Fatal("partial selection should select whole page")
	}
	tab.GoTo(2)
	tab.Toggle("d")
	tab.Sort("id")
	if tab.AllSelected() {
		t.Fatal("selection followed index instead of ID")
	}
	tab.Filter(func(i item) bool { return i.stock == 10 })
	tab.TogglePage()
	if got := tab.SelectedIDs(); tab.SelectedCount() != 4 || !slices.Equal(got, []string{"c", "b", "d", "a"}) {
		t.Fatalf("want original row order, got %v", got)
	}
	tab.TogglePage()
	if got := tab.SelectedIDs(); tab.AllSelected() || !slices.Equal(got, []string{"c", "d"}) {
		t.Fatalf("hidden selections lost, got %v", got)
	}
	if !tab.Toggle("d") || tab.Selected("d") {
		t.Fatal("unable to deselect by ID")
	}
	tab.ClearSelection()
	if tab.SelectedCount() != 0 || len(tab.SelectedIDs()) != 0 {
		t.Fatal("selection not cleared")
	}
}

func TestSetRowsAtomicAndPrunesStaleIDs(t *testing.T) {
	tab := newItems(t, []item{{"c", 2}, {"b", 10}, {"d", 2}, {"a", 10}}, 1)
	tab.Sort("id")
	tab.Filter(func(i item) bool { return i.stock > 0 })
	tab.Activate("d")
	tab.Toggle("d")
	tab.Toggle("c")
	for _, bad := range [][]item{{{"a", 2}, {"a", 3}}, {{"a", 2}, {"", 4}}, {{"a", 3}, {" ", 5}}} {
		if err := tab.SetRows(bad); err == nil {
			t.Fatal("invalid IDs accepted")
		}
		wantPage(t, tab, 4, 4, 4, "d")
		if tab.Active() != "d" || !tab.AllSelected() || tab.SelectedCount() != 2 {
			t.Fatal("invalid update changed selection")
		}
	}
	if err := tab.SetRows([]item{{"d", 1}, {"a", 0}, {"b", 2}}); err != nil {
		t.Fatal(err)
	}
	wantPage(t, tab, 2, 2, 2, "d")
	if tab.Active() != "d" || tab.SelectedCount() != 1 || !tab.Selected("d") || tab.Toggle("c") {
		t.Fatal("stale selection after data refresh")
	}
	if err := tab.SetRows(nil); err != nil {
		t.Fatal(err)
	}
	wantPage(t, tab, 1, 1, 0)
	if tab.Active() != "" || tab.SelectedCount() != 0 {
		t.Fatal("stale IDs after clearing")
	}
}

func TestMoveAndActivateAcrossPages(t *testing.T) {
	tab := newItems(t, []item{{"a", 1}, {"b", 2}, {"c", 3}, {"d", 4}, {"e", 5}}, 2)
	for _, s := range []struct {
		delta int
		ok    bool
		page  int
		id    string
	}{
		{0, false, 1, ""}, {1, true, 1, "a"}, {-1, false, 1, "a"}, {1, true, 1, "b"},
		{1, true, 2, "c"}, {math.MaxInt, false, 2, "c"}, {-1, true, 1, "b"}, {3, true, 3, "e"}, {1, false, 3, "e"},
	} {
		if tab.Move(s.delta) != s.ok || tab.Page() != s.page || tab.Active() != s.id {
			t.Fatalf("move %d: page=%d id=%q", s.delta, tab.Page(), tab.Active())
		}
	}
	tab.GoTo(1)
	if !tab.Move(-1) || tab.Active() != "b" {
		t.Fatal("expected last row of current page")
	}
	if !tab.Activate("e") || tab.Page() != 3 || tab.Activate("z") {
		t.Fatal("invalid direct activation")
	}
	tab.Filter(func(i item) bool { return i.id != "e" })
	if tab.Active() != "e" || tab.Activate("e") || !tab.Move(1) || tab.Active() != "a" {
		t.Fatal("invalid movement with hidden active row")
	}
	if !tab.Activate("") || tab.Active() != "" || tab.SelectedCount() != 0 {
		t.Fatal("unable to clear active ID independently")
	}
}

func BenchmarkTable10K(b *testing.B) {
	data := make([]item, 10000)
	for i := range data {
		data[i] = item{strconv.Itoa(i), i * 619 % 101}
	}
	b.Run("Page", func(b *testing.B) {
		tab := newItems(b, data, 25)
		for b.Loop() {
			tab.GoTo(177)
			_ = tab.Rows()
		}
	})
	b.Run("View", func(b *testing.B) {
		tab := newItems(b, data, 25)
		for b.Loop() {
			_ = tab.View()
		}
	})
	b.Run("Move", func(b *testing.B) {
		tab := newItems(b, data, 25)
		tab.Activate("4999")
		for b.Loop() {
			tab.Move(1)
			tab.Move(-1)
		}
	})
	b.Run("Filter", func(b *testing.B) {
		tab := newItems(b, data, 25)
		for b.Loop() {
			tab.Filter(func(i item) bool { return i.stock < 10 })
		}
	})
	b.Run("Sort", func(b *testing.B) {
		tab := newItems(b, data, 25)
		for b.Loop() {
			tab.Sort("stock")
		}
	})
}
