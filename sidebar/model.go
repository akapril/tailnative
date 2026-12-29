// Package sidebar keeps a navigation list and its breadcrumb in sync.
package sidebar

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/akapril/tailnative/treeview"
)

// Model holds one selection and the sidebar width state. Use it on one
// goroutine and bind both widgets to the same View.
type Model struct {
	tree      *treeview.Tree
	collapsed bool
	shortcuts map[string]string
}

// View is an independent snapshot. Selected is the stable destination ID.
// Label retains the full text of the current destination.
type View struct {
	Selected, Label string
	Collapsed       bool
	Rows            []Row
	Crumbs          []Crumb
}

// Row keeps a full label, a bounded button caption and a short caption for
// collapsed navigation. Depth remains exact when the visual indent is capped.
type Row struct {
	ID, Label, Display, Short, Indent     string
	Depth                                 int
	Branch, Selected, Disabled, Collapsed bool
}

// Crumb represents a destination or a noninteractive ellipsis. The current
// destination is rendered as a label, even if it has children.
type Crumb struct {
	ID, Label, Display          string
	Current, Disabled, Ellipsis bool
}

// New accepts treeview's flat node format. An empty initial ID selects the
// first enabled destination in tree order, if one exists.
func New(nodes []treeview.Node, selected string) (*Model, error) {
	t, err := treeview.New(nodes, math.MaxInt)
	if err != nil {
		return nil, err
	}
	t.ExpandAll()
	if selected == "" {
		selected = t.FirstMatch()
	}
	if !t.Select(selected) {
		return nil, fmt.Errorf("sidebar: unavailable destination %q", selected)
	}
	return &Model{tree: t}, nil
}

// Selected returns the current ID, or "" when no destination is available.
func (m *Model) Selected() string { return m.tree.Selected() }

// Select activates an enabled destination. An invalid ID leaves the
// selection and its breadcrumb unchanged.
func (m *Model) Select(id string) bool { return id != "" && m.tree.Select(id) }

// Toggle switches between full and compact captions without changing pages.
func (m *Model) Toggle() { m.collapsed = !m.collapsed }

// SetNodes follows the selected ID even if it moved. If unavailable,
// it selects the closest surviving enabled ancestor from the old path,
// then the first enabled row. Invalid input leaves navigation unchanged.
func (m *Model) SetNodes(nodes []treeview.Node) error {
	old := m.tree.Path(m.Selected())
	if err := m.tree.SetNodes(nodes); err != nil {
		return err
	}
	m.tree.ExpandAll()
	if m.Selected() != "" {
		return nil
	}
	for i := len(old) - 2; i >= 0; i-- {
		if m.tree.Select(old[i].ID) {
			return nil
		}
	}
	m.tree.Select(m.tree.FirstMatch())
	return nil
}

// SetShortcuts replaces compact captions by destination ID. Each caption
// must be one to three visible characters. Pass nil to restore row numbers.
func (m *Model) SetShortcuts(labels map[string]string) error {
	if len(labels) == 0 {
		m.shortcuts = nil
		return nil
	}
	next := make(map[string]string, len(labels))
	for _, r := range m.tree.View().Rows {
		if label, ok := labels[r.ID]; ok {
			if strings.TrimSpace(label) == "" || utf8.RuneCountInString(label) > 3 ||
				strings.IndexFunc(label, func(r rune) bool { return r < 32 || r == 0xfffe || r == 0xffff }) >= 0 {
				return fmt.Errorf("sidebar: invalid short caption for %q", r.ID)
			}
			next[r.ID] = label
		}
	}
	if len(labels) != len(next) {
		return fmt.Errorf("sidebar: unknown shortcut destination")
	}
	m.shortcuts = next
	return nil
}

// Some native buttons derive their minimum width from the entire label.
// Bound their captions before layout. Allow two columns for non-ASCII
// runes and keep the original strings available to the application.
func caption(label string, columns int) string {
	end := 0
	for i, r := range label {
		if columns >= 2 {
			end = i
		}
		columns--
		if r > 127 {
			columns--
		}
		if columns < 0 {
			return label[:end] + "…"
		}
	}
	return label
}

// View includes all rows so the host's scroll container can expose each
// destination. Long breadcrumbs retain the root, parent and current page.
func (m *Model) View() View {
	rows := m.tree.View().Rows
	v := View{Selected: m.Selected(), Collapsed: m.collapsed, Rows: make([]Row, len(rows))}
	for i, r := range rows {
		short := m.shortcuts[r.ID]
		if short == "" {
			short = strconv.Itoa(i + 1)
		}
		v.Rows[i] = Row{
			ID: r.ID, Label: r.Label, Display: caption(r.Label, 20-2*min(r.Depth, 6)),
			Short: short, Indent: r.Indent, Depth: r.Depth, Branch: r.Branch,
			Selected: r.Selected, Disabled: r.Disabled, Collapsed: m.collapsed,
		}
	}
	path := m.tree.Path(v.Selected)
	for i, n := range path {
		if i > 0 && i < len(path)-2 {
			if i == 1 {
				v.Crumbs = append(v.Crumbs, Crumb{Ellipsis: true})
			}
			continue
		}
		current := i == len(path)-1
		if current {
			v.Label = n.Label
		}
		v.Crumbs = append(v.Crumbs, Crumb{ID: n.ID, Label: n.Label, Display: caption(n.Label, 8), Current: current, Disabled: n.Disabled})
	}
	return v
}
