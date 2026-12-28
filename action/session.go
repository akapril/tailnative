// Package action runs named, reversible changes against application state.
// A UI event loop and a CLI can share the same changes and validation.
package action

import (
	"errors"
	"fmt"
	"strings"
)

var (
	// ErrBusy rejects a nested operation from a change or persistence callback.
	ErrBusy = errors.New("action: session is busy")
	// ErrUnknown identifies a call whose name is not registered.
	ErrUnknown = errors.New("action: unknown action")
	// ErrNoUndo and ErrNoRedo indicate an empty history in that direction.
	ErrNoUndo = errors.New("action: nothing to undo")
	ErrNoRedo = errors.New("action: nothing to redo")
)

// Call invokes a registered change with read-only arguments.
type Call[A any] struct {
	Name string `json:"name"`
	Args A      `json:"args"`
}

// Session owns a committed state and a bounded history. Use New to construct
// one. Keep it on a single goroutine or serialize access externally. Callbacks
// run synchronously and may inspect the last committed state with Snapshot.
type Session[S, A any] struct {
	state      S
	clone      func(S) S
	persist    func(S) error
	changes    map[string]func(*S, A) error
	limit      int
	undo, redo []S
	busy       bool
}

// New copies initial with clone, which must independently copy all mutable
// parts of S. A nil clone panics. A nonpositive limit disables history.
// Optional persist receives a private copy before each commit, including
// undo and redo. It must handle atomicity of its own external writes.
func New[S, A any](initial S, clone func(S) S, persist func(S) error, limit int) *Session[S, A] {
	if clone == nil {
		panic("action: clone is required")
	}
	return &Session[S, A]{
		state: clone(initial), clone: clone, persist: persist, limit: limit,
		changes: make(map[string]func(*S, A) error),
	}
}

// Register adds a uniquely named change. All changes in a batch share one
// draft. Only edit the draft, never retain it, and copy mutable arguments
// before storing them in it. Avoid side effects since previews run changes too.
func (s *Session[S, A]) Register(name string, change func(*S, A) error) error {
	if s.busy {
		return ErrBusy
	}
	if strings.TrimSpace(name) == "" {
		return errors.New("action: empty name")
	}
	if change == nil {
		return errors.New("action: nil change")
	}
	if _, ok := s.changes[name]; ok {
		return fmt.Errorf("action: duplicate name %q", name)
	}
	s.changes[name] = change
	return nil
}

// Snapshot returns an independent copy of the last committed state.
func (s *Session[S, A]) Snapshot() S { return s.clone(s.state) }

// Preview applies calls to a draft without persisting or changing history.
// An empty preview returns a snapshot. An error returns the zero value of S.
func (s *Session[S, A]) Preview(calls ...Call[A]) (S, error) {
	if s.busy {
		var zero S
		return zero, ErrBusy
	}
	s.busy = true
	defer func() { s.busy = false }()
	if len(calls) == 0 {
		return s.Snapshot(), nil
	}
	return s.apply(calls)
}

func (s *Session[S, A]) apply(calls []Call[A]) (S, error) {
	var zero S
	draft := s.clone(s.state)
	for i, c := range calls {
		change := s.changes[c.Name]
		if change == nil {
			return zero, fmt.Errorf("call %d (%q): %w", i+1, c.Name, ErrUnknown)
		}
		if err := change(&draft, c.Args); err != nil {
			return zero, fmt.Errorf("call %d (%q): %w", i+1, c.Name, err)
		}
	}
	// Detach the result from references that crossed the callback boundary.
	return s.clone(draft), nil
}

// Execute commits all calls as one history entry and persists once. Any error
// preserves the previous state and history. An empty batch is a no-op.
func (s *Session[S, A]) Execute(calls ...Call[A]) error {
	if s.busy {
		return ErrBusy
	}
	if len(calls) == 0 {
		return nil
	}
	s.busy = true
	defer func() { s.busy = false }()
	next, err := s.apply(calls)
	if err != nil {
		return err
	}
	if err = s.save(next); err != nil {
		return err
	}
	if s.limit > 0 {
		if len(s.undo) == s.limit {
			copy(s.undo, s.undo[1:])
			s.undo = s.undo[:len(s.undo)-1]
		}
		s.undo = append(s.undo, s.state)
		s.redo = nil
	}
	s.state = next
	return nil
}

func (s *Session[S, A]) save(next S) error {
	if s.persist != nil {
		return s.persist(s.clone(next))
	}
	return nil
}

// CanUndo reports whether there is a prior commit to restore.
func (s *Session[S, A]) CanUndo() bool { return len(s.undo) > 0 }

// CanRedo reports whether an undone commit can be restored.
func (s *Session[S, A]) CanRedo() bool { return len(s.redo) > 0 }

// Undo restores the previous state without rerunning changes.
func (s *Session[S, A]) Undo() error { return s.move(&s.undo, &s.redo, ErrNoUndo) }

// Redo restores the last undone state without rerunning changes.
func (s *Session[S, A]) Redo() error { return s.move(&s.redo, &s.undo, ErrNoRedo) }

func (s *Session[S, A]) move(from, to *[]S, empty error) error {
	if s.busy {
		return ErrBusy
	}
	i := len(*from) - 1
	if i < 0 {
		return empty
	}
	s.busy = true
	defer func() { s.busy = false }()
	next := (*from)[i]
	if err := s.save(next); err != nil {
		return err
	}
	*to = append(*to, s.state)
	s.state = next
	var zero S
	(*from)[i] = zero
	*from = (*from)[:i]
	return nil
}
