package tailnative

import (
	"strconv"
	"testing"
)

func windowFixture(first, count int) *Node {
	n := &Node{Tag: "div", Key: "issues", Style: Style{ScrollY: true}, W: 300, H: 200}
	for i := range count {
		key := strconv.Itoa(first + i)
		n.Children = append(n.Children, &Node{Tag: "button", Key: key, Value: key, Text: key, Y: float64(i * 40), H: 40, W: 280, Events: map[string]string{"click": "pick" + key}})
	}
	return n
}

func TestScrollWindowReusesNativeIDs(t *testing.T) {
	var lists scrollWindows
	var rec Reconciler
	n := windowFixture(0, 10000)
	lists.project(n)
	_, prev := rec.Reconcile(n)
	for _, top := range []float64{1007, 2007, 2047, 4047} {
		if !lists.scroll(n, top) {
			t.Fatal("missing window change")
		}
		next := lists.reproject(n)
		if lists.managed(n) || !lists.managed(next) || len(next.Children) > 16 {
			t.Fatal("stale or unbounded projection")
		}
		ops, rn := rec.Reconcile(next)
		if top > 1007 {
			for _, op := range ops {
				if op.Op == PatchCreate || op.Op == PatchRemove {
					t.Fatalf("unexpected remount at %v: %+v", top, op)
				}
			}
		}
		for _, row := range rn.Children[:len(rn.Children)-1] {
			v := strconv.Itoa(int(row.Node.Y / 40))
			if row.Node.Value != v || row.Node.Events["click"] != "pick"+v {
				t.Fatalf("stale binding %+v", row.Node)
			}
			for _, old := range prev.Children {
				if old.Node.Value == v && old.ID != row.ID {
					t.Fatal("overlapping key lost ID")
				}
			}
		}
		prev, n = rn, next
	}
	if end := n.Children[len(n.Children)-1]; end.Y+end.H != 400000 {
		t.Fatal("document height")
	}
}

func TestScrollWindowAnchor(t *testing.T) {
	var lists scrollWindows
	n := windowFixture(0, 100)
	lists.project(n)
	lists.scroll(n, 1007.5)
	n = lists.reproject(n)
	check := func(next *Node, want float64) {
		t.Helper()
		lists.project(next)
		if got, ok := lists.offset(next); !ok || got != want {
			t.Fatalf("top %v managed %v, want %v", got, ok, want)
		}
		n = next
	}
	check(windowFixture(-3, 103), 1127.5)
	next := windowFixture(-3, 103)
	next.Children[28].Key = "replacement"
	check(next, 1127.5)
	check(windowFixture(0, 100), 1007.5)
	check(windowFixture(0, 26), 840)
	lists.scroll(n, 0)
	check(windowFixture(-1, 27), 0)
}

func TestScrollWindowFallback(t *testing.T) {
	for _, change := range []func(*Node){
		func(n *Node) { n.Children[0].Key = "" },
		func(n *Node) { n.Children[0].Key = n.Children[1].Key },
		func(n *Node) { n.Children[0].Tag = "input" },
		func(n *Node) { n.Events = map[string]string{"scroll": "bound"} },
	} {
		n := windowFixture(0, 100)
		change(n)
		var lists scrollWindows
		lists.project(n)
		if lists.managed(n) || len(n.Children) != 100 {
			t.Fatal("unsafe list was projected")
		}
	}
}
