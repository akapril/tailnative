// Package toolbar routes named commands and tracks independent or grouped
// buttons. Use one Bar per toolbar and serialize changes on the UI goroutine.
package toolbar

import (
	"fmt"
	"slices"
	"strings"
)

// Action is a command by default. Toggle makes it an independent switch.
// Actions sharing a nonempty Group are mutually exclusive.
type Action struct {
	ID, Label, Group         string
	Disabled, Active, Toggle bool
}

// Bar owns the current actions in display order.
type Bar struct {
	actions []Action
	index   map[string]int
}

// View is a snapshot for ui-toolbar or a custom template.
type View struct {
	Actions []Action
}

// New validates the initial commands. An empty toolbar is valid.
func New(actions []Action) (*Bar, error) {
	b := &Bar{}
	if err := b.SetActions(actions); err != nil {
		return nil, err
	}
	return b, nil
}

// SetActions replaces the complete snapshot, including active and disabled
// state. A failed validation keeps the previous actions intact.
func (b *Bar) SetActions(actions []Action) error {
	index := make(map[string]int, len(actions))
	active := make(map[string]bool)
	for i, a := range actions {
		if strings.TrimSpace(a.ID) == "" || strings.TrimSpace(a.Label) == "" {
			return fmt.Errorf("toolbar: blank ID or label at action %d", i+1)
		}
		if _, ok := index[a.ID]; ok {
			return fmt.Errorf("toolbar: duplicate ID %q", a.ID)
		}
		index[a.ID] = i
		if a.Group == "" {
			continue
		}
		if strings.TrimSpace(a.Group) == "" || a.Toggle {
			return fmt.Errorf("toolbar: invalid group for %q", a.ID)
		}
		if a.Active {
			if active[a.Group] {
				return fmt.Errorf("toolbar: multiple active actions in %q", a.Group)
			}
			active[a.Group] = true
		}
	}
	b.actions, b.index = slices.Clone(actions), index
	return nil
}

// View returns independent copies of all actions.
func (b *Bar) View() View { return View{Actions: slices.Clone(b.actions)} }

// Active reports whether id is highlighted, including disabled actions.
func (b *Bar) Active(id string) bool {
	i, ok := b.index[id]
	return ok && b.actions[i].Active
}

// SetDisabled changes availability without changing selection.
func (b *Bar) SetDisabled(id string, disabled bool) bool {
	i, ok := b.index[id]
	if ok {
		b.actions[i].Disabled = disabled
	}
	return ok
}

// SetActive synchronizes a button with application state, even if disabled.
// Activating a group member clears any other selection in that group.
func (b *Bar) SetActive(id string, active bool) bool {
	i, ok := b.index[id]
	if !ok {
		return false
	}
	if group := b.actions[i].Group; active && group != "" {
		for j := range b.actions {
			if b.actions[j].Group == group {
				b.actions[j].Active = false
			}
		}
	}
	b.actions[i].Active = active
	return true
}

// Invoke accepts an enabled action and applies its toggle or group policy.
// Run application-specific work only when Invoke returns true.
func (b *Bar) Invoke(id string) bool {
	i, ok := b.index[id]
	if !ok || b.actions[i].Disabled {
		return false
	}
	a := &b.actions[i]
	if a.Toggle {
		a.Active = !a.Active
	} else if a.Group != "" {
		b.SetActive(id, true)
	}
	return true
}
