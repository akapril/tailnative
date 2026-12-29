// Package commandpalette filters named commands and manages keyboard
// navigation. The application executes accepted IDs on its UI goroutine.
package commandpalette

import (
	"fmt"
	"strings"

	"github.com/akapril/tailnative/choice"
)

// Command describes a command with a unique ID. Keywords can hold synonyms
// and transliterations. Shortcut is a display hint, independent of dispatch.
type Command struct {
	ID, Label, Keywords, Shortcut string
	Disabled                      bool
}

// Row is one visible command. Active marks the keyboard cursor.
type Row struct {
	ID, Label, Shortcut string
	Active, Disabled    bool
}

// View is a snapshot for ui-command-palette.
type View struct {
	Open, HasPrev, HasNext bool
	Query                  string
	Page, Pages, Total     int
	Rows                   []Row
	ResultsHeight          int // Fixed row space keeps the centered input still while filtering.
}

type entry struct {
	Command
	label, search string
}

// Palette holds one search and an ordered command snapshot.
type Palette struct {
	list  *choice.Model
	size  int
	items []entry
	index map[string]int
	query string
}

// New creates a closed palette. A page must contain at least one slot.
func New(commands []Command, pageSize int) (*Palette, error) {
	list, err := choice.New(choice.ComboBox, nil, pageSize, 1)
	if err != nil {
		return nil, err
	}
	p := &Palette{list: list, size: pageSize}
	if err := p.SetCommands(commands); err != nil {
		return nil, err
	}
	return p, nil
}

// SetCommands validates all IDs and labels before replacing the snapshot.
// If open, the query and any surviving enabled cursor are retained.
func (p *Palette) SetCommands(commands []Command) error {
	index := make(map[string]int, len(commands))
	items := make([]entry, len(commands))
	for i, c := range commands {
		if strings.TrimSpace(c.ID) == "" || strings.TrimSpace(c.Label) == "" {
			return fmt.Errorf("commandpalette: blank ID or label at %d", i)
		}
		if _, exists := index[c.ID]; exists {
			return fmt.Errorf("commandpalette: duplicate ID %q", c.ID)
		}
		index[c.ID] = i
		items[i] = entry{Command: c, label: strings.ToLower(c.Label), search: strings.ToLower(c.Label + " " + c.Keywords + " " + c.ID)}
	}
	p.items, p.index = items, index
	if p.IsOpen() {
		p.filter(false)
	}
	return nil
}

// SetDisabled updates availability and moves the cursor off a disabled command.
func (p *Palette) SetDisabled(id string, disabled bool) bool {
	i, ok := p.index[id]
	if !ok {
		return false
	}
	if p.items[i].Disabled != disabled {
		p.items[i].Disabled = disabled
		if p.IsOpen() {
			p.filter(false)
		}
	}
	return true
}

func (p *Palette) IsOpen() bool    { return p.list.IsOpen() }
func (p *Palette) Current() string { return p.list.Current() }

func (p *Palette) Open() {
	if !p.IsOpen() {
		p.filter(true)
	}
}

func (p *Palette) Close() {
	p.list.Close()
	p.query = ""
}

// Input opens the panel and requires every whitespace-separated word to
// match the label, keywords or command ID. The editor keeps the original text.
func (p *Palette) Input(query string) {
	p.query = query
	p.filter(true)
}

func (p *Palette) filter(restart bool) {
	q := strings.ToLower(strings.TrimSpace(p.query))
	terms := strings.Fields(q)
	// Exact labels precede prefixes, then other matches. Keep declaration
	// order within each group so identical labels have predictable positions.
	var groups [3][]choice.Option
next:
	for _, c := range p.items {
		for _, word := range terms {
			if !strings.Contains(c.search, word) {
				continue next
			}
		}
		rank := 2
		switch {
		case c.label == q:
			rank = 0
		case strings.HasPrefix(c.label, q):
			rank = 1
		}
		groups[rank] = append(groups[rank], choice.Option{ID: c.ID, Label: c.Label, Disabled: c.Disabled})
	}
	options := append(groups[0], groups[1]...)
	options = append(options, groups[2]...)
	// A filtered subset preserves the unique IDs and nonblank labels
	// already validated in SetCommands.
	p.list.SetOptions(options)
	p.list.Open()
	if restart {
		p.list.GoTo(1)
	}
	if p.Current() == "" {
		p.list.Move(1)
	}
}

// Choose accepts an enabled command on the current page once and closes.
// Invoke the application's command handler only when it returns true.
func (p *Palette) Choose(id string) bool {
	if !p.list.Choose(id) {
		return false
	}
	p.list.Clear()
	p.query = ""
	return true
}

// Action handles navigation, dismissal and query clearing. For submit,
// remember Current before calling Action or call Choose(Current()) directly.
func (p *Palette) Action(cmd string) bool {
	switch cmd {
	case "toggle":
		if p.IsOpen() {
			p.Close()
		} else {
			p.Open()
		}
	case "close":
		p.Close()
	default:
		if !p.IsOpen() {
			return false
		}
		switch cmd {
		case "clear":
			p.Input("")
		case "submit":
			return p.Choose(p.Current())
		default:
			return p.list.Action(cmd)
		}
	}
	return true
}

func (p *Palette) View() View {
	s := p.list.View()
	v := View{Open: s.Open, Query: p.query, Page: s.Page, Pages: s.Pages, Total: s.Total, HasPrev: s.HasPrev, HasNext: s.HasNext}
	// Each slot takes 40 logical units with 4 units between rows.
	v.ResultsHeight = max(1, min(len(p.items), p.size))*44 - 4
	for _, r := range s.Rows {
		v.Rows = append(v.Rows, Row{ID: r.ID, Label: r.Label, Active: r.Active, Disabled: r.Disabled, Shortcut: p.items[p.index[r.ID]].Shortcut})
	}
	return v
}
