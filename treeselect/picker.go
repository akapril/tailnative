// Package treeselect provides a single-choice, searchable tree picker.
package treeselect

import (
	"strings"

	"github.com/akapril/tailnative/treeview"
)

// Picker uses a tree's selection as a temporary keyboard cursor. Browsing
// never changes the committed ID. Use one picker per field on the UI thread.
type Picker struct {
	tree                   *treeview.Tree
	open                   bool
	selected, label, query string
}

// View contains the field text and, while open, one page of tree rows.
type View struct {
	Label, Query                      string
	Open, Filtering, HasPrev, HasNext bool
	Page, Pages, Count                int
	Rows                              []Row
}

// Row distinguishes the keyboard cursor from the committed option.
type Row struct {
	ID, Label, Indent                                       string
	Depth                                                   int
	Branch, Expanded, Filtering, Active, Selected, Disabled bool
}

// New creates a closed picker with collapsed branches.
func New(nodes []treeview.Node, pageSize int) (*Picker, error) {
	t, err := treeview.New(nodes, pageSize)
	if err != nil {
		return nil, err
	}
	return &Picker{tree: t}, nil
}

// SetNodes preserves a valid selection by ID, follows new parents and
// reapplies the current search. An invalid replacement has no effect.
func (p *Picker) SetNodes(nodes []treeview.Node) error {
	if err := p.tree.SetNodes(nodes); err != nil {
		return err
	}
	if !p.commit(p.selected) {
		p.commit("")
	}
	if p.open {
		if p.query != "" {
			p.Input(p.query)
		} else {
			p.focus()
		}
	}
	return nil
}

func (p *Picker) commit(id string) bool {
	path := p.tree.Path(id)
	if id != "" && (len(path) == 0 || path[len(path)-1].Disabled) {
		return false
	}
	labels := make([]string, len(path))
	for i, n := range path {
		labels[i] = n.Label
	}
	p.selected, p.label = id, strings.Join(labels, " / ")
	return true
}

// SetSelected commits an enabled node by ID and dismisses the panel.
// An empty ID clears the field. Unknown or disabled IDs change nothing.
func (p *Picker) SetSelected(id string) bool {
	if !p.commit(id) {
		return false
	}
	p.Close()
	return true
}

func (p *Picker) Selected() string { return p.selected }
func (p *Picker) IsOpen() bool     { return p.open }

// Open reveals the committed row, expanding its ancestors if needed.
func (p *Picker) Open() {
	if p.open {
		return
	}
	p.open = true
	p.tree.Select(p.selected)
	if p.selected == "" {
		p.tree.GoTo(1)
		p.focus()
	}
}

// Close discards the temporary filter and cursor, preserving manual expansion.
func (p *Picker) Close() {
	p.open = false
	if p.query != "" {
		p.query = ""
		p.tree.Filter("")
	}
	p.tree.Select("")
}

// Current returns the highlighted ID, or "" for no active row.
func (p *Picker) Current() string { return p.tree.Selected() }

// focus keeps the cursor on this page, skipping disabled rows.
func (p *Picker) focus() {
	rows := p.tree.View().Rows
	for _, r := range rows {
		if r.Selected {
			return
		}
	}
	p.tree.Select("")
	for _, r := range rows {
		if !r.Disabled {
			p.tree.Select(r.ID)
			return
		}
	}
}

// Input searches labels and reveals their ancestors. A direct match gets
// initial focus so Enter on a leaf query does not select its parent.
func (p *Picker) Input(text string) {
	p.open, p.query = true, text
	p.tree.Filter(text)
	p.tree.Select(p.tree.FirstMatch())
}

func (p *Picker) visible(id string) bool {
	if p.open {
		for _, r := range p.tree.View().Rows {
			if r.ID == id {
				return true
			}
		}
	}
	return false
}

// Toggle expands or collapses a branch shown on this page. A disabled
// branch can still be expanded. Filtering controls its own expansion.
func (p *Picker) Toggle(id string) bool {
	if !p.visible(id) || !p.tree.Toggle(id) {
		return false
	}
	p.focus()
	return true
}

// Choose commits an enabled row on the visible page and closes the panel.
func (p *Picker) Choose(id string) bool {
	return p.visible(id) && p.SetSelected(id)
}

// Action handles trigger, footer and editor commands.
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
	case "prev", "next":
		delta := 1
		if cmd == "prev" {
			delta = -1
		}
		if !p.open || !p.tree.GoTo(p.tree.Page()+delta) {
			return false
		}
		p.focus()
	case "up", "down":
		if !p.open {
			p.Open()
			return true
		}
		if cmd == "up" {
			return p.tree.Move(-1)
		}
		return p.tree.Move(1)
	case "submit":
		return p.Choose(p.Current())
	default:
		return false
	}
	return true
}

// View returns an independent snapshot. Closed panels have no result rows.
func (p *Picker) View() View {
	v := View{Open: p.open, Label: p.label, Query: p.query, Page: 1, Pages: 1}
	if !p.open {
		return v
	}
	page := p.tree.View()
	v.Page, v.Pages, v.Count = page.Page, page.Pages, page.Count
	v.HasPrev, v.HasNext, v.Filtering = v.Page > 1, v.Page < v.Pages, page.Filtering
	v.Rows = make([]Row, len(page.Rows))
	for i, r := range page.Rows {
		v.Rows[i] = Row{ID: r.ID, Label: r.Label, Indent: r.Indent, Depth: r.Depth,
			Branch: r.Branch, Expanded: r.Expanded, Filtering: r.Filtering, Disabled: r.Disabled,
			Active: r.Selected, Selected: r.ID == p.selected}
	}
	return v
}
