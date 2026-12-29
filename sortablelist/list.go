// Package sortablelist models small ordered collections with stable IDs.
package sortablelist

import (
	"fmt"
	"slices"

	"github.com/akapril/tailnative/dragdrop"
)

// Item holds one row. A disabled row is a fixed boundary. Other rows
// cannot cross it. Data is optional user-owned metadata for the row slot.
type Item struct {
	ID, Label string
	Disabled  bool
	Data      any
}

// Row describes one item and the controls available at its current position.
type Row struct {
	ID, Label                              string
	Data                                   any
	Number                                 int
	Disabled, Selected, Hover, First, Last bool
}

type View struct{ Rows []Row }

type List struct {
	items    []Item
	index    map[string]int
	selected string
	hover    string
}

func New(items []Item) (*List, error) {
	l := &List{}
	if err := l.SetItems(items); err != nil {
		return nil, err
	}
	return l, nil
}

// SetItems validates the whole replacement before publishing it. Selection
// follows the same ID or falls back to the first enabled row.
func (l *List) SetItems(items []Item) error {
	index := make(map[string]int, len(items))
	first := ""
	for i, it := range items {
		if _, exists := index[it.ID]; exists || !dragdrop.ValidID(it.ID) {
			return fmt.Errorf("sortablelist: invalid or duplicate id %q", it.ID)
		}
		if !it.Disabled && first == "" {
			first = it.ID
		}
		index[it.ID] = i
	}
	if i, ok := index[l.selected]; !ok || items[i].Disabled {
		l.selected = first
	}
	l.items, l.index, l.hover = slices.Clone(items), index, ""
	return nil
}

func (l *List) Items() []Item    { return slices.Clone(l.items) }
func (l *List) Selected() string { return l.selected }

func (l *List) Select(id string) bool {
	i, ok := l.index[id]
	if !ok || l.items[i].Disabled {
		return false
	}
	l.selected = id
	return true
}

func (l *List) View() View {
	rows := make([]Row, len(l.items))
	for i, it := range l.items {
		rows[i] = Row{ID: it.ID, Label: it.Label, Data: it.Data, Number: i + 1, Disabled: it.Disabled,
			Selected: it.ID == l.selected, Hover: it.ID == l.hover,
			First: it.Disabled || i == 0 || l.items[i-1].Disabled, Last: it.Disabled || i+1 == len(l.items) || l.items[i+1].Disabled}
	}
	return View{Rows: rows}
}

func (l *List) CanMove(id, to string) bool {
	i, ok := l.index[id]
	j, found := l.index[to]
	if !ok || !found || i == j {
		return false
	}
	for _, it := range l.items[min(i, j) : max(i, j)+1] {
		if it.Disabled {
			return false
		}
	}
	return true
}

// Move places id at the target's original index. Intervening rows keep
// their relative order. The moved row becomes the selection.
func (l *List) Move(id, to string) bool {
	l.hover = ""
	if !l.CanMove(id, to) {
		return false
	}
	i, j := l.index[id], l.index[to]
	item := l.items[i]
	if i < j {
		copy(l.items[i:j], l.items[i+1:j+1])
	} else {
		copy(l.items[j+1:i+1], l.items[j:i])
	}
	l.items[j] = item
	for k := min(i, j); k <= max(i, j); k++ {
		l.index[l.items[k].ID] = k
	}
	l.selected = id
	return true
}

// Step moves a row one place up (-1) or down (+1).
func (l *List) Step(id string, delta int) bool {
	i, ok := l.index[id]
	if !ok || (delta != -1 && delta != 1) || i+delta < 0 || i+delta >= len(l.items) {
		return false
	}
	return l.Move(id, l.items[i+delta].ID)
}

// Hover handles an on:dragover event without changing the order.
func (l *List) Hover(value string) bool {
	old := l.hover
	l.hover = ""
	if p, ok := dragdrop.Decode(value); ok && l.CanMove(p.Source, p.Target) {
		l.hover = p.Target
	}
	return old != l.hover
}

// Drop accepts a local drop event from a row grip.
func (l *List) Drop(value string) bool {
	p, _ := dragdrop.Decode(value)
	return l.Move(p.Source, p.Target)
}
