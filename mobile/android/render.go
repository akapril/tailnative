package android

import "github.com/akapril/tailnative/mobile"

// Render adapts a Session to TailNativeView's string-only bridge. Return an
// empty payload on failure so the native host keeps its last valid controls.
// A full request may come from an entirely new Activity, so retry it as a
// full frame even if the next request comes through the event path.
func Render(s *mobile.Session, html string, width, height float64, dark, full bool) string {
	if full {
		out, err := s.RenderFull(html, width, height, dark)
		if err != nil {
			s.Reset()
		}
		return out
	}
	out, _ := s.RenderPatch(html, width, height, dark)
	return out
}
