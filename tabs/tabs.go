// Package tabs manages a bounded view of an ordered set of tabs.
package tabs

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Tab identifies a panel by its stable ID. Different panels may share a label.
// The application owns panel contents and any unsaved changes.
type Tab struct {
	ID, Label                 string
	Disabled, Closable, Dirty bool
}

// Tabs tracks a single selection. Use New to construct it and serialize access.
type Tabs struct {
	items        []Tab
	index        map[string]int
	enabled      []int // item indexes in order, for constant-time cyclic movement
	current      int   // index within enabled
	first, limit int   // window within items
}

// New selects the first enabled item. The visible limit must be positive.
// Empty and fully disabled lists have no active tab.
func New(items []Tab, limit int) (*Tabs, error) {
	if limit <= 0 {
		return nil, errors.New("tabs: visible limit must be positive")
	}
	t := &Tabs{limit: limit}
	if err := t.SetTabs(items); err != nil {
		return nil, err
	}
	return t, nil
}

func validate(item Tab) error {
	if strings.TrimSpace(item.ID) == "" || strings.TrimSpace(item.Label) == "" {
		return errors.New("tabs: nonblank ID and label required")
	}
	return nil
}

// SetTabs replaces all tabs, including dirty flags, after validating the full
// list. Preserve drafts before calling. It retains the active ID if enabled,
// otherwise it searches right from its current or former position, then left.
func (t *Tabs) SetTabs(items []Tab) error {
	index := make(map[string]int, len(items))
	var enabled []int
	for i, tab := range items {
		if err := validate(tab); err != nil {
			return fmt.Errorf("tab %d: %w", i, err)
		}
		if _, ok := index[tab.ID]; ok {
			return fmt.Errorf("tabs: duplicate ID %q", tab.ID)
		}
		index[tab.ID] = i
		if !tab.Disabled {
			enabled = append(enabled, i)
		}
	}
	pos := 0
	if id := t.Active(); id != "" {
		pos = t.enabled[t.current]
		if i, ok := index[id]; ok {
			pos = i
		}
	}
	t.items, t.index, t.enabled = slices.Clone(items), index, enabled
	cursor, _ := slices.BinarySearch(enabled, pos)
	t.selectAt(cursor)
	return nil
}

// Items returns an independent snapshot of all tabs in display order.
func (t *Tabs) Items() []Tab { return slices.Clone(t.items) }

// Active returns the selected ID or "" if no tab is enabled.
func (t *Tabs) Active() string {
	if len(t.enabled) == 0 {
		return ""
	}
	return t.items[t.enabled[t.current]].ID
}

// selectAt falls back to the last available tab when there is no successor.
// Scroll only far enough to bring the new selection into the visible window.
func (t *Tabs) selectAt(cursor int) {
	if len(t.enabled) == 0 {
		t.first, t.current = 0, 0
		return
	}
	t.current = min(cursor, len(t.enabled)-1)
	pos := t.enabled[t.current]
	t.first = min(t.first, pos, max(0, len(t.items)-t.limit))
	t.first = max(t.first, pos-t.limit+1)
}

// Activate selects an enabled tab by ID and ensures it is visible.
// Unknown and disabled IDs return false and leave the selection unchanged.
func (t *Tabs) Activate(id string) bool {
	i, ok := t.index[id]
	if !ok || t.items[i].Disabled {
		return false
	}
	cursor, _ := slices.BinarySearch(t.enabled, i)
	t.selectAt(cursor)
	return true
}

// Open appends and selects a new enabled tab. For an existing ID only
// the stored metadata applies. A disabled tab cannot be opened.
func (t *Tabs) Open(tab Tab) error {
	if _, ok := t.index[tab.ID]; ok {
		if t.Activate(tab.ID) {
			return nil
		}
		return fmt.Errorf("tabs: disabled ID %q", tab.ID)
	}
	if err := validate(tab); err != nil {
		return err
	}
	if tab.Disabled {
		return fmt.Errorf("tabs: disabled ID %q", tab.ID)
	}
	t.index[tab.ID] = len(t.items)
	t.enabled = append(t.enabled, len(t.items))
	t.items = append(t.items, tab)
	t.selectAt(len(t.enabled) - 1)
	return nil
}

// Move steps across enabled tabs, wrapping at both ends. It reports whether
// selection changed. Negative deltas move toward the start.
func (t *Tabs) Move(delta int) bool {
	n := len(t.enabled)
	if n == 0 || delta%n == 0 {
		return false
	}
	t.selectAt((t.current + delta%n + n) % n)
	return true
}

// SetDirty records draft state even for a disabled tab. Unknown IDs return false.
func (t *Tabs) SetDirty(id string, dirty bool) bool {
	i, ok := t.index[id]
	if !ok {
		return false
	}
	t.items[i].Dirty = dirty
	return true
}

// Close removes a clean, enabled, closable tab. Save or confirm discarding
// changes before clearing its dirty flag. Closing the active tab selects
// the next enabled tab to its right, falling back to the left.
func (t *Tabs) Close(id string) bool {
	i, ok := t.index[id]
	if !ok {
		return false
	}
	tab := t.items[i]
	if tab.Disabled || !tab.Closable || tab.Dirty {
		return false
	}
	delete(t.index, id)
	t.items = slices.Delete(t.items, i, i+1)
	for j := i; j < len(t.items); j++ {
		t.index[t.items[j].ID] = j
	}

	k, _ := slices.BinarySearch(t.enabled, i)
	t.enabled = slices.Delete(t.enabled, k, k+1)
	for j := k; j < len(t.enabled); j++ {
		t.enabled[j]--
	}
	if k < t.current {
		t.current--
	}
	t.selectAt(t.current)
	return true
}

// Item holds the display metadata for a single visible tab.
type Item struct {
	ID, Label                         string
	Active, Disabled, Closable, Dirty bool
}

// View describes the visible strip. Overflow means some items are offscreen.
// Both arrows cycle among enabled tabs, so both need at least two choices.
type View struct {
	Items                      []Item
	HasPrev, HasNext, Overflow bool
}

// View returns a snapshot containing at most the configured limit of items.
func (t *Tabs) View() View {
	visible := t.items[t.first:min(t.first+t.limit, len(t.items))]
	canMove := len(t.enabled) > 1
	v := View{
		Items:   make([]Item, len(visible)),
		HasPrev: canMove, HasNext: canMove, Overflow: len(t.items) > t.limit,
	}
	active := t.Active()
	for i, tab := range visible {
		v.Items[i] = Item{
			ID: tab.ID, Label: tab.Label, Active: tab.ID == active,
			Disabled: tab.Disabled, Closable: tab.Closable, Dirty: tab.Dirty,
		}
	}
	return v
}
