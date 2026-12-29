// Package overlay coordinates a dialog, popover or context menu and an
// independent toast. The zero value is ready for use on the UI goroutine.
package overlay

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Item is a menu action. Active is managed by State for keyboard navigation.
type Item struct {
	ID, Label                string
	Disabled, Danger, Active bool
}

// State exposes its fields for templates. Treat them as read-only and do not
// copy a live State. Use one per window and serialize calls on the UI thread.
type State struct {
	Dialog, Popover, Menu bool
	Anchor                string
	Items                 []Item
	Toast                 string
	timer                 *time.Timer
	sequence              uint64
}

// Dismiss closes the current panel. It leaves the toast alone.
func (s *State) Dismiss() bool {
	open := s.Dialog || s.Popover || s.Menu
	s.Dialog, s.Popover, s.Menu = false, false, false
	s.Anchor, s.Items = "", nil
	return open
}

// OpenDialog replaces the current panel with a centered dialog.
func (s *State) OpenDialog() {
	s.Dismiss()
	s.Dialog = true
}

// OpenPopover positions the panel beside the given control.
func (s *State) OpenPopover(anchor string) {
	s.Dismiss()
	s.Popover, s.Anchor = true, anchor
}

// OpenMenu copies the actions and selects the first enabled item.
// Invalid input leaves the current panel untouched.
func (s *State) OpenMenu(anchor string, items []Item) error {
	if len(items) == 0 {
		return errors.New("overlay: empty menu")
	}
	seen := make(map[string]bool, len(items))
	for _, item := range items {
		if strings.TrimSpace(item.ID) == "" || strings.TrimSpace(item.Label) == "" {
			return errors.New("overlay: menu items require an ID and label")
		}
		if seen[item.ID] {
			return fmt.Errorf("overlay: duplicate item %q", item.ID)
		}
		seen[item.ID] = true
	}
	s.Dismiss()
	s.Menu, s.Anchor, s.Items = true, anchor, slices.Clone(items)
	for i := range s.Items {
		s.Items[i].Active = false
	}
	s.Move(1)
	return nil
}

// Move steps one item in the indicated direction, wrapping and skipping
// disabled actions. It returns false if no action can be selected.
func (s *State) Move(direction int) bool {
	if direction == 0 {
		return false
	}
	step := 1
	if direction < 0 {
		step = -1
	}
	i := slices.IndexFunc(s.Items, func(item Item) bool { return item.Active })
	if i < 0 {
		i = 0
		if step > 0 {
			i = -1
		}
	} else {
		s.Items[i].Active = false
	}
	for range s.Items {
		i = (i + step + len(s.Items)) % len(s.Items)
		if !s.Items[i].Disabled {
			s.Items[i].Active = true
			return true
		}
	}
	return false
}

// Current returns the active menu ID or an empty string.
func (s *State) Current() string {
	for _, item := range s.Items {
		if item.Active {
			return item.ID
		}
	}
	return ""
}

// Choose closes the menu only for an enabled item. Execute the corresponding
// application action only if Choose returns true.
func (s *State) Choose(id string) bool {
	for _, item := range s.Items {
		if item.ID == id && !item.Disabled {
			return s.Dismiss()
		}
	}
	return false
}

// Notify replaces the notification. For automatic expiry, pass a positive
// duration and a dispatch function such as app.Dispatch that queues work on
// the UI goroutine. Otherwise it stays until ClearToast or another Notify.
func (s *State) Notify(message string, ttl time.Duration, dispatch func(func())) {
	s.ClearToast()
	s.Toast = message
	if ttl > 0 && dispatch != nil && message != "" {
		token := s.sequence
		s.timer = time.AfterFunc(ttl, func() {
			dispatch(func() {
				// Stop cannot retract a callback already waiting in the UI queue.
				if s.sequence == token {
					s.ClearToast()
				}
			})
		})
	}
}

// ClearToast cancels pending expiry, including a queued callback.
func (s *State) ClearToast() {
	if s.timer != nil {
		s.timer.Stop()
		s.timer = nil
	}
	s.sequence++
	s.Toast = ""
}
