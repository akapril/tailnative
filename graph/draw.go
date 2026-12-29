package graph

import (
	"errors"
	"fmt"

	"github.com/akapril/tailnative/canvas"
)

// Draw routes arrows between manually positioned rectangles. Supply
// rectangles in network order. An omitted Node inherits the network entry.
func Draw(n Network, width, height int, nodes []PlacedNode, selected string) (View, error) {
	if err := n.Validate(); err != nil {
		return View{}, err
	}
	if width < 1 || height < 1 || width > canvas.MaxSize || height > canvas.MaxSize || len(nodes) != len(n.Nodes) {
		return View{}, errors.New("graph: invalid viewport or position count")
	}
	v := View{Width: width, Height: height, Nodes: append([]PlacedNode(nil), nodes...)}
	byID := make(map[string]*PlacedNode, len(nodes))
	for i, p := range v.Nodes {
		if p.ID != "" && p.ID != n.Nodes[i].ID || p.X < 0 || p.Y < 0 || p.W <= 0 || p.H <= 0 || p.W > width-p.X || p.H > height-p.Y {
			return View{}, fmt.Errorf("graph: invalid rectangle %d", i)
		}
		for _, q := range v.Nodes[:i] {
			if p.X < q.X+q.W && p.X+p.W > q.X && p.Y < q.Y+q.H && p.Y+p.H > q.Y {
				return View{}, errors.New("graph: overlapping rectangles")
			}
		}
		p.Node = n.Nodes[i]
		p.Caption = Caption(p.Label, p.W)
		p.In, p.Out = 0, 0
		p.Selected, p.Adjacent = p.ID == selected, false
		v.Nodes[i] = p
		byID[p.ID] = &v.Nodes[i]
	}
	if selected != "" && byID[selected] == nil {
		return View{}, errors.New("graph: unknown selection")
	}
	for _, e := range n.Edges {
		a, b := byID[e.From], byID[e.To]
		a.Out++
		b.In++
		if a.Selected {
			b.Adjacent = true
		}
		if b.Selected {
			a.Adjacent = true
		}
	}
	// Reserve straight lanes first. Declaration order breaks ties and
	// selection affects only the paint order, never the geometry.
	occupied := make(lanes)
	paths := make([][]point, len(n.Edges))
	for _, straight := range []bool{true, false} {
		for i, e := range n.Edges {
			a, b := byID[e.From], byID[e.To]
			if straight != (a.X+a.W/2 == b.X+b.W/2 || a.Y+a.H/2 == b.Y+b.H/2) {
				continue
			}
			path := v.route(*a, *b, occupied)
			if len(path) == 0 {
				// A shifted port can be blocked by another manual rectangle.
				path = v.route(*a, *b, nil)
			}
			if len(path) == 0 {
				return View{}, fmt.Errorf("graph: no clear lane for %q to %q", e.From, e.To)
			}
			paths[i] = path
			for j, p := range path[1:] {
				k, s := segment(path[j], p)
				occupied[k] = append(occupied[k], s)
			}
		}
	}
	scene := canvas.Scene{Width: width, Height: height}
	// Paint the selected neighborhood last so it remains legible at crossings.
	for _, active := range []bool{false, true} {
		for i, e := range n.Edges {
			a, b := byID[e.From], byID[e.To]
			if active != (a.Selected || b.Selected) {
				continue
			}
			path := paths[i]
			color, stroke := uint32(0x7286b3), 2
			if a.Selected {
				color, stroke = 0x0dafa3, 3
			}
			if b.Selected {
				color, stroke = 0x6366f1, 3
			}
			for i, p := range path[1:] {
				prev := path[i]
				scene.Line(prev.x, prev.y, p.x, p.y, stroke, color)
			}
			end, prev := path[len(path)-1], path[len(path)-2]
			dx, dy := sign(end.x-prev.x), sign(end.y-prev.y)
			for _, s := range []int{-4, 4} {
				scene.Line(end.x, end.y, end.x-7*dx+s*dy, end.y-7*dy+s*dx, stroke, color)
			}
		}
	}
	var err error
	v.Scene, err = scene.Encode()
	if err != nil {
		return View{}, err
	}
	return v, nil
}

