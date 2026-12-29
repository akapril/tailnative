// Package diagram lays out directed acyclic graphs by dependency depth.
package diagram

import (
	"errors"

	"github.com/akapril/tailnative/canvas"
	"github.com/akapril/tailnative/graph"
)

var ErrCycle = errors.New("diagram: directed cycle")

// Layout places each node after its last prerequisite. Layers preserve
// declaration order. Wide views favor left-to-right flow.
func Layout(n graph.Network, width, height int, selected string) (graph.View, error) {
	if err := n.Validate(); err != nil {
		return graph.View{}, err
	}
	if width < 1 || height < 1 || width > canvas.MaxSize || height > canvas.MaxSize {
		return graph.View{}, errors.New("diagram: invalid viewport")
	}
	if len(n.Nodes) == 0 {
		return graph.Draw(n, width, height, nil, selected)
	}
	index := make(map[string]int, len(n.Nodes))
	for i, v := range n.Nodes {
		index[v.ID] = i
	}
	degree := make([]int, len(n.Nodes))
	children := make([][]int, len(n.Nodes))
	for _, e := range n.Edges {
		a, b := index[e.From], index[e.To]
		degree[b]++
		children[a] = append(children[a], b)
	}
	var queue []int
	for i, d := range degree {
		if d == 0 {
			queue = append(queue, i)
		}
	}
	depth := make([]int, len(n.Nodes))
	for i := 0; i < len(queue); i++ {
		k := queue[i]
		for _, j := range children[k] {
			depth[j] = max(depth[j], depth[k]+1)
			degree[j]--
			if degree[j] == 0 {
				queue = append(queue, j)
			}
		}
	}
	if len(queue) != len(n.Nodes) {
		return graph.View{}, ErrCycle
	}
	var layers [][]int
	maxRows := 0
	for i, d := range depth {
		for len(layers) <= d {
			layers = append(layers, nil)
		}
		layers[d] = append(layers[d], i)
		maxRows = max(maxRows, len(layers[d]))
	}
	nodes := make([]graph.PlacedNode, len(n.Nodes))
	best := 0
	for _, vertical := range []bool{false, true} {
		cols, rows := len(layers), maxRows
		if vertical {
			cols, rows = rows, cols
		}
		sx, sy := width/cols, height/rows
		w, h := min(116, sx-32), min(44, sy-28)
		if w < 52 || h < 26 || w*h <= best {
			continue
		}
		best = w * h
		for k, group := range layers {
			for slot, i := range group {
				x, y := (width-cols*sx)/2+k*sx, (height-len(group)*sy)/2+slot*sy
				if vertical {
					x, y = (width-len(group)*sx)/2+slot*sx, (height-rows*sy)/2+k*sy
				}
				nodes[i] = graph.PlacedNode{X: x + (sx-w)/2, Y: y + (sy-h)/2, W: w, H: h}
			}
		}
	}
	if best == 0 {
		// Very long pipelines and very wide layers can exceed either axis.
		// Fold topological order into alternating rows to keep successive
		// pipeline steps adjacent across a row boundary.
		for cols := 1; cols <= len(nodes); cols++ {
			rows := (len(nodes) + cols - 1) / cols
			sx, sy := width/cols, height/rows
			w, h := min(116, sx-32), min(44, sy-28)
			if w < 52 || h < 26 || w*h <= best {
				continue
			}
			best = w * h
			for j, i := range queue {
				row, col := j/cols, j%cols
				if row%2 == 1 {
					col = cols - 1 - col
				}
				nodes[i] = graph.PlacedNode{X: (width-cols*sx)/2 + col*sx + (sx-w)/2, Y: (height-rows*sy)/2 + row*sy + (sy-h)/2, W: w, H: h}
			}
		}
	}
	if best == 0 {
		return graph.View{}, errors.New("diagram: viewport too small for this network")
	}
	return graph.Draw(n, width, height, nodes, selected)
}
