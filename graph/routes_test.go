package graph

import (
	"testing"

	"github.com/akapril/tailnative/canvas"
)

// A narrow board has only 46 units between neighboring cards. The long
// diagonal from copy to design must not reuse the direct proof and art links.
func TestIndependentRoutes(t *testing.T) {
	n := Network{Nodes: []Node{{"brief", "选题"}, {"copy", "文稿"}, {"proof", "校对"}, {"publish", "发布"}, {"design", "设计"}, {"art", "插画"}},
		Edges: []Edge{{"brief", "copy"}, {"brief", "art"}, {"copy", "proof"}, {"copy", "design"}, {"art", "design"}, {"proof", "publish"}, {"design", "publish"}}}
	boxes := make([]PlacedNode, 6)
	for i, slot := range []int{4, 1, 2, 7, 10, 9} {
		boxes[i] = PlacedNode{X: 23 + slot%4*190, Y: (slot/4*2+1)*400/6 - 24, W: 144, H: 48}
	}
	checkRoutes(t, n, boxes)
	// Keep the straight branches straight so no turn can look like a join.
	v, err := Draw(n, 760, 400, boxes, "")
	if err != nil {
		t.Fatal(err)
	}
	scene, err := canvas.Decode(v.Scene)
	if err != nil {
		t.Fatal(err)
	}
	for _, row := range []int{66, 333} {
		ok := false
		for _, op := range scene.Ops {
			if op.X == 359 && op.A == 401 && op.Y == row && op.B == row {
				ok = true
			}
		}
		if !ok {
			t.Errorf("missing direct connection in row %d", row)
		}
	}
	ring, err := Layout(n, 760, 400, "")
	if err != nil {
		t.Fatal(err)
	}
	checkRoutes(t, n, ring.Nodes)

	pair := Network{Nodes: n.Nodes[1:3], Edges: []Edge{{"copy", "proof"}, {"proof", "copy"}}}
	checkRoutes(t, pair, boxes[1:3])
}

func checkRoutes(t *testing.T, n Network, boxes []PlacedNode) {
	t.Helper()
	overlap := func(a, b, c, d int) bool { return min(max(a, b), max(c, d)) > max(min(a, b), min(c, d)) }
	var geometry map[canvas.Op]bool
	for _, selected := range []string{"", "copy"} {
		v, err := Draw(n, 760, 400, boxes, selected)
		if err != nil {
			t.Fatal(err)
		}
		scene, err := canvas.Decode(v.Scene)
		if err != nil {
			t.Fatal(err)
		}
		seen := map[canvas.Op]bool{}
		tips := map[point]int{}
		for _, o := range scene.Ops {
			o.RGB, o.Width = 0, 0
			if o.X != o.A && o.Y != o.B {
				tips[point{o.X, o.Y}]++
			} else {
				for p := range seen {
					if p.X != p.A && p.Y != p.B {
						continue
					}
					if overlap(p.X, p.A, o.X, o.A) && p.Y == o.Y && p.Y == p.B && o.Y == o.B ||
						overlap(p.Y, p.B, o.Y, o.B) && p.X == o.X && p.X == p.A && o.X == o.A {
						t.Fatalf("shared path %+v %+v", p, o)
					}
				}
			}
			if geometry != nil && !geometry[o] {
				t.Fatalf("selection changed path %+v", o)
			}
			seen[o] = true
		}
		if len(tips) != len(n.Edges) {
			t.Fatalf("shared arrowhead %v", tips)
		}
		for _, wings := range tips {
			if wings != 2 {
				t.Fatal("arrowhead", tips)
			}
		}
		if geometry != nil && len(geometry) != len(seen) {
			t.Fatal("selection changed geometry")
		}
		geometry = seen
	}
}

func BenchmarkDenseLayout(b *testing.B) {
	n := makeNetwork(MaxNodes)
	for i := 0; i < MaxEdges; i++ {
		a := i % MaxNodes
		target := (a + 7 + i/MaxNodes) % MaxNodes
		n.Edges = append(n.Edges, Edge{n.Nodes[a].ID, n.Nodes[target].ID})
	}
	for b.Loop() {
		if _, err := Layout(n, 760, 400, "0"); err != nil {
			b.Fatal(err)
		}
	}
}