type point struct{ x, y int }

func abs(v int) int  { return max(v, -v) }
func sign(k int) int { return min(1, max(-1, k)) }

type port struct{ tip, outer point }

func ports(n PlacedNode) [4]port {
	x, y := n.X+n.W/2, n.Y+n.H/2
	r, b := n.X+n.W, n.Y+n.H
	return [4]port{
		{point{r + 2, y}, point{r + 12, y}},
		{point{n.X - 2, y}, point{n.X - 12, y}},
		{point{x, b + 2}, point{x, b + 12}},
		{point{x, n.Y - 2}, point{x, n.Y - 12}},
	}
}

// Orthogonal centerlines retain a two-unit gap around every button.
func (v View) clear(a, b point) bool {
	x0, x1 := min(a.x, b.x), max(a.x, b.x)
	y0, y1 := min(a.y, b.y), max(a.y, b.y)
	if x0 < 0 || y0 < 0 || x1 > v.Width || y1 > v.Height {
		return false
	}
	for _, n := range v.Nodes {
		if x0 < n.X+n.W+2 && x1 > n.X-2 && y0 < n.Y+n.H+2 && y1 > n.Y-2 {
			return false
		}
	}
	return true
}

// Try direct elbows and centered lanes first. For skip edges, also consider
// the clear channels just outside each obstacle. Fewer bends break ties.
func (v View) route(a, b PlacedNode, occupied lanes) []point {
	var best []point
	cost := int(^uint(0) >> 1)
	try := func(points ...point) {
		path := points[:0]
		score := 0
		for _, p := range points {
			i := len(path)
			if i > 0 {
				q := path[i-1]
				if p == q {
					continue
				}
				if p.x != q.x && p.y != q.y {
					return
				}
				score += abs(p.x-q.x) + abs(p.y-q.y)
				if score >= cost || !v.clear(q, p) {
					return
				}
				score += 3 * occupied.overlap(q, p)
				if score >= cost {
					return
				}
				if i >= 2 {
					r := path[i-2]
					if r.x == q.x && q.x == p.x || r.y == q.y && q.y == p.y {
						// Reject routes that double back across an arrow.
						if (p.x-q.x)*(q.x-r.x)+(p.y-q.y)*(q.y-r.y) <= 0 {
							return
						}
						path[i-1] = p
						continue
					}
					score += 20
				}
			}
			path = append(path, p)
		}
		if len(path) > 1 && score < cost {
			best = append(best[:0], path...)
			cost = score
		}
	}
	sources, targets := occupied.ports(a, b), occupied.ports(b, a)
	for _, s := range sources {
		if !v.clear(s.tip, s.outer) {
			continue
		}
		for _, t := range targets {
			if !v.clear(t.tip, t.outer) {
				continue
			}
			u, w := s.outer, t.outer
			if abs(s.tip.x-t.tip.x)+abs(s.tip.y-t.tip.y) >= cost {
				continue
			}
			across := func(x int) { try(s.tip, u, point{x, u.y}, point{x, w.y}, w, t.tip) }
			along := func(y int) { try(s.tip, u, point{u.x, y}, point{w.x, y}, w, t.tip) }
			across((u.x + w.x) / 2)
			along((u.y + w.y) / 2)
			try(s.tip, u, point{u.x, w.y}, w, t.tip)
			try(s.tip, u, point{w.x, u.y}, w, t.tip)
			for _, n := range v.Nodes {
				across(n.X - 12)
				across(n.X + n.W + 12)
				along(n.Y - 12)
				along(n.Y + n.H + 12)
			}
		}
	}
	return best
}
