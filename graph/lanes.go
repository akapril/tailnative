package graph

// Only collinear segments compete for a lane. Independent lines can cross
// at a point without creating a false junction.
type lane struct {
	vertical bool
	at       int
}
type span struct{ lo, hi int }
type lanes map[lane][]span

func segment(a, b point) (lane, span) {
	if a.x == b.x {
		return lane{true, a.x}, span{min(a.y, b.y), max(a.y, b.y)}
	}
	return lane{false, a.y}, span{min(a.x, b.x), max(a.x, b.x)}
}

func (l lanes) overlap(a, b point) int {
	k, s := segment(a, b)
	var shared int
	for _, p := range l[k] {
		shared += max(0, min(s.hi, p.hi)-max(s.lo, p.lo))
	}
	return shared
}

// Keep at most one candidate per side. Move a busy port toward its peer
// first, then try the other side of the midpoint. This avoids multiplying
// the number of possible routes by the number of incident edges.
func (l lanes) ports(n, to PlacedNode) [4]port {
	choices := ports(n)
	for i, p := range choices {
		if l.overlap(p.tip, p.outer) == 0 {
			continue
		}
		gap, delta := n.H, to.Y+to.H/2-p.tip.y
		if i >= 2 {
			gap, delta = n.W, to.X+to.W/2-p.tip.x
		}
		offset := min(12, gap/2-6)
		if offset < 8 {
			continue
		}
		if delta < 0 {
			offset = -offset
		}
		for _, shift := range []int{offset, -offset} {
			q := p
			if i < 2 {
				q.tip.y += shift
				q.outer.y += shift
			} else {
				q.tip.x += shift
				q.outer.x += shift
			}
			if l.overlap(q.tip, q.outer) == 0 {
				choices[i] = q
				break
			}
		}
	}
	return choices
}
