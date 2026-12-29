// Package choice manages searchable single, free-text and multiple selections.
package choice

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Mode determines how editing text and choosing a suggestion affect the value.
type Mode int

const (
	ComboBox     Mode = iota + 1 // A committed option, independent of search text.
	AutoComplete                 // Free text, optionally linked to a suggestion ID.
	MultiSelect                  // An ordered set of options, independent of search text.
)

// Option has a unique stable ID. Labels may repeat. Keywords supply extra
// search text, such as an abbreviation or transliteration.
type Option struct {
	ID, Label, Keywords string
	Disabled            bool
}

// Row describes one visible action. Disabled includes the selection limit.
// Active marks the keyboard cursor, Selected marks a committed value.
type Row struct {
	ID, Label                  string
	Active, Selected, Disabled bool
}

// View is an independent snapshot. Total counts all matching options, including
// disabled ones. A closed list has no results and keeps its selected summary.
type View struct {
	Open, HasPrev, HasNext, AtLimit bool
	Query, Label                    string
	Rows                            []Row
	Selected                        []Option
	Page, Pages, Total, Limit       int
}

type entry struct {
	Option
	label, keywords string // normalized once per option set
	position        int    // index in matches or -1
	selected        bool
}

// Model owns an option snapshot. Construct it with New and serialize access.
type Model struct {
	mode         Mode
	size, limit  int
	open         bool
	query        string
	options      []entry
	index        map[string]int
	selected     []string // IDs in selection order
	matches      []int    // indices into options
	page, active int      // one-based page, cursor in matches (-1 for none)
}

// New creates a closed list. Page size must be positive. A zero maximum means
// unlimited for MultiSelect. The two single-value modes accept 0 or 1.
func New(mode Mode, options []Option, pageSize, maxSelected int) (*Model, error) {
	if pageSize <= 0 || maxSelected < 0 {
		return nil, errors.New("choice: invalid page size or selection limit")
	}
	switch mode {
	case ComboBox, AutoComplete:
		if maxSelected > 1 {
			return nil, errors.New("choice: single-value mode cannot select multiple options")
		}
		maxSelected = 1
	case MultiSelect:
	default:
		return nil, errors.New("choice: unknown mode")
	}
	m := &Model{mode: mode, size: pageSize, limit: maxSelected, active: -1}
	if err := m.SetOptions(options); err != nil {
		return nil, err
	}
	return m, nil
}

// SetOptions validates before replacing the available choices. It retains the
// query and surviving enabled IDs. If an accepted suggestion disappears, its
// text remains editable without an ID.
func (m *Model) SetOptions(options []Option) error {
	index := make(map[string]int, len(options))
	next := make([]entry, len(options))
	for i, o := range options {
		if strings.TrimSpace(o.ID) == "" || strings.TrimSpace(o.Label) == "" {
			return fmt.Errorf("choice: blank ID or label at option %d", i+1)
		}
		if _, ok := index[o.ID]; ok {
			return fmt.Errorf("choice: duplicate ID %q", o.ID)
		}
		index[o.ID] = i
		next[i] = entry{Option: o, label: strings.ToLower(o.Label), keywords: strings.ToLower(o.Keywords)}
	}
	current := m.Current()
	m.options, m.index = next, index
	ids := m.selected[:0]
	for _, id := range m.selected {
		if i, ok := index[id]; ok && !next[i].Disabled {
			next[i].selected = true
			ids = append(ids, id)
		}
	}
	clear(m.selected[len(ids):])
	m.selected = ids
	if m.mode == AutoComplete && len(ids) > 0 {
		m.query = next[index[ids[0]]].Label
	}
	m.filter(current)
	return nil
}

// SetSelected sets all committed IDs in the given order. An invalid ID,
// disabled item, duplicate or limit violation leaves the model unchanged.
// For AutoComplete this also sets the text to the selected label or "".
func (m *Model) SetSelected(ids ...string) error {
	if m.limit > 0 && len(ids) > m.limit {
		return errors.New("choice: selection limit exceeded")
	}
	seen := make(map[string]bool, len(ids))
	for _, id := range ids {
		i, ok := m.index[id]
		if !ok || m.options[i].Disabled || seen[id] {
			return fmt.Errorf("choice: invalid or duplicate selection %q", id)
		}
		seen[id] = true
	}
	m.clearSelection()
	m.selected = append(m.selected, ids...)
	for _, id := range ids {
		m.options[m.index[id]].selected = true
	}
	if m.mode == AutoComplete {
		m.query = ""
		if len(ids) > 0 {
			m.query = m.options[m.index[ids[0]]].Label
		}
	}
	m.filter(m.firstSelected())
	return nil
}

func (m *Model) firstSelected() string {
	if len(m.selected) == 0 {
		return ""
	}
	return m.selected[0]
}

// IDs returns an independent copy of the selected IDs in selection order.
func (m *Model) IDs() []string { return slices.Clone(m.selected) }

// IsOpen reports whether the results panel is visible.
func (m *Model) IsOpen() bool { return m.open }

// Open reveals the first selected option when possible.
func (m *Model) Open() {
	if !m.open {
		m.open = true
		m.filter(m.firstSelected())
	}
}

// Close dismisses the list and discards any temporary search. AutoComplete
// keeps its text, even if no suggestion was accepted.
func (m *Model) Close() {
	m.open = false
	if m.mode != AutoComplete {
		m.query = ""
	}
	m.filter("")
}

// Toggle opens a closed list or closes an open one.
func (m *Model) Toggle() {
	if m.open {
		m.Close()
	} else {
		m.Open()
	}
}

