// Package dragdrop decodes local drag events. System file drops use App.OnDrop.
package dragdrop

import "strings"

// Pair carries application values, independent of native handles or row indices.
// An empty Target is a leave or cancellation notification.
type Pair struct{ Source, Target string }

// ValidID reports whether an identifier can be used as an endpoint value.
func ValidID(id string) bool { return id != "" && !strings.ContainsAny(id, "\r\n") }

// Decode accepts Event.Value from either a dragover or a drop handler.
func Decode(value string) (Pair, bool) {
	from, to, ok := strings.Cut(value, "\n")
	if !ok || !ValidID(from) || (to != "" && !ValidID(to)) {
		return Pair{}, false
	}
	return Pair{from, to}, true
}

// State tracks feedback for one group of sources and targets.
// Accept is optional. It should validate both IDs against current app state.
type State struct {
	Accept func(Pair) bool
	hover  Pair
}

// Hover handles a dragover value. It clears stale feedback on exit or rejection.
func (s *State) Hover(value string) bool {
	old := s.hover
	s.hover, _ = s.match(value)
	return old != s.hover
}

// Over returns the current pair or its zero value.
func (s *State) Over() Pair { return s.hover }

// Clear cancels feedback when a model changes or a view is removed.
func (s *State) Clear() { s.hover = Pair{} }

// Drop revalidates a release, consuming any pending hover. A short gesture
// can release on a valid target without an earlier hover notification.
func (s *State) Drop(value string) (Pair, bool) {
	s.Clear()
	return s.match(value)
}

func (s *State) match(value string) (Pair, bool) {
	p, ok := Decode(value)
	if !ok || p.Target == "" || (s.Accept != nil && !s.Accept(p)) {
		return Pair{}, false
	}
	return p, true
}
