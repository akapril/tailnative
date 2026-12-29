package choice

// Action handles a field command or input key and reports whether it was
// handled. Use Input for typed text and Choose for option IDs, which can
// themselves have names like "next" or "clear".
func (m *Model) Action(name string) bool {
	switch name {
	case "toggle":
		m.Toggle()
	case "close":
		m.Close()
	case "clear":
		m.Clear()
	case "prev":
		return m.GoTo(m.Page() - 1)
	case "next":
		return m.GoTo(m.Page() + 1)
	case "up", "down":
		if !m.open {
			m.Open()
			return true
		}
		if name == "up" {
			return m.Move(-1)
		}
		return m.Move(1)
	case "submit":
		return m.Choose(m.Current())
	default:
		return false
	}
	return true
}
