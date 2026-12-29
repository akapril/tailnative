// Package datepicker manages a single Gregorian calendar date without a time of day.
package datepicker

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Config uses YYYY-MM-DD for all dates. Min and Max are inclusive.
// Today defaults to the local date at construction. Weekdays, when provided,
// runs from Sunday to Saturday regardless of FirstDay. MonthFormat is a Go
// time layout, such as "January 2006" or "2006 年 1 月".
type Config struct {
	Value, Today, Min, Max string
	Disabled               []string
	FirstDay               time.Weekday
	Weekdays               [7]string
	MonthFormat            string
}

// Picker holds the committed date separately from the month being browsed.
// Construct it with New and serialize access on one goroutine.
type Picker struct {
	value, today    string
	min, max, month time.Time
	disabled        map[string]bool
	firstDay        time.Weekday
	weekdays        [7]string
	format          string
	open            bool
}

// View describes a field and, while open, a six-week panel in row order.
type View struct {
	Value, Title                                                   string
	Open, TodayDisabled                                            bool
	PrevDisabled, NextDisabled, PrevYearDisabled, NextYearDisabled bool
	Weekdays                                                       [7]string
	Days                                                           []Day
}

// Day is a calendar cell. Outside marks adjacent months. Blank cells beyond
// the supported years 0001 through 9999 have no ISO or Label and are disabled.
type Day struct {
	ISO, Label                         string
	Selected, Today, Outside, Disabled bool
}

func parse(iso string) (time.Time, error) {
	d, err := time.Parse(time.DateOnly, iso)
	if err != nil || d.Year() == 0 {
		return time.Time{}, fmt.Errorf("datepicker: invalid date %q", iso)
	}
	return d, nil
}

// New validates the complete configuration. Empty Value starts unselected.
func New(c Config) (*Picker, error) {
	if c.FirstDay < time.Sunday || c.FirstDay > time.Saturday {
		return nil, errors.New("datepicker: invalid first day of week")
	}
	if c.Weekdays == [7]string{} {
		c.Weekdays = [7]string{"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat"}
	}
	if c.MonthFormat == "" {
		c.MonthFormat = "January 2006"
	}
	if c.Min == "" {
		c.Min = "0001-01-01"
	}
	if c.Max == "" {
		c.Max = "9999-12-31"
	}
	if c.Today == "" {
		c.Today = time.Now().Format(time.DateOnly)
	}
	p := &Picker{today: c.Today, firstDay: c.FirstDay, format: c.MonthFormat, disabled: make(map[string]bool, len(c.Disabled))}
	for i := range p.weekdays {
		s := c.Weekdays[(int(c.FirstDay)+i)%7]
		if strings.TrimSpace(s) == "" {
			return nil, errors.New("datepicker: weekday labels must be nonblank")
		}
		p.weekdays[i] = s
	}
	var err error
	if p.min, err = parse(c.Min); err != nil {
		return nil, err
	}
	if p.max, err = parse(c.Max); err != nil {
		return nil, err
	}
	if p.max.Before(p.min) {
		return nil, errors.New("datepicker: minimum exceeds maximum")
	}
	if _, err = parse(c.Today); err != nil {
		return nil, err
	}
	for _, iso := range c.Disabled {
		if _, err = parse(iso); err != nil {
			return nil, err
		}
		p.disabled[iso] = true
	}
	if c.Value != "" && !p.Select(c.Value) {
		return nil, fmt.Errorf("datepicker: invalid or unavailable value %q", c.Value)
	}
	return p, nil
}

// Value returns the committed ISO date or "".
func (p *Picker) Value() string { return p.value }

// IsOpen reports whether the calendar is visible.
func (p *Picker) IsOpen() bool { return p.open }

// Open starts on the selected month or the nearest month to Today in range.
// Opening an already visible panel preserves the page being browsed.
func (p *Picker) Open() {
	if p.open {
		return
	}
	id := p.value
	if id == "" {
		id = p.today
	}
	d, _ := parse(id) // Both candidates were validated on assignment.
	if d.Before(p.min) {
		d = p.min
	}
	if d.After(p.max) {
		d = p.max
	}
	p.month = d.AddDate(0, 0, 1-d.Day())
	p.open = true
}

// Close dismisses the calendar without changing Value.
func (p *Picker) Close() { p.open = false }

// Toggle switches between Open and Close.
func (p *Picker) Toggle() {
	if p.open {
		p.Close()
	} else {
		p.Open()
	}
}

func monthIndex(d time.Time) int { return d.Year()*12 + int(d.Month()) }

func (p *Picker) canMove(delta int) bool {
	// Bound the delta itself before adding it. A caller can supply any int.
	m := monthIndex(p.month)
	return delta >= monthIndex(p.min)-m && delta <= monthIndex(p.max)-m
}

// Move changes the visible month by delta, including ±12 for a full year.
// A closed panel, a zero step or a destination outside the range returns false.
func (p *Picker) Move(delta int) bool {
	if !p.open || delta == 0 || !p.canMove(delta) {
		return false
	}
	p.month = p.month.AddDate(0, delta, 0)
	return true
}

func (p *Picker) allowed(d time.Time, iso string) bool {
	return !d.Before(p.min) && !d.After(p.max) && !p.disabled[iso]
}

// Select commits a valid, available date and closes the panel. Invalid input
// returns false and preserves the current selection and page.
func (p *Picker) Select(iso string) bool {
	d, err := parse(iso)
	if err != nil || !p.allowed(d, iso) {
		return false
	}
	p.value = iso
	p.Close()
	return true
}

// Today selects the configured reference date if it is available.
func (p *Picker) Today() bool { return p.Select(p.today) }

// Clear removes the selection and closes the calendar.
func (p *Picker) Clear() { p.value = ""; p.Close() }

// View returns an independent snapshot. Closed fields omit the calendar grid.
func (p *Picker) View() View {
	v := View{Open: p.open, Value: p.value}
	if !p.open {
		return v
	}
	v.Title = p.month.Format(p.format)
	v.Weekdays = p.weekdays
	v.PrevDisabled, v.NextDisabled = !p.canMove(-1), !p.canMove(1)
	v.PrevYearDisabled, v.NextYearDisabled = !p.canMove(-12), !p.canMove(12)
	today, _ := parse(p.today)
	v.TodayDisabled = !p.allowed(today, p.today)
	offset := (p.month.Weekday() - p.firstDay + 7) % 7
	d := p.month.AddDate(0, 0, -int(offset))
	v.Days = make([]Day, 42)
	for i := range v.Days {
		if d.Year() < 1 || d.Year() > 9999 {
			v.Days[i] = Day{Disabled: true, Outside: true}
		} else {
			iso := d.Format(time.DateOnly)
			v.Days[i] = Day{
				ISO: iso, Label: strconv.Itoa(d.Day()), Outside: d.Month() != p.month.Month(),
				Today: iso == p.today, Selected: iso == p.value, Disabled: !p.allowed(d, iso),
			}
		}
		d = d.AddDate(0, 0, 1)
	}
	return v
}
