package graph

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/akapril/tailnative/canvas"
)

func makeNetwork(n int) Network {
	var v Network
	for i := 0; i < n; i++ {
		v.Nodes = append(v.Nodes, Node{strconv.Itoa(i), "审批处理"})
	}
	return v
}

func TestNetwork(t *testing.T) {
	n := makeNetwork(5)
	n.Edges = []Edge{{"0", "1"}, {"0", "2"}, {"1", "3"}, {"2", "3"}, {"3", "0"}}
	if err := n.Validate(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(n.Path("0", "3"), []string{"0", "1", "3"}) || n.Path("1", "4") != nil || n.Path("5", "5") != nil || !slices.Equal(n.Path("2", "2"), []string{"2"}) {
		t.Fatal("path")
	}
	v, err := Layout(n, 760, 400, "1")
	if err != nil {
		t.Fatal(err)
	}
	if p := v.Nodes[1]; !p.Selected || p.Adjacent || p.In != 1 || p.Out != 1 || !v.Nodes[0].Adjacent || !v.Nodes[3].Adjacent || v.Nodes[2].Adjacent {
		t.Fatal(v)
	}
	v.Nodes[1].Label = "changed"
	if n.Nodes[1].Label == "changed" {
		t.Fatal("mutated network")
	}
	if _, err := Layout(n, 760, 400, "unknown"); err == nil {
		t.Fatal("unknown selection")
	}
	if v, err := Layout(Network{}, 760, 400, ""); err != nil || len(v.Nodes) != 0 || v.Scene == "" {
		t.Fatal(v, err)
	}
}

func TestInvalidNetwork(t *testing.T) {
	for _, v := range []Network{
		{Nodes: []Node{{"", "a"}}}, {Nodes: []Node{{"a", " "}}}, {Nodes: []Node{{"a a", "a"}}}, {Nodes: []Node{{"a", "a"}, {"a", "x"}}},
		{Nodes: []Node{{"\xff", "a"}}}, {Nodes: []Node{{"a", "b\x00"}}}, {Nodes: []Node{{strings.Repeat("x", 65), "X"}}},
		{Nodes: makeNetwork(2).Nodes, Edges: []Edge{{"0", "1"}, {"0", "1"}}},
		{Nodes: makeNetwork(2).Nodes, Edges: []Edge{{"0", "0"}}},
		{Nodes: makeNetwork(2).Nodes, Edges: []Edge{{"1", "unknown"}}},
		makeNetwork(MaxNodes + 1), {Edges: make([]Edge, MaxEdges+1)},
	} {
		if v.Validate() == nil || v.Path("a", "a") != nil {
			t.Errorf("invalid network accepted %+v", v)
		}
	}
}

func TestRoutedGrid(t *testing.T) {
	n := makeNetwork(12)
	boxes := make([]PlacedNode, 12)
	for i := range boxes {
		boxes[i] = PlacedNode{X: 23 + i%4*190, Y: 42 + i/4*133, W: 144, H: 48}
	}
	for _, e := range []Edge{{"0", "2"}, {"0", "11"}, {"11", "0"}, {"1", "9"}, {"6", "4"}} {
		n.Edges = []Edge{e}
		v, err := Draw(n, 760, 400, boxes, e.From)
		if err != nil {
			t.Fatal(e, err)
		}
		scene, err := canvas.Decode(v.Scene)
		if err != nil || len(scene.Ops) < 4 {
			t.Fatal(scene, err)
		}
		for _, o := range scene.Ops[:len(scene.Ops)-2] {
			if o.X != o.A && o.Y != o.B {
				t.Fatal("diagonal route", o)
			}
			for _, b := range boxes {
				if min(o.X, o.A) < b.X+b.W && max(o.X, o.A) > b.X && min(o.Y, o.B) < b.Y+b.H && max(o.Y, o.B) > b.Y {
					t.Fatal("crossed node", e, b, o)
				}
			}
		}
	}
	if boxes[0].ID != "" || boxes[0].Out != 0 {
		t.Fatal("position alias")
	}
	boxes[1] = boxes[0]
	if _, err := Draw(n, 760, 400, boxes, ""); err == nil {
		t.Fatal("overlap")
	}
}

func TestCompactLayout(t *testing.T) {
	for count := 1; count <= MaxNodes; count++ {
		n := makeNetwork(count)
		for i := range n.Nodes {
			if i > 0 {
				n.Edges = append(n.Edges, Edge{"0", strconv.Itoa(i)})
			}
			if i > 1 {
				n.Edges = append(n.Edges, Edge{strconv.Itoa(i - 1), strconv.Itoa(i)})
			}
		}
		v, err := Layout(n, 760, 400, "0")
		if err != nil {
			t.Fatal(count, err)
		}
		again, err := Layout(n, 760, 400, "0")
		if err != nil || !reflect.DeepEqual(v, again) {
			t.Fatal("unstable layout")
		}
	}
	if _, err := Layout(makeNetwork(6), 64, 64, ""); err == nil {
		t.Fatal("too small")
	}
}

func TestCaption(t *testing.T) {
	if Caption("中文节点示例", 104) != "中文节点示例" || Caption("中文节点示例很长", 104) != "中文节点示…" || Caption("Hello", 1) != "…" {
		t.Fatal("caption width")
	}
}
