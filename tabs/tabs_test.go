package tabs_test

import (
	"math"
	"slices"
	"strconv"
	"testing"

	"github.com/akapril/tailnative/tabs"
)

func TestEmptyAndDisabled(t *testing.T) {
	if _, err := tabs.New(nil, 0); err == nil {
		t.Fatal("accepted a zero limit")
	}
	for _, items := range [][]tabs.Tab{nil, {{ID: "locked", Label: "Locked", Disabled: true, Closable: true}}} {
		bar, err := tabs.New(items, 1)
		if err != nil {
			t.Fatal(err)
		}
		if bar.Active() != "" || bar.Move(1) || bar.Activate("locked") || bar.Close("locked") {
			t.Fatal("no selectable tabs")
		}
		v := bar.View()
		if len(v.Items) != len(items) || v.HasPrev || v.HasNext || v.Overflow {
			t.Fatalf("invalid empty or disabled view %+v", v)
		}
		if len(items) > 0 && (v.Items[0].Active || !v.Items[0].Disabled) {
			t.Fatal("disabled tab rendered as enabled or active")
		}
		if err := bar.Open(tabs.Tab{ID: "new", Label: "New", Closable: true}); err != nil {
			t.Fatal(err)
		}
		v = bar.View()
		if bar.Active() != "new" || v.HasPrev || v.HasNext || bar.Move(-1) || !v.Items[0].Active || v.Items[0].ID != "new" {
			t.Fatal("opening from empty or disabled tabs did not expose the sole available tab")
		}
		if !bar.Close("new") || bar.Active() != "" || len(bar.View().Items) != len(items) {
			t.Fatal("closing the last enabled tab left a stale active ID")
		}
	}
}

func TestSetTabsValidatesBeforeReplacingState(t *testing.T) {
	items := []tabs.Tab{{ID: "a", Label: "Note"}, {ID: "b", Label: "Note", Dirty: true}}
	bar, err := tabs.New(items, 1)
	if err != nil {
		t.Fatal(err)
	}
	if !bar.Activate("b") {
		t.Fatal("tabs with matching labels must be independently addressable")
	}
	for _, invalid := range []tabs.Tab{{ID: "x", Label: "duplicate"}, {ID: " ", Label: "blank ID"}, {ID: "a", Label: "\t\u3000"}} {
		if err := bar.SetTabs([]tabs.Tab{{ID: "x", Label: "valid"}, invalid}); err == nil {
			t.Errorf("accepted %+v", invalid)
		}
		if !slices.Equal(bar.Items(), items) || bar.Active() != "b" || bar.View().Items[0].ID != "b" {
			t.Fatal("failed replacement changed the active item or viewport")
		}
	}
	items[1].ID = "changed"
	bar.Items()[1].Dirty = false
	bar.View().Items[0].ID = "leaked"
	if got := bar.Items()[1]; got.ID != "b" || !got.Dirty {
		t.Fatalf("external mutation leaked into %+v", got)
	}
	if _, err := tabs.New(items, -1); err == nil {
		t.Fatal("negative limit accepted")
	}
	if _, err := tabs.New([]tabs.Tab{{ID: "a"}}, 1); err == nil {
		t.Fatal("blank initial label accepted")
	}
}

func TestSetTabsPreservesActiveIDOrChoosesSuccessor(t *testing.T) {
	a := tabs.Tab{ID: "a", Label: "A"}
	b := tabs.Tab{ID: "b", Label: "B"}
	c := tabs.Tab{ID: "c", Label: "C"}
	d := tabs.Tab{ID: "d", Label: "D", Disabled: true}
	bar, err := tabs.New([]tabs.Tab{d, b, c, a}, 1)
	if err != nil {
		t.Fatal(err)
	}
	if bar.Active() != "b" {
		t.Fatal("did not skip the disabled first item")
	}
	for _, tt := range []struct {
		items  []tabs.Tab
		active string
	}{
		{[]tabs.Tab{a, c, b, d}, "b"},
		{[]tabs.Tab{a, b, c, d}, "b"},
		{[]tabs.Tab{a, d, c}, "c"},
		{[]tabs.Tab{a, d, {ID: "c", Label: "C", Disabled: true}, b}, "b"},
		{[]tabs.Tab{a, d}, "a"},
		{nil, ""},
		{[]tabs.Tab{d, c}, "c"},
	} {
		if err := bar.SetTabs(tt.items); err != nil {
			t.Fatal(err)
		}
		if bar.Active() != tt.active {
			t.Fatalf("items %+v selected %q, want %q", tt.items, bar.Active(), tt.active)
		}
		if tt.active != "" && bar.View().Items[0].ID != tt.active {
			t.Fatal("current tab outside single-item viewport")
		}
	}
}

