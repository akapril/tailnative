package tailnative

import "strconv"

const (
	virtualScrollThreshold = 24
	virtualScrollOverscan  = 160.0
)

// scrollWindows projects laid-out rows onto a bounded set of native slots.
// The full source retains record keys. Only the driver's private tree sees
// slot keys, so a recycled row gets ordinary updates from Reconciler.
type scrollWindows struct {
	byPath map[string]*scrollWindow
	byNode map[*Node]*scrollWindow
}

type scrollWindow struct {
	index       map[string]int
	rows        []*Node
	first, last int
	top         float64
	slots       []string
	next        uint64
}

func (s *scrollWindows) managed(n *Node) bool { return s.byNode[n] != nil }

func (s *scrollWindows) offset(n *Node) (float64, bool) {
	if w := s.byNode[n]; w != nil {
		return w.top, true
	}
	return 0, false
}

func (s *scrollWindows) scroll(n *Node, top float64) bool {
	w := s.byNode[n]
	if w == nil {
		return false
	}
	w.top = clampScroll(n, w.rows, top)
	a, b := visibleRange(w.rows, w.top, w.top+n.H, virtualScrollOverscan)
	return a != w.first || b != w.last
}

func clampScroll(n *Node, rows []*Node, top float64) float64 {
	end := rows[len(rows)-1]
	return max(0, min(top, end.Y+end.H+n.Style.PadBottom-n.H))
}

// Only project lists whose records can safely exchange native bindings.
// Editable, nested scroll and gesture state remains on the usual mount path.
func reusableRow(n *Node) bool {
	if n.Style.ScrollY || n.Overlay != "" || n.isStage() || splitHandle(n) || dragSource(n) {
		return false
	}
	for event := range n.Events {
		if event != "click" || n.Tag != "button" {
			return false
		}
	}
	switch n.Tag {
	case "div", "section", "button", "span", "label", "p", "h1", "h2", "h3":
	default:
		return false
	}
	for _, c := range n.Children {
		if !reusableRow(c) {
			return false
		}
	}
	return true
}

// Some native font, alignment and control-class choices are mount-only.
// Reuse only matching shapes, including nested unkeyed children.
func compatibleRow(a, b *Node) bool {
	if a.Tag != b.Tag || len(a.Children) != len(b.Children) || a.Style != b.Style {
		return false
	}
	for i, c := range a.Children {
		if !compatibleRow(c, b.Children[i]) {
			return false
		}
	}
	return true
}

func (s *scrollWindows) project(root *Node) {
	old := s.byPath
	*s = scrollWindows{}
	var walk func(*Node, string)
	walk = func(n *Node, path string) {
		if n == nil || n.Style.Hidden {
			return
		}
		if n.Style.ScrollY && n.Events["scroll"] == "" && n.H > 0 && len(n.Children) > virtualScrollThreshold {
			rows := visibleChildren(n)
			index := make(map[string]int, len(rows))
			for i, c := range rows {
				if c.Key == "" || c.H <= 0 || !reusableRow(c) {
					break
				}
				index[c.Key] = i
			}
			if len(rows) > virtualScrollThreshold && len(index) == len(rows) {
				if s.byPath == nil {
					s.byPath = make(map[string]*scrollWindow)
					s.byNode = make(map[*Node]*scrollWindow)
				}
				w := projectRows(n, rows, index, old[path])
				s.byPath[path], s.byNode[n] = w, w
				return
			}
		}
		for i, c := range n.Children {
			if len(c.Children) == 0 {
				continue
			}
			part := strconv.Itoa(i)
			if c.Key != "" {
				part = "k" + strconv.Quote(c.Key)
			}
			walk(c, path+"/"+c.Tag+":"+part)
		}
	}
	if root != nil {
		walk(root, root.Tag+":"+strconv.Quote(root.Key))
	}
}

func projectRows(n *Node, rows []*Node, index map[string]int, old *scrollWindow) *scrollWindow {
	w := &scrollWindow{rows: rows, index: index}
	if old != nil {
		w.top, w.next = old.top, old.next
		// Preserve the first surviving visible record, including partial rows.
		for _, c := range old.rows[old.first:old.last] {
			if old.top == 0 {
				break
			}
			if c.Y+c.H <= old.top || c.Y >= old.top+n.H {
				continue
			}
			if i, ok := index[c.Key]; ok {
				w.top = old.top + rows[i].Y - c.Y
				break
			}
		}
		w.top = clampScroll(n, rows, w.top)
	}
	w.first, w.last = visibleRange(rows, w.top, w.top+n.H, virtualScrollOverscan)
	active := rows[w.first:w.last]
	w.slots = make([]string, len(active))
	if old != nil {
		// Reserve overlapping keys before lending any slot to a new record.
		free := make([]int, 0, len(old.slots))
		for i, key := range old.slots {
			prev := old.rows[old.first+i]
			if j, ok := index[prev.Key]; ok && j >= w.first && j < w.last && compatibleRow(prev, rows[j]) {
				w.slots[j-w.first] = key
			} else {
				free = append(free, i)
			}
		}
		for i, c := range active {
			if w.slots[i] != "" {
				continue
			}
			for j, k := range free {
				if compatibleRow(old.rows[old.first+k], c) {
					w.slots[i] = old.slots[k]
					free[j] = free[len(free)-1]
					free = free[:len(free)-1]
					break
				}
			}
		}
	}
	n.Children = make([]*Node, 0, len(active)+1)
	for i, c := range active {
		if w.slots[i] == "" {
			w.next++
			w.slots[i] = "\x00slot" + strconv.FormatUint(w.next, 10)
		}
		row := *c
		row.Key = w.slots[i]
		n.Children = append(n.Children, &row)
	}
	end := rows[len(rows)-1]
	n.Children = append(n.Children, &Node{Tag: "div", Key: "\x00end", Y: end.Y + end.H - 1, H: 1, W: 1})
	return w
}

// reproject handles a native scroll without evaluating the template or
// laying out the data source again. Keep the reconciler's old tree intact.
func (s *scrollWindows) reproject(n *Node) *Node {
	if old := s.byNode[n]; old != nil {
		a, b := visibleRange(old.rows, old.top, old.top+n.H, virtualScrollOverscan)
		if a == old.first && b == old.last {
			return n
		}
		next := *n
		*old = *projectRows(&next, old.rows, old.index, old)
		delete(s.byNode, n)
		s.byNode[&next] = old
		return &next
	}
	var next *Node
	for i, c := range n.Children {
		if c == nil || len(c.Children) == 0 {
			continue
		}
		if child := s.reproject(c); child != c {
			if next == nil {
				clone := *n
				clone.Children = append([]*Node(nil), n.Children...)
				next = &clone
			}
			next.Children[i] = child
		}
	}
	if next != nil {
		return next
	}
	return n
}
