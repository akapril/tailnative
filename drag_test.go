package tailnative

import "testing"

func TestDividerEvent(t *testing.T) {
	if splitAxis(nil) != "" || dragValue(200, -240) != "0" || dragValue(150, 20.5) != "171" {
		t.Fatal("offset")
	}
	n := &Node{Tag: "div", Type: "split-x", Events: map[string]string{"drag": "resize"}}
	if splitAxis(n) != "x" {
		t.Fatal("x")
	}
	n.Type = "split-y"
	if splitAxis(n) != "y" {
		t.Fatal("y")
	}
	n.Disabled = true
	if splitAxis(n) != "" || !splitHandle(n) {
		t.Fatal("disabled")
	}
	n.Disabled = false
	n.Style.Hidden = true
	if splitAxis(n) != "" {
		t.Fatal("hidden")
	}
	n.Style.Hidden = false
	n.Tag = "button"
	if splitAxis(n) != "" {
		t.Fatal("button")
	}
	n.Tag = "div"
	n.Type = "other"
	if splitAxis(n) != "" {
		t.Fatal("type")
	}
	n.Type = "split-y"
	n.Events = nil
	if splitAxis(n) != "" {
		t.Fatal("unbound")
	}
}

func TestDividerIdentity(t *testing.T) {
	for _, key := range []string{"", "key"} {
		var r Reconciler
		next := func(kind string, disabled bool) uint32 {
			_, r := r.Reconcile(&Node{Tag: "div", Children: []*Node{{Tag: "div", Type: kind, Key: key, Disabled: disabled}}})
			return r.Children[0].ID
		}
		ordinary := next("", false)
		grip := next("split-x", false)
		if ordinary == grip || next("split-x", true) != grip || next("", false) == grip {
			t.Fatal("reused an incompatible native view")
		}
	}
}

func TestColumnAlignsCappedChild(t *testing.T) {
	for _, tc := range []struct {
		center, end bool
		x           float64
	}{{true, false, 75}, {false, true, 150}, {false, false, 0}} {
		child := &Node{Tag: "div", Style: Style{MaxWidth: 450}}
		root := &Node{Tag: "div", Style: Style{ItemsCenter: tc.center, ItemsEnd: tc.end}, Children: []*Node{child}}
		Layout(root, 600, 200)
		if child.W != 450 || child.X != tc.x {
			t.Fatalf("child (%v, %v), want (%v, 450)", child.X, child.W, tc.x)
		}
		Layout(root, 400, 200)
		if child.W != 400 || child.X != 0 {
			t.Fatalf("narrow child (%v, %v)", child.X, child.W)
		}
	}
}

func TestDividerRootReplacement(t *testing.T) {
	var r Reconciler
	next := func(kind string) uint32 {
		_, root := r.Reconcile(&Node{Tag: "div", Type: kind})
		return root.ID
	}
	box := next("")
	handle := next("split-x")
	if box == handle || next("split-y") != handle || next("") == handle {
		t.Fatal("root must be replaced when switching to or from a divider")
	}
}

func TestSplitLayoutBoundaries(t *testing.T) {
	a, b := &Node{Tag: "div", Min: 80}, &Node{Tag: "div", Min: 40}
	grip := &Node{Tag: "div", Type: "split-x", Value: "invalid"}
	n := &Node{Tag: "div", Type: "split", Children: []*Node{a, grip, b}}
	if layoutSplit(n, 220, 100) {
		t.Fatal("malformed values must fall back to normal layout")
	}
	grip.Value = "115"
	for _, w := range []float64{0, 8, 12, 13, 72, 132, 220} {
		Layout(n, w, 100)
		if a.W < 0 || b.W < 0 || grip.W != min(w, 12) || a.W != grip.X || grip.X+grip.W != b.X || b.X+b.W != w {
			t.Fatalf("width %v left %v divider %v right %v", w, a.W, grip.W, b.W)
		}
	}
	if a.W != 115 || grip.Value != "115" {
		t.Fatal("lost preference after restoring width")
	}
}
