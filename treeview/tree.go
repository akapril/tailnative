// Package treeview manages expandable hierarchies and paged selection in Go.
package treeview

import (
	"errors"
	"fmt"
	"strings"
)

// Node describes one item. An empty Parent denotes a root. A disabled node
// may be expanded but cannot be selected.
type Node struct {
	ID, Parent, Label string
	Disabled          bool
}

// View contains the current page of rows and the total visible count.
type View struct {
	Rows               []Row
	Page, Pages, Count int
	Filtering          bool
}

// Row preserves the full depth even when visual indentation is capped.
// Branch reports whether the node has children in the original hierarchy.
type Row struct {
	ID, Label, Indent                               string
	Depth                                           int
	Branch, Expanded, Selected, Disabled, Filtering bool
}

type entry struct {
	Node
	folded                  string
	parent, depth, position int
	branch, open            bool
	match, childMatch       bool
}

func (n *entry) expanded(filtering bool) bool {
	if filtering {
		return n.childMatch
	}
	return n.open
}

// Tree owns an in-memory hierarchy. Construct it with New and use it on
// one goroutine. Its root at index zero is private and always expanded.
type Tree struct {
	nodes           []entry
	index           map[string]int
	order, visible  []int
	selected, query string
	page, pageSize  int
}

// New creates a collapsed tree. Children may precede their parents.
// Siblings and roots retain input order. Page size must be positive.
func New(nodes []Node, pageSize int) (*Tree, error) {
	if pageSize <= 0 {
		return nil, errors.New("treeview: page size must be positive")
	}
	t := &Tree{page: 1, pageSize: pageSize}
	if err := t.SetNodes(nodes); err != nil {
		return nil, err
	}
	return t, nil
}

// SetNodes replaces the tree, retaining expansion, selection, filter and
// page where possible. Invalid input leaves the original tree intact.
func (t *Tree) SetNodes(nodes []Node) error {
	next := Tree{
		nodes: make([]entry, len(nodes)+1), index: make(map[string]int, len(nodes)),
		order: make([]int, 0, len(nodes)), visible: make([]int, 0, len(nodes)),
		page: t.page, pageSize: t.pageSize, query: t.query,
	}
	next.nodes[0] = entry{depth: -1, open: true}
	for i, n := range nodes {
		if strings.TrimSpace(n.ID) == "" || strings.TrimSpace(n.Label) == "" {
			return fmt.Errorf("treeview: blank ID or label at node %d", i+1)
		}
		if next.index[n.ID] != 0 {
			return fmt.Errorf("treeview: duplicate ID %q", n.ID)
		}
		next.index[n.ID] = i + 1
		next.nodes[i+1] = entry{Node: n, folded: strings.ToLower(n.Label)}
		if n.ID == t.selected && !n.Disabled {
			next.selected = n.ID
		}
	}
	// Prepend siblings in reverse order. Temporary links avoid a separate
	// children allocation per branch in deep hierarchies.
	links := make([]struct{ first, sibling int }, len(next.nodes))
	for i := len(nodes); i > 0; i-- {
		n := &next.nodes[i]
		p := next.index[n.Parent]
		if p == 0 && n.Parent != "" {
			return fmt.Errorf("treeview: unknown parent %q of %q", n.Parent, n.ID)
		}
		n.parent = p
		links[i].sibling, links[p].first = links[p].first, i
	}
	// Preorder traversal without recursion. Every node has one parent, so
	// any component unreachable from the synthetic root contains a cycle.
	for i := links[0].first; i != 0; {
		n := &next.nodes[i]
		n.depth = next.nodes[n.parent].depth + 1
		next.order = append(next.order, i)
		if links[i].first != 0 {
			n.branch = true
			if old := t.index[n.ID]; old != 0 {
				n.open = t.nodes[old].open
			}
			i = links[i].first
			continue
		}
		for i != 0 && links[i].sibling == 0 {
			i = next.nodes[i].parent
		}
		i = links[i].sibling
	}
	if len(next.order) != len(nodes) {
		return errors.New("treeview: cycle in parent links")
	}
	next.rebuild()
	*t = next
	return nil
}

// Filter matches case-insensitive label substrings plus their ancestors and
// returns to page one. A blank query restores the saved branch expansion.
// Expansion commands have no effect while filtering.
func (t *Tree) Filter(query string) {
	t.query = strings.ToLower(strings.TrimSpace(query))
	t.page = 1
	t.rebuild()
}

func (t *Tree) rebuild() {
	if t.query != "" {
		for i := range t.nodes {
			t.nodes[i].childMatch = false
		}
		// Children are visited before parents, so a match propagates up
		// each edge once even when every item in a long chain matches.
		for i := len(t.order) - 1; i >= 0; i-- {
			n := &t.nodes[t.order[i]]
			n.match = n.childMatch || strings.Contains(n.folded, t.query)
			if n.match {
				t.nodes[n.parent].childMatch = true
			}
		}
	}
	t.visible = t.visible[:0]
	for _, i := range t.order {
		n := &t.nodes[i]
		p := &t.nodes[n.parent]
		n.position = -1
		if t.query != "" {
			if !n.match {
				continue
			}
		} else if !p.open || p.position < 0 {
			continue
		}
		n.position = len(t.visible)
		t.visible = append(t.visible, i)
	}
	t.page = min(t.page, t.Pages())
}

