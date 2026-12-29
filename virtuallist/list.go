// Package virtuallist renders a bounded window into a fixed-height data source.
package virtuallist

import (
	"errors"
	"math"
	"strconv"
)

// List owns viewport state. Use it on the UI goroutine. The source must keep
// each index stable until Reset, which also changes the scroll container key.
type List[T any] struct {
	count, row, height, extra int
	offset                    int
	generation                uint64
	at                        func(int) T
}

// View contains a half-open interval [Start, End) with spacers in logical units.
// Rows is a new slice. Data values are copied by assignment.
type View[T any] struct {
	Rows                []Row[T]
	Start, End, Total   int
	Top, Bottom, Height int
	Generation          uint64
}

// Row is the template scope inside ui-virtual-list.
type Row[T any] struct {
	Index, Height int
	Data          T
}

// New creates a viewport of height logical units. Overscan counts extra rows
// on each side. View calls at only for the rows it returns. Keep at inexpensive.
func New[T any](total, rowHeight, height, overscan int, at func(int) T) (*List[T], error) {
	if rowHeight <= 0 || height <= 0 || overscan < 0 || at == nil {
		return nil, errors.New("virtuallist: invalid dimensions or nil source")
	}
	l := &List[T]{row: rowHeight, height: height, extra: overscan, at: at}
	if err := l.Reset(total); err != nil {
		return nil, err
	}
	return l, nil
}

// Reset returns to the top after a change of dataset, order or page.
// An invalid size leaves the current view intact.
func (l *List[T]) Reset(total int) error {
	if total < 0 || total > math.MaxInt/l.row {
		return errors.New("virtuallist: invalid total or document height overflow")
	}
	l.count, l.offset = total, 0
	l.generation++
	return nil
}

// Scroll accepts a nonnegative logical offset from an on:scroll binding.
// It clamps elastic overscroll and reports whether the offset changed.
func (l *List[T]) Scroll(value string) bool {
	top, err := strconv.Atoi(value)
	if err != nil || top < 0 {
		return false
	}
	top = min(top, max(0, l.count*l.row-l.height))
	if top == l.offset {
		return false
	}
	l.offset = top
	return true
}

// View reads only the visible rows and overscan, including partial rows.
func (l *List[T]) View() View[T] {
	start := max(0, l.offset/l.row-l.extra)
	bottom := min(l.height, l.count*l.row) + l.offset
	end := bottom / l.row
	if bottom%l.row != 0 {
		end++
	}
	end += min(l.count-end, l.extra)
	v := View[T]{Start: start, End: end, Total: l.count, Top: start * l.row, Bottom: (l.count - end) * l.row, Height: l.height, Generation: l.generation, Rows: make([]Row[T], end-start)}
	for i := start; i < end; i++ {
		v.Rows[i-start] = Row[T]{Index: i, Height: l.row, Data: l.at(i)}
	}
	return v
}
