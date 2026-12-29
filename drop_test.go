package tailnative

import "testing"

func TestDropGesture(t *testing.T) {
	s := &Node{Tag: "div", Type: "drag-source", Value: "s", Events: map[string]string{"dragover": "over", "drop": "drop"}}
	target := &Node{Tag: "div", Type: "drop-target", Value: "t", X: 20, Y: 20, W: 60, H: 50, Events: map[string]string{"drop": "drop"}, Children: []*Node{{Tag: "span", W: 40, H: 40}}}
	root := &Node{Tag: "div", W: 100, H: 120, X: 1, Y: 10, Children: []*Node{target}}
	var g dropGesture
	check := func(x, y float64, up bool, name, value string) {
		t.Helper()
		if e := g.update(root, s, x, y, up); e.Name != name || e.Value != value {
			t.Fatalf("at %v %v, got %#v", x, y, e)
		}
	}
	g.begin(s, 21, 30)
	check(22, 31, true, "", "")
	check(23, 38, true, "", "")
	g.begin(s, 0, 0)
	check(21, 30, false, "over", "s\nt")
	check(45, 30, false, "", "")
	check(81, 30, false, "over", "s\n")
	check(35, 68, true, "drop", "s\nt")
	g.begin(s, 0, 0)
	check(23, 31, false, "over", "s\nt")
	s.Disabled = true
	check(23, 31, true, "over", "s\n")
	g.begin(s, 0, 0)
	s.Disabled = false
	check(32, 40, true, "", "")
	g.begin(s, 0, 0)
	s.Value = "new"
	check(32, 40, true, "", "")
	for _, fn := range []func(*Node){
		func(n *Node) { n.Disabled = true },
		func(n *Node) { n.Style.ScrollY = true },
		func(n *Node) { n.Style.Hidden = true },
		func(n *Node) { n.Style.HasOpacity = true },
		func(n *Node) { n.Value = "bad\nid" },
		func(n *Node) { n.Events = map[string]string{"drop": "other"} },
	} {
		b := *target
		fn(&b)
		root.Children[0] = &b
		g.begin(s, 0, 0)
		check(32, 40, true, "", "")
	}
	panel := &Node{Tag: "div", W: 100, H: 110, Overlay: "dialog"}
	root.Children = []*Node{target, panel}
	g.begin(s, 0, 0)
	check(32, 40, true, "", "")
	panel.Style.Hidden = true
	g.begin(s, 0, 0)
	check(32, 40, true, "drop", "new\nt")
}

func TestDropIdentity(t *testing.T) {
	for _, key := range []string{"", "key"} {
		var r Reconciler
		next := func(kind string) uint32 {
			_, root := r.Reconcile(&Node{Tag: "div", Children: []*Node{{Tag: "div", Type: kind, Key: key}}})
			return root.Children[0].ID
		}
		box, grip := next(""), next("drag-source")
		if box == grip || next("drag-source") != grip || next("split-x") == grip {
			t.Fatal("grip identity")
		}
	}
}

func TestDragCannotResumeAfterRebind(t *testing.T) {
	source := &Node{Tag: "div", Type: "drag-source", Value: "s", Events: map[string]string{"dragover": "over", "drop": "drop"}}
	target := &Node{Tag: "div", Type: "drop-target", Value: "t", W: 100, H: 100, Events: map[string]string{"drop": "drop"}}
	var g dropGesture
	g.begin(source, 1, 1)
	if e := g.update(target, source, 50, 50, false); e.Name != "over" {
		t.Fatal(e)
	}
	changed := *source
	changed.Value = "other"
	g.rebind(&changed)
	g.rebind(source)
	if e := g.update(target, source, 50, 50, true); e.Name != "over" || e.Value != "s\n" {
		t.Fatal(e)
	}
}