// Toggle changes one branch. It returns false during filtering and for
// unknown IDs or leaves. Collapsing keeps the selection and nested expansion.
func (t *Tree) Toggle(id string) bool {
	n := &t.nodes[t.index[id]]
	if t.query != "" || !n.branch {
		return false
	}
	n.open = !n.open
	t.rebuild()
	return true
}

// Expanded reports the effective expansion, including temporary search paths.
func (t *Tree) Expanded(id string) bool {
	i := t.index[id]
	return i != 0 && t.nodes[i].expanded(t.query != "")
}

// ExpandAll opens every branch outside filter mode.
func (t *Tree) ExpandAll() { t.setAll(true) }

// CollapseAll closes every branch outside filter mode.
func (t *Tree) CollapseAll() { t.setAll(false) }

func (t *Tree) setAll(open bool) {
	if t.query != "" {
		return
	}
	for _, i := range t.order {
		t.nodes[i].open = open && t.nodes[i].branch
	}
	t.rebuild()
}

// Select reveals a node and switches to its page. An empty ID clears the
// selection. Unknown, disabled and filtered-out IDs leave the tree unchanged.
func (t *Tree) Select(id string) bool {
	if id == "" {
		t.selected = ""
		return true
	}
	i := t.index[id]
	if i == 0 || t.nodes[i].Disabled {
		return false
	}
	n := &t.nodes[i]
	if n.position < 0 {
		if t.query != "" {
			return false
		}
		for p := n.parent; p != 0; p = t.nodes[p].parent {
			t.nodes[p].open = true
		}
		t.rebuild()
	}
	t.selected = id
	t.page = n.position/t.pageSize + 1
	return true
}

// Selected returns the selected ID even if the row is hidden.
func (t *Tree) Selected() string { return t.selected }

// Move steps through enabled visible nodes, crossing pages. If the current
// page has no selected row, movement starts at its first or last enabled
// node and continues past entirely disabled pages. Bounds never wrap.
func (t *Tree) Move(delta int) bool {
	if delta == 0 || len(t.visible) == 0 {
		return false
	}
	step := 1
	if delta < 0 {
		step = -1
	}
	i := t.index[t.selected]
	pos := t.nodes[i].position
	if i == 0 || pos < 0 || pos/t.pageSize+1 != t.page {
		delta = step
		start := (t.page - 1) * t.pageSize
		pos = start - 1
		if step < 0 {
			pos = start + min(len(t.visible)-start, t.pageSize)
		}
	}
	for pos += step; pos >= 0 && pos < len(t.visible); pos += step {
		n := &t.nodes[t.visible[pos]]
		if !n.Disabled {
			delta -= step
			if delta == 0 {
				t.selected = n.ID
				t.page = pos/t.pageSize + 1
				return true
			}
		}
	}
	return false
}

// Page returns the current one-based page number.
func (t *Tree) Page() int { return t.page }

// Pages returns the number of pages, including one for an empty result.
func (t *Tree) Pages() int { return (max(1, t.Count())-1)/t.pageSize + 1 }

// Count counts all visible rows across pages, including disabled rows.
func (t *Tree) Count() int { return len(t.visible) }

// GoTo changes pages without changing selection. Invalid pages return false.
func (t *Tree) GoTo(page int) bool {
	if page < 1 || page > t.Pages() {
		return false
	}
	t.page = page
	return true
}

var indents = [...]string{"pl-[0px]", "pl-[16px]", "pl-[32px]", "pl-[48px]", "pl-[64px]", "pl-[80px]", "pl-[96px]"}

// View formats only the current page. Root nodes have depth zero.
func (t *Tree) View() View {
	tail := t.visible[(t.page-1)*t.pageSize:]
	page := tail[:min(len(tail), t.pageSize)]
	v := View{Page: t.page, Pages: t.Pages(), Count: t.Count(), Filtering: t.query != "", Rows: make([]Row, len(page))}
	for j, i := range page {
		n := &t.nodes[i]
		v.Rows[j] = Row{
			ID: n.ID, Label: n.Label, Depth: n.depth, Indent: indents[min(n.depth, len(indents)-1)],
			Branch: n.branch, Expanded: n.expanded(v.Filtering),
			Selected: n.ID == t.selected, Disabled: n.Disabled, Filtering: v.Filtering,
		}
	}
	return v
}

// Path returns a snapshot from the root through id, independent of the
// current filter and expanded rows. An unknown ID returns nil.
func (t *Tree) Path(id string) []Node {
	i := t.index[id]
	if i == 0 {
		return nil
	}
	path := make([]Node, t.nodes[i].depth+1)
	for i != 0 {
		n := &t.nodes[i]
		path[n.depth] = n.Node
		i = n.parent
	}
	return path
}

// FirstMatch returns the first enabled visible node whose own label matches
// the current filter. Context-only ancestors are skipped. The lookup does
// not move the cursor or allocate page snapshots.
func (t *Tree) FirstMatch() string {
	for _, i := range t.visible {
		n := &t.nodes[i]
		if !n.Disabled && strings.Contains(n.folded, t.query) {
			return n.ID
		}
	}
	return ""
}
