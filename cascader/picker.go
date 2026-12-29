// Package cascader selects one leaf by navigating a hierarchy one level at a time.
package cascader

import (
	"slices"
	"strings"

	"github.com/akapril/tailnative/treeview"
)

// Picker holds the committed leaf separately from the current browsing path.
// Use one picker per field on the UI thread.
type Picker struct {
	tree               *treeview.Tree
	children           map[string][]treeview.Node
	chosen, trail      []treeview.Node
	size, page, active int
	open               bool
}

// View contains a committed label and the breadcrumb and rows being browsed.
type View struct {
	Label, Trail                    string
	Open, HasBack, HasPrev, HasNext bool
	Page, Pages, Count              int
	Rows                            []Row
}

// Row identifies either a branch to enter or a leaf to commit.
type Row struct {
	ID, Label                          string
	Branch, Disabled, Active, Selected bool
}

// New creates a closed picker. Only enabled leaves with enabled ancestors
// are selectable. Children can precede parents in the input.
func New(nodes []treeview.Node, pageSize int) (*Picker, error) {
	t, err := treeview.New(nodes, pageSize)
	if err != nil {
		return nil, err
	}
	p := &Picker{tree: t, size: pageSize, page: 1, active: -1}
	p.index(nodes)
	return p, nil
}

func (p *Picker) index(nodes []treeview.Node) {
	p.children = make(map[string][]treeview.Node)
	for _, n := range nodes {
		p.children[n.Parent] = append(p.children[n.Parent], n)
	}
}

// SetNodes keeps a still-available leaf by ID and resets browsing to its
// new level or the roots. Invalid input leaves even the cursor unchanged.
func (p *Picker) SetNodes(nodes []treeview.Node) error {
	if err := p.tree.SetNodes(nodes); err != nil {
		return err
	}
	p.index(nodes)
	open := p.open
	if !p.SetSelected(p.Selected()) {
		p.SetSelected("")
	}
	if open {
		p.Open()
	}
	return nil
}

func last(path []treeview.Node) string {
	if len(path) == 0 {
		return ""
	}
	return path[len(path)-1].ID
}

func label(path []treeview.Node) string {
	parts := make([]string, len(path))
	for i, n := range path {
		parts[i] = n.Label
	}
	return strings.Join(parts, " / ")
}

// SetSelected commits an available leaf and closes the panel. An empty ID
// clears the field. Rejected IDs leave the picker unchanged.
func (p *Picker) SetSelected(id string) bool {
	path := p.tree.Path(id)
	if id != "" && (len(path) == 0 || len(p.children[id]) > 0) {
		return false
	}
	for _, n := range path {
		if n.Disabled {
			return false
		}
	}
	p.chosen = path
	p.Close()
	return true
}

func (p *Picker) Selected() string { return last(p.chosen) }
func (p *Picker) IsOpen() bool     { return p.open }

func (p *Picker) level() []treeview.Node { return p.children[last(p.trail)] }
func (p *Picker) pages() int             { return (max(1, len(p.level()))-1)/p.size + 1 }
func (p *Picker) bounds() (int, int) {
	start := (p.page - 1) * p.size
	return start, start + min(len(p.level())-start, p.size)
}

// show restores the row just left when backing out of a branch.
func (p *Picker) show(trail []treeview.Node, focus string) {
	p.trail = trail
	if focus != "" {
		for i, n := range p.level() {
			if n.ID == focus {
				p.active = i
				p.page = i/p.size + 1
				return
			}
		}
	}
	p.goTo(1)
}

func (p *Picker) goTo(page int) bool {
	if !p.open || page < 1 || page > p.pages() {
		return false
	}
	p.page, p.active = page, -1
	start, end := p.bounds()
	for i := start; i < end; i++ {
		if !p.level()[i].Disabled {
			p.active = i
			break
		}
	}
	return true
}

// Open shows the committed leaf's siblings or the roots if empty.
func (p *Picker) Open() {
	if p.open {
		return
	}
	p.open = true
	if len(p.chosen) == 0 {
		p.show(nil, "")
		return
	}
	// Drilling after Back must never overwrite the saved selection.
	p.show(slices.Clone(p.chosen[:len(p.chosen)-1]), p.Selected())
}

// Close discards unfinished navigation.
func (p *Picker) Close() {
	p.open, p.trail, p.page, p.active = false, nil, 1, -1
}

// Current returns the highlighted ID, or "" for no active row.
func (p *Picker) Current() string {
	if p.active < 0 {
		return ""
	}
	return p.level()[p.active].ID
}

func (p *Picker) move(step int) bool {
	if !p.open {
		p.Open()
		return true
	}
	i := p.active
	if i < 0 {
		start, end := p.bounds()
		i = start - 1
		if step < 0 {
			i = end
		}
	}
	level := p.level()
	for i += step; i >= 0 && i < len(level); i += step {
		if !level[i].Disabled {
			p.active, p.page = i, i/p.size+1
			return true
		}
	}
	return false
}

// Choose enters an enabled branch or commits an enabled leaf. Only IDs on
// the current visible page are accepted.
func (p *Picker) Choose(id string) bool {
	if !p.open {
		return false
	}
	start, end := p.bounds()
	for _, n := range p.level()[start:end] {
		if n.ID != id || n.Disabled {
			continue
		}
		if len(p.children[id]) == 0 {
			return p.SetSelected(id)
		}
		p.show(append(p.trail, n), "")
		return true
	}
	return false
}

// Action handles trigger, navigation and footer commands.
func (p *Picker) Action(cmd string) bool {
	switch cmd {
	case "toggle":
		if p.open {
			p.Close()
		} else {
			p.Open()
		}
	case "close":
		p.Close()
	case "clear":
		return p.SetSelected("")
	case "back":
		if len(p.trail) == 0 {
			return false
		}
		p.show(p.trail[:len(p.trail)-1], last(p.trail))
	case "prev":
		return p.goTo(p.page - 1)
	case "next":
		return p.goTo(p.page + 1)
	case "up":
		return p.move(-1)
	case "down":
		return p.move(1)
	case "submit":
		return p.Choose(p.Current())
	default:
		return false
	}
	return true
}

// View returns an independent snapshot. Closed panels have no result rows.
func (p *Picker) View() View {
	v := View{Open: p.open, Label: label(p.chosen), Page: p.page, Pages: 1}
	if !p.open {
		return v
	}
	level := p.level()
	v.Trail, v.HasBack = label(p.trail), len(p.trail) > 0
	v.Count, v.Pages = len(level), p.pages()
	v.HasPrev, v.HasNext = p.page > 1, p.page < v.Pages
	start, end := p.bounds()
	v.Rows = make([]Row, end-start)
	for i, n := range level[start:end] {
		v.Rows[i] = Row{ID: n.ID, Label: n.Label, Disabled: n.Disabled, Branch: len(p.children[n.ID]) > 0, Active: start+i == p.active, Selected: n.ID == p.Selected()}
	}
	return v
}
