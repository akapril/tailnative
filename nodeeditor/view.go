package nodeeditor

import (
	"errors"
	"github.com/akapril/tailnative/canvas"
	"github.com/akapril/tailnative/graph"
)

type View struct {
	Width, Height int
	Scene         string
	Cards         []Card
	Empty         []Cell
}
type Cell struct {
	Slot, X, Y int
	Hover      bool
}
type Card struct {
	graph.PlacedNode
	Slot  int
	Hover bool
}

// View places a 144 by 48 native card in each occupied cell. The minimum
// pitch leaves a routing lane on each side of every card.
func (e *Editor) View(width, height int) (View, error) {
	if width < e.cols*176 || height < e.rows*88 || width > canvas.MaxSize || height > canvas.MaxSize {
		return View{}, errors.New("nodeeditor: allow at least 176 by 88 per cell")
	}
	cell := func(slot int) Cell {
		x := (slot%e.cols*2 + 1) * width / (2 * e.cols)
		y := (slot/e.cols*2 + 1) * height / (2 * e.rows)
		return Cell{slot, x - 72, y - 24, e.hover == slot}
	}
	doc := e.current.doc
	used := make([]bool, e.cols*e.rows)
	nodes := make([]graph.PlacedNode, len(doc.Network.Nodes))
	for i, n := range doc.Network.Nodes {
		c := cell(doc.Slots[n.ID])
		used[c.Slot] = true
		nodes[i] = graph.PlacedNode{Node: n, X: c.X, Y: c.Y, W: 144, H: 48}
	}
	g, err := graph.Draw(doc.Network, width, height, nodes, e.Selected())
	if err != nil {
		return View{}, err
	}
	v := View{Width: width, Height: height, Scene: g.Scene}
	for _, n := range g.Nodes {
		n.Caption = graph.Caption(n.Label, n.W-40)
		k := doc.Slots[n.ID]
		v.Cards = append(v.Cards, Card{n, k, k == e.hover})
	}
	for i, busy := range used {
		if !busy {
			v.Empty = append(v.Empty, cell(i))
		}
	}
	return v, nil
}
