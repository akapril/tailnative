package toolbar_test

import (
	"slices"
	"testing"

	"github.com/akapril/tailnative/toolbar"
)

func TestToolbarCommands(t *testing.T) {
	items := []toolbar.Action{
		{ID: "save", Label: "Save"},
		{ID: "pin", Label: "Pin", Toggle: true},
		{ID: "lock", Label: "Lock", Toggle: true, Disabled: true},
	}
	b, err := toolbar.New(items)
	if err != nil {
		t.Fatal(err)
	}
	items[0].Disabled = true
	if !b.Invoke("save") || b.Active("save") {
		t.Fatal("command must run without changing state")
	}
	if !b.SetActive("save", true) || !b.Invoke("save") || !b.Active("save") {
		t.Fatal("external active state lost")
	}
	if !b.Invoke("pin") || !b.Active("pin") || !b.Invoke("pin") || b.Active("pin") {
		t.Fatal("toggle")
	}
	if b.Invoke("lock") || b.Active("lock") || !b.SetDisabled("lock", false) || !b.Invoke("lock") || !b.Active("lock") {
		t.Fatal("disabled toggle")
	}
	if !b.SetDisabled("lock", true) || b.Invoke("lock") || !b.Active("lock") {
		t.Fatal("disabling should preserve state")
	}
	if b.Invoke("missing") || b.SetDisabled("missing", false) || b.SetActive("missing", true) || b.Active("missing") {
		t.Fatal("accepted a missing action")
	}
	v := b.View()
	v.Actions[0].Label = "changed"
	if b.View().Actions[0].Label != "Save" {
		t.Fatal("snapshot aliases the toolbar")
	}
}

func TestToolbarGroups(t *testing.T) {
	b, err := toolbar.New([]toolbar.Action{
		{ID: "grid", Label: "Grid", Group: "view", Active: true},
		{ID: "list", Label: "List", Group: "view"},
		{ID: "sort", Label: "Sort", Group: "order", Active: true},
		{ID: "map", Label: "Map", Group: "view", Disabled: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if b.Invoke("map") || !b.Active("grid") {
		t.Fatal("disabled item changed group")
	}
	if !b.Invoke("list") || b.Active("grid") || !b.Active("list") || !b.Active("sort") {
		t.Fatal("group selection")
	}
	if !b.Invoke("list") || !b.Active("list") {
		t.Fatal("active item should stay selected")
	}
	if !b.SetActive("grid", true) || b.Active("list") || !b.Active("grid") || !b.Active("sort") {
		t.Fatal("programmatic selection")
	}
	if !b.SetActive("sort", false) || b.Active("sort") || !b.Active("grid") {
		t.Fatal("clear one group")
	}
}

func TestToolbarAtomicReplacement(t *testing.T) {
	before := []toolbar.Action{{ID: "a", Label: "Same", Active: true}, {ID: "b", Label: "Same"}}
	b, err := toolbar.New(before)
	if err != nil {
		t.Fatal(err)
	}
	for _, bad := range [][]toolbar.Action{
		{{ID: "  ", Label: "Blank"}},
		{{ID: "a", Label: "\t"}},
		{{ID: "a", Label: "First"}, {ID: "a", Label: "Second"}},
		{{ID: "a", Label: "Toolbar", Group: " "}},
		{{ID: "a", Label: "Ambiguous", Group: "view", Toggle: true}},
		{{ID: "a", Label: "First", Group: "view", Active: true}, {ID: "b", Label: "Second", Group: "view", Active: true}},
	} {
		if _, err := toolbar.New(bad); err == nil {
			t.Fatal("invalid constructor input", bad)
		}
		if b.SetActions(bad) == nil || !slices.Equal(before, b.View().Actions) || !b.Invoke("b") {
			t.Fatal("invalid replacement changed toolbar", bad)
		}
	}
	if b.SetActions([]toolbar.Action{before[1]}) != nil || b.Invoke("a") || !b.Invoke("b") {
		t.Fatal("stale ID after replacement")
	}
	if b.SetActions(nil) != nil || b.Invoke("b") || len(b.View().Actions) != 0 {
		t.Fatal("clear")
	}
}
