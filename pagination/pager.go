// Package pagination computes page boundaries and a bounded page control.
// The application owns the data and can load one page at a time.
package pagination

import (
	"errors"
	"strconv"
	"strings"
)

// Pager tracks a one-based page. Construct it with New and serialize changes.
type Pager struct {
	total, size, page int
}

// View is an independent snapshot. Use rows[Start:End] for a local slice or
// send Start and End-Start to a data source as its offset and limit.
type View struct {
	Page, Pages, Total, Size int
	Start, End               int
	HasPrev, HasNext         bool
	Items                    []Item
	Compact                  bool // force the short strip on narrow screens
}

// Item represents a page number or an ellipsis (Number == 0). Wide numbers
// need room for at least four digits.
type Item struct {
	Number        int
	Current, Wide bool
}

// New accepts a nonnegative total and a positive page size.
func New(total, size int) (*Pager, error) {
	if total < 0 || size < 1 {
		return nil, errors.New("pagination: negative total or nonpositive page size")
	}
	return &Pager{total: total, size: size, page: 1}, nil
}

// Page returns the current one-based page.
func (p *Pager) Page() int { return p.page }

// Pages counts pages, including one empty page when total is zero.
func (p *Pager) Pages() int { return (max(1, p.total)-1)/p.size + 1 }

// GoTo selects an existing page. Invalid page numbers leave the pager intact.
func (p *Pager) GoTo(page int) bool {
	if page < 1 || page > p.Pages() {
		return false
	}
	p.page = page
	return true
}

// SetTotal accepts nonnegative counts and clamps the current page if needed.
func (p *Pager) SetTotal(total int) bool {
	if total < 0 {
		return false
	}
	p.total = total
	p.page = min(p.page, p.Pages())
	return true
}

// SetSize accepts positive sizes. The old page's first record remains visible.
func (p *Pager) SetSize(size int) bool {
	if size < 1 {
		return false
	}
	p.page = p.start()/size + 1
	p.size = size
	return true
}

// Action handles prev, next or a decimal page number. It returns false on
// invalid input and on attempts to go past the first or last page.
func (p *Pager) Action(value string) bool {
	switch value {
	case "prev":
		return p.GoTo(p.page - 1)
	case "next":
		return p.page < p.Pages() && p.GoTo(p.page+1)
	}
	n, err := strconv.ParseUint(strings.TrimSpace(value), 10, strconv.IntSize-1)
	return err == nil && p.GoTo(int(n))
}

func (p *Pager) start() int { return (p.page - 1) * p.size }

// View emits at most seven items, keeping both endpoints and the current
// page visible. Empty results have a zero-length range and no items.
func (p *Pager) View() View {
	start := p.start()
	pages := p.Pages()
	v := View{
		Page: p.page, Pages: pages, Total: p.total, Size: p.size,
		Start: start, End: start + min(p.size, p.total-start),
		HasPrev: p.page > 1, HasNext: p.page < pages, Compact: pages > 99999,
	}
	if p.total == 0 {
		return v
	}
	// Bound the loop even when pages is MaxInt. Zero marks skipped numbers.
	var numbers []int
	switch {
	case pages <= 7:
		numbers = []int{1, 2, 3, 4, 5, 6, 7}[:pages]
	case p.page <= 4:
		numbers = []int{1, 2, 3, 4, 5, 0, pages}
	case p.page >= pages-3:
		numbers = []int{1, 0, pages - 4, pages - 3, pages - 2, pages - 1, pages}
	default:
		numbers = []int{1, 0, p.page - 1, p.page, p.page + 1, 0, pages}
	}
	v.Items = make([]Item, len(numbers))
	for i, n := range numbers {
		v.Items[i] = Item{Number: n, Current: n == p.page, Wide: n > 999}
	}
	return v
}
