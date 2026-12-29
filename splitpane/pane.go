// Package splitpane controls the preferred position of a two-pane layout.
package splitpane

import (
	"errors"
	"math"
	"strconv"
)

// Config uses logical units. Axis "x" places the first pane on the left,
// "y" at the top. Max zero is uncapped. Step defaults to 32.
type Config struct {
	Axis                               string
	Initial, Min, Max, MinSecond, Step int
}

// Pane belongs to one view. Update it on the UI goroutine.
type Pane struct {
	config Config
	view   View
}

// View preserves the requested size when the window temporarily shrinks.
type View struct {
	Axis                      string
	Size, Min, MinSecond      int
	FirstHidden, SecondHidden bool
}

// New rejects negative bounds and initial sizes outside the preferred range.
func New(c Config) (*Pane, error) {
	if c.Axis == "" {
		c.Axis = "x"
	}
	if c.Step == 0 {
		c.Step = 32
	}
	if c.Max == 0 {
		c.Max = math.MaxInt
	}
	if (c.Axis != "x" && c.Axis != "y") || c.Min < 0 || c.MinSecond < 0 || c.Initial < c.Min || c.Initial > c.Max || c.Step < 0 {
		return nil, errors.New("splitpane: invalid axis, size or limits")
	}
	p := &Pane{config: c}
	p.Action("reset")
	return p, nil
}

func (p *Pane) View() View { return p.view }

// Action accepts a divider position, step command, collapse toggle or reset.
// At least one pane stays open. Reset also restores both panes.
func (p *Pane) Action(cmd string) bool {
	c := p.config
	v := &p.view
	switch cmd {
	case "reset":
		*v = View{Axis: c.Axis, Size: c.Initial, Min: c.Min, MinSecond: c.MinSecond}
	case "toggle-first":
		v.FirstHidden, v.SecondHidden = !v.FirstHidden, false
	case "toggle-second":
		v.SecondHidden, v.FirstHidden = !v.SecondHidden, false
	default:
		if v.FirstHidden || v.SecondHidden {
			return false
		}
		switch cmd {
		case "smaller":
			v.Size = max(c.Min, v.Size-c.Step)
		case "larger":
			v.Size += min(c.Step, c.Max-v.Size)
		default:
			pos, err := strconv.Atoi(cmd)
			if err != nil || pos < 0 {
				return false
			}
			v.Size = min(c.Max, max(c.Min, pos))
		}
	}
	return true
}
