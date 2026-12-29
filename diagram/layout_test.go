package diagram_test

import (
	"errors"
	"strconv"
	"testing"

	"github.com/akapril/tailnative/diagram"
	"github.com/akapril/tailnative/graph"
)

func TestLayeredDAG(t *testing.T) {
	n := graph.Network{Nodes: []graph.Node{{ID: "a", Label: "A"}, {ID: "b", Label: "B"}, {ID: "c", Label: "C"}, {ID: "d", Label: "D"}}, Edges: []graph.Edge{
		{From: "a", To: "b"}, {From: "a", To: "c"}, {From: "b", To: "d"}, {From: "c", To: "d"}, {From: "a", To: "d"},
	}}
	v, err := diagram.Layout(n, 760, 400, "a")
	if err != nil {
		t.Fatal(err)
	}
	a, b, c, d := v.Nodes[0], v.Nodes[1], v.Nodes[2], v.Nodes[3]
	if !(a.X < b.X && b.X == c.X && c.X < d.X && b.Y < c.Y && a.Y == d.Y) {
		t.Fatal("order", v)
	}
	n.Edges = append(n.Edges, graph.Edge{From: "d", To: "a"})
	if _, err := diagram.Layout(n, 760, 400, ""); !errors.Is(err, diagram.ErrCycle) {
		t.Fatal(err)
	}
	n.Edges = []graph.Edge{{From: "x", To: "a"}}
	if _, err := diagram.Layout(n, 760, 400, ""); err == nil {
		t.Fatal("invalid endpoint")
	}
}

func TestCompactPipelines(t *testing.T) {
	var n graph.Network
	for i := 0; i <= 12; i++ {
		for _, size := range [][2]int{{760, 400}, {320, 500}} {
			if _, err := diagram.Layout(n, size[0], size[1], ""); err != nil {
				t.Fatal(i, size, err)
			}
		}
		n.Nodes = append(n.Nodes, graph.Node{ID: strconv.Itoa(i), Label: "处理节点"})
		if i > 0 {
			n.Edges = append(n.Edges, graph.Edge{From: strconv.Itoa(i - 1), To: strconv.Itoa(i)})
		}
	}
	if _, err := diagram.Layout(n, 80, 80, ""); err == nil {
		t.Fatal("undersized")
	}
}