func TestOpenExistingPreservesMetadataAndDirtyCloseGuard(t *testing.T) {
	locked := tabs.Tab{ID: "lock", Label: "Locked", Disabled: true, Closable: true}
	note := tabs.Tab{ID: "n", Label: "Note", Dirty: true, Closable: true}
	bar, err := tabs.New([]tabs.Tab{locked, note, {ID: "home", Label: "Home"}}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !bar.Activate("home") || bar.Close("home") || bar.Activate("lock") || bar.Close("lock") || bar.Activate("missing") || bar.Close("missing") || bar.SetDirty("missing", true) {
		t.Fatal("invalid activation or close")
	}
	for _, tab := range []tabs.Tab{{ID: "lock", Label: "Unlocked"}, {ID: "new", Label: "Blocked", Disabled: true}, {ID: "new", Label: " "}, {ID: " ", Label: "Invalid"}} {
		if err := bar.Open(tab); err == nil || bar.Active() != "home" || len(bar.Items()) != 3 {
			t.Fatalf("invalid open changed state %+v", tab)
		}
	}
	if err := bar.Open(tabs.Tab{ID: "n", Label: "Renamed", Disabled: true}); err != nil {
		t.Fatal(err)
	}
	if got := bar.Items(); len(got) != 3 || got[1] != note || bar.Active() != "n" || bar.Close("n") {
		t.Fatal("reopening overwrote the existing draft")
	}
	item := bar.View().Items[0]
	if item.ID != "n" || !item.Active || !item.Closable || !item.Dirty || item.Label != "Note" {
		t.Fatalf("lost draft metadata %+v", item)
	}
	if !bar.SetDirty("n", false) || !bar.Close("n") || bar.Active() != "home" {
		t.Fatal("confirmed close failed")
	}
	if err := bar.Open(tabs.Tab{ID: "n", Label: "Fresh", Closable: true}); err != nil || bar.Active() != "n" || !bar.SetDirty("n", true) || bar.Close("n") {
		t.Fatal("reopening a closed ID did not produce a fresh draft")
	}
}

func TestCloseActivePrefersRightAndKeepsOtherActiveIDs(t *testing.T) {
	bar, err := tabs.New([]tabs.Tab{
		{ID: "a", Label: "A", Closable: true},
		{ID: "b", Label: "B", Closable: true},
		{ID: "skip", Label: "Skip", Disabled: true},
		{ID: "c", Label: "C", Closable: true},
		{ID: "d", Label: "D", Closable: true},
	}, 2)
	if err != nil {
		t.Fatal(err)
	}
	if !bar.Activate("b") || !bar.Close("b") || bar.Active() != "c" {
		t.Fatal("close should prefer the next enabled item")
	}
	if !bar.Close("c") || bar.Active() != "d" || !bar.Close("d") || bar.Active() != "a" {
		t.Fatal("close did not fall back to the left")
	}
	for _, id := range []string{"x", "y"} {
		if err := bar.Open(tabs.Tab{ID: id, Label: id, Closable: true}); err != nil {
			t.Fatal(err)
		}
	}
	if !bar.Activate("x") || !bar.Close("a") || !bar.Close("y") || bar.Active() != "x" || bar.Move(1) {
		t.Fatal("closing inactive items moved the selection")
	}
}

func TestMoveWrapsAcrossDisabledRunsWithoutMountingAllTabs(t *testing.T) {
	items := make([]tabs.Tab, 10000)
	for i := range items {
		items[i] = tabs.Tab{ID: strconv.Itoa(i), Label: "Record", Disabled: i != 0 && i != 5000 && i != 9999}
	}
	bar, err := tabs.New(items, 3)
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		delta   int
		active  string
		changed bool
	}{
		{0, "0", false}, {-1, "9999", true}, {1, "0", true}, {2, "9999", true}, {-4, "5000", true}, {3, "5000", false},
		{math.MaxInt, "9999", true}, {math.MinInt, "0", true},
	} {
		if bar.Move(tt.delta) != tt.changed || bar.Active() != tt.active {
			t.Fatalf("delta %d got %q want %q", tt.delta, bar.Active(), tt.active)
		}
		v := bar.View()
		if !v.HasNext || !v.HasPrev || !v.Overflow || len(v.Items) != 3 {
			t.Fatalf("unexpected navigation state %+v", v)
		}
		active := 0
		for _, item := range v.Items {
			if item.Active {
				if item.Disabled || item.ID != tt.active {
					t.Fatalf("bad active item %+v", item)
				}
				active++
			}
		}
		if active != 1 {
			t.Fatalf("active tab missing or duplicated in %+v", v)
		}
	}
}
