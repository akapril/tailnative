package choice_test

import (
	"github.com/akapril/tailnative/choice"
	"testing"
)

func TestFieldActions(t *testing.T) {
	m, err := choice.New(choice.ComboBox, []choice.Option{{ID: "1", Label: "A"}, {ID: "2", Label: "B"}}, 1, 0)
	if err != nil {
		t.Fatal(err)
	}
	if m.Action("invalid") || m.Action("next") || m.Action("submit") {
		t.Fatal("accepted invalid action")
	}
	if !m.Action("toggle") || !m.IsOpen() || !m.Action("next") || !m.Action("prev") || m.Current() != "1" {
		t.Fatal("paging")
	}
	if !m.Action("down") || !m.Action("up") || !m.Action("submit") || m.IsOpen() || m.View().Label != "A" {
		t.Fatal("keyboard choice")
	}
	if !m.Action("down") || m.Current() != "1" || !m.Action("clear") || m.View().Label != "" || !m.Action("close") || m.IsOpen() {
		t.Fatal("opening and clearing")
	}
	if !m.Action("up") || m.Current() != "1" {
		t.Fatal("opening with arrow key")
	}
}
