package sortablelist

import "testing"

func TestRows(t *testing.T) {
	items := []Item{{ID: "a"}, {ID: "b"}, {ID: "c"}, {ID: "fixed", Disabled: true}, {ID: "d"}}
	if _, err := New([]Item{{ID: ""}}); err == nil {
		t.Fatal("empty")
	}
	l, err := New(items)
	if err != nil {
		t.Fatal(err)
	}
	items[0].ID = "b"
	if l.SetItems(items) == nil || !l.Select("b") || l.Selected() != "b" || l.Select("fixed") || l.Select("missing") {
		t.Fatal("selection")
	}
	if !l.Hover("a\nc") || !l.View().Rows[2].Hover || l.Hover("a\nc") || !l.Hover("a\n") {
		t.Fatal("preview")
	}
	if !l.Drop("a\nc") || l.Drop("c\nc") || l.Drop("c\nd") || l.Drop("d\nfixed") || l.Drop("bad") {
		t.Fatal("drop")
	}
	if !l.Step("a", -1) || !l.Step("a", 1) || l.Step("d", 1) || l.Step("a", 0) || l.Step("missing", 1) {
		t.Fatal("step")
	}
	got := l.Items()
	for i, k := range []string{"b", "c", "a", "fixed", "d"} {
		if got[i].ID != k {
			t.Fatal(got)
		}
	}
	got[0].ID = "oops"
	if l.Items()[0].ID != "b" || l.Selected() != "a" || !l.Move("a", "b") {
		t.Fatal("snapshot")
	}
	if err := l.SetItems([]Item{{ID: "b"}, {ID: "a"}}); err != nil || l.Selected() != "a" {
		t.Fatal("stable selection")
	}
	if err := l.SetItems(nil); err != nil || l.Selected() != "" {
		t.Fatal("empty reset")
	}
}