// Input opens the list and searches labels and keywords using case-insensitive
// substrings. Only the search key is trimmed. AutoComplete edits detach the
// previous ID until Choose explicitly accepts a suggestion. This applies even
// when text equals the accepted label, since different IDs may share it.
// Forward user edits only. Ignore native echoes of programmatic text updates.
func (m *Model) Input(text string) {
	if m.mode == AutoComplete {
		m.clearSelection()
	}
	m.open, m.query = true, text
	m.filter("")
}

func (m *Model) filter(prefer string) {
	m.matches = m.matches[:0]
	m.page, m.active = 1, -1
	if !m.open {
		return
	}
	q := strings.ToLower(strings.TrimSpace(m.query))
	for i := range m.options {
		o := &m.options[i]
		o.position = -1
		if q != "" && !strings.Contains(o.label, q) && !strings.Contains(o.keywords, q) {
			continue
		}
		o.position = len(m.matches)
		m.matches = append(m.matches, i)
		if o.ID == prefer && !m.disabled(o) {
			m.active = o.position
			m.page = m.active/m.size + 1
		}
	}
	if m.active < 0 {
		m.GoTo(1)
	}
}

func (m *Model) atLimit() bool {
	return m.mode == MultiSelect && m.limit > 0 && len(m.selected) >= m.limit
}

func (m *Model) disabled(o *entry) bool {
	return o.Disabled || m.atLimit() && !o.selected
}

// Page is one-based. An empty list stays on page one.
func (m *Model) Page() int { return m.page }

// Pages counts pages in the current search, with a minimum of one.
func (m *Model) Pages() int { return (max(1, len(m.matches))-1)/m.size + 1 }

func (m *Model) bounds() (int, int) {
	start := (m.page - 1) * m.size
	return start, start + min(m.size, len(m.matches)-start)
}

// GoTo opens a result page and highlights its first enabled item.
// It returns false for a closed list or an out-of-range page.
func (m *Model) GoTo(page int) bool {
	if !m.open || page < 1 || page > m.Pages() {
		return false
	}
	m.page, m.active = page, -1
	start, end := m.bounds()
	for i := start; i < end; i++ {
		if !m.disabled(&m.options[m.matches[i]]) {
			m.active = i
			break
		}
	}
	return true
}

// Current returns the highlighted option ID or "".
func (m *Model) Current() string {
	if m.active < 0 {
		return ""
	}
	return m.options[m.matches[m.active]].ID
}

// Move steps over enabled rows across pages without wrapping or committing.
// If the requested move would pass an end, the cursor stays in place.
func (m *Model) Move(delta int) bool {
	if delta == 0 || !m.open {
		return false
	}
	step := 1
	if delta < 0 {
		step = -1
	}
	pos := m.active
	if pos < 0 {
		start, end := m.bounds()
		pos = start - 1
		if step < 0 {
			pos = end
		}
	}
	for pos += step; pos >= 0 && pos < len(m.matches); pos += step {
		if m.disabled(&m.options[m.matches[pos]]) {
			continue
		}
		delta -= step
		if delta == 0 {
			m.active, m.page = pos, pos/m.size+1
			return true
		}
	}
	return false
}

// Choose accepts only an enabled option on the currently visible page.
// MultiSelect toggles that option and leaves the filter and panel open.
// Other modes accept the option and close the panel.
func (m *Model) Choose(id string) bool {
	i, ok := m.index[id]
	if !ok || !m.open {
		return false
	}
	o := &m.options[i]
	start, end := m.bounds()
	if o.position < start || o.position >= end || m.disabled(o) {
		return false
	}
	if m.mode == MultiSelect {
		m.active = o.position
		if o.selected {
			return m.Remove(id)
		}
	} else {
		m.clearSelection()
		if m.mode == AutoComplete {
			m.query = o.Label
		}
		m.Close()
	}
	m.selected = append(m.selected, id)
	o.selected = true
	return true
}

// Remove drops a selected ID even if it is outside the filtered page.
func (m *Model) Remove(id string) bool {
	i := slices.Index(m.selected, id)
	if i < 0 {
		return false
	}
	m.options[m.index[id]].selected = false
	m.selected = slices.Delete(m.selected, i, i+1)
	if m.mode == AutoComplete {
		m.query = ""
		m.filter("")
	} else if m.active < 0 {
		m.GoTo(m.page)
	}
	return true
}

func (m *Model) clearSelection() {
	for _, id := range m.selected {
		m.options[m.index[id]].selected = false
	}
	clear(m.selected)
	m.selected = m.selected[:0]
}

// Clear resets text and selections without changing the panel's open state.
func (m *Model) Clear() {
	m.clearSelection()
	m.query = ""
	m.filter("")
}

// View formats only the current page and the selected options.
func (m *Model) View() View {
	v := View{Open: m.open, Query: m.query, Page: m.page, Pages: m.Pages(), Total: len(m.matches), Limit: m.limit, AtLimit: m.atLimit()}
	v.HasPrev, v.HasNext = v.Page > 1, v.Page < v.Pages
	var summary strings.Builder
	v.Selected = make([]Option, len(m.selected))
	for j, id := range m.selected {
		o := m.options[m.index[id]].Option
		v.Selected[j] = o
		if j > 0 {
			summary.WriteString("、")
		}
		summary.WriteString(o.Label)
	}
	v.Label = summary.String()
	if m.mode == AutoComplete {
		v.Label = m.query
	}
	start, end := m.bounds()
	v.Rows = make([]Row, end-start)
	for i := start; i < end; i++ {
		o := &m.options[m.matches[i]]
		v.Rows[i-start] = Row{ID: o.ID, Label: o.Label, Active: i == m.active, Selected: o.selected, Disabled: m.disabled(o)}
	}
	return v
}
