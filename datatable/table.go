// Package datatable manages a sortable, filterable and selectable page of rows.
// It can be used independently of a window or renderer.
package datatable

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// Column describes one field. Key identifies it across sort changes. Width is
// in logical pixels, with zero requesting flexible space. Text formats a cell.
// Compare orders the original values by sign, with nil disabling sorting.
type Column[T any] struct {
	Key, Title string
	Width      int
	Text       func(T) string
	Compare    func(a, b T) int
	Class      func(T) string // Optional trusted style classes for the cell, e.g. low stock.
}

// Table owns an in-memory snapshot. Construct it with New and keep it on a
// single goroutine. Treat reference fields in T as immutable. Callbacks must
// be read-only and row IDs must be stable for the lifetime of a record.
type Table[T any] struct {
	columns        []Column[T]
	key            func(T) string
	pageSize, page int
	sortBy         int
	descending     bool
	filter         func(T) bool

	rows     []T
	ids      []string
	order    []int          // filtered and sorted indices into rows and ids
	position map[string]int // ID to index in order, or -1 if filtered out
	selected map[string]bool
	active   string
}

// New creates an empty table with one or more columns, a row ID function
// and a positive number of rows per page.
func New[T any](columns []Column[T], key func(T) string, pageSize int) (*Table[T], error) {
	if len(columns) == 0 || key == nil || pageSize <= 0 {
		return nil, errors.New("datatable: columns, row key and positive page size are required")
	}
	seen := make(map[string]bool, len(columns))
	for _, col := range columns {
		if strings.TrimSpace(col.Key) == "" || seen[col.Key] || col.Width < 0 || col.Text == nil {
			return nil, fmt.Errorf("datatable: invalid or duplicate column %q", col.Key)
		}
		seen[col.Key] = true
	}
	return &Table[T]{
		columns: slices.Clone(columns), key: key, pageSize: pageSize,
		page: 1, sortBy: -1, selected: make(map[string]bool),
	}, nil
}

// Columns returns a copy of the column definitions.
func (t *Table[T]) Columns() []Column[T] { return slices.Clone(t.columns) }

// ID returns the key function's result for row.
func (t *Table[T]) ID(row T) string { return t.key(row) }

// SetRows replaces the rows with a shallow copy, retaining the filter, sort,
// active ID and selections that still exist. The page is clamped to the last
// available page. Blank or duplicate IDs leave the previous state intact.
func (t *Table[T]) SetRows(rows []T) error {
	ids := make([]string, len(rows))
	pos := make(map[string]int, len(rows))
	for i, row := range rows {
		id := t.key(row)
		if strings.TrimSpace(id) == "" {
			return fmt.Errorf("datatable: blank ID at row %d", i+1)
		}
		if _, ok := pos[id]; ok {
			return fmt.Errorf("datatable: duplicate ID %q", id)
		}
		ids[i], pos[id] = id, i
	}
	for id := range t.selected {
		if _, ok := pos[id]; !ok {
			delete(t.selected, id)
		}
	}
	if _, ok := pos[t.active]; !ok {
		t.active = ""
	}
	t.rows, t.ids, t.position = slices.Clone(rows), ids, pos
	t.order = make([]int, 0, len(rows))
	t.rebuild()
	return nil
}

// Filter returns to the first page and keeps selections and the active ID,
// including hidden rows. Pass nil to include every row.
func (t *Table[T]) Filter(keep func(T) bool) {
	t.filter = keep
	t.page = 1
	t.rebuild()
}

// Sort starts in ascending order, reverses on repeated calls with the same
// key, and returns to the first page. Equal rows keep their SetRows order.
// Unknown and unsortable columns return false without changing the table.
func (t *Table[T]) Sort(key string) bool {
	for i, c := range t.columns {
		if c.Key == key && c.Compare != nil {
			t.descending = t.sortBy == i && !t.descending
			t.sortBy = i
			t.page = 1
			t.rebuild()
			return true
		}
	}
	return false
}

// SortState returns the current column key (empty before the first sort)
// and whether its direction is descending.
func (t *Table[T]) SortState() (key string, descending bool) {
	if t.sortBy < 0 {
		return "", false
	}
	return t.columns[t.sortBy].Key, t.descending
}

func (t *Table[T]) rebuild() {
	t.order = t.order[:0]
	for i, row := range t.rows {
		if t.filter != nil && !t.filter(row) {
			t.position[t.ids[i]] = -1
			continue
		}
		t.order = append(t.order, i)
	}
	if t.sortBy >= 0 {
		compare := t.columns[t.sortBy].Compare
		slices.SortStableFunc(t.order, func(a, b int) int {
			if t.descending {
				a, b = b, a
			}
			return compare(t.rows[a], t.rows[b])
		})
	}
	for i, index := range t.order {
		t.position[t.ids[index]] = i
	}
	t.page = min(t.page, t.Pages())
}

// Count returns the number of rows passing the filter across all pages.
func (t *Table[T]) Count() int { return len(t.order) }

// Page returns the current one-based page number.
func (t *Table[T]) Page() int { return t.page }

// Pages returns the page count. An empty table has one empty page.
func (t *Table[T]) Pages() int { return (max(1, t.Count())-1)/t.pageSize + 1 }

// GoTo switches to a valid page and returns false for an invalid number.
func (t *Table[T]) GoTo(page int) bool {
	if page < 1 || page > t.Pages() {
		return false
	}
	t.page = page
	return true
}

func (t *Table[T]) pageIndices() []int {
	tail := t.order[(t.page-1)*t.pageSize:]
	return tail[:min(len(tail), t.pageSize)]
}

// Rows returns a shallow copy of just the current page in display order.
func (t *Table[T]) Rows() []T {
	page := t.pageIndices()
	rows := make([]T, len(page))
	for i, index := range page {
		rows[i] = t.rows[index]
	}
	return rows
}

// Selected reports whether the row is selected, including hidden rows.
func (t *Table[T]) Selected(id string) bool { return t.selected[id] }

// SelectedCount counts selections across the entire input.
func (t *Table[T]) SelectedCount() int { return len(t.selected) }

// SelectedIDs returns selections in the most recent SetRows input order.
func (t *Table[T]) SelectedIDs() []string {
	ids := make([]string, 0, len(t.selected))
	for _, id := range t.ids {
		if t.selected[id] {
			ids = append(ids, id)
		}
	}
	return ids
}

// ClearSelection deselects every row.
func (t *Table[T]) ClearSelection() { clear(t.selected) }

// Toggle flips the selection for an existing ID. Unknown IDs return false.
func (t *Table[T]) Toggle(id string) bool {
	if _, ok := t.position[id]; !ok {
		return false
	}
	if t.selected[id] {
		delete(t.selected, id)
	} else {
		t.selected[id] = true
	}
	return true
}

// AllSelected reports whether the current page is nonempty and fully selected.
func (t *Table[T]) AllSelected() bool {
	page := t.pageIndices()
	for _, index := range page {
		if !t.selected[t.ids[index]] {
			return false
		}
	}
	return len(page) > 0
}

// TogglePage selects the current page or deselects it if fully selected.
func (t *Table[T]) TogglePage() {
	deselect := t.AllSelected()
	for _, index := range t.pageIndices() {
		id := t.ids[index]
		if deselect {
			delete(t.selected, id)
		} else {
			t.selected[id] = true
		}
	}
}

// Active returns the active row ID independently of multi-selection.
func (t *Table[T]) Active() string { return t.active }

// Activate moves to the page containing id and marks it active. An empty ID
// clears the active row. Unknown or filtered IDs return false.
func (t *Table[T]) Activate(id string) bool {
	if id != "" {
		pos, ok := t.position[id]
		if !ok || pos < 0 {
			return false
		}
		t.page = pos/t.pageSize + 1
	}
	t.active = id
	return true
}

// Move advances by delta rows across pages. With no active row on this page,
// moving forward starts at its first row and backward at its last. Zero or
// out-of-bounds moves return false without changing the page or active ID.
func (t *Table[T]) Move(delta int) bool {
	if delta == 0 || t.Count() == 0 {
		return false
	}
	pos, ok := t.position[t.active]
	if !ok || pos < 0 || pos/t.pageSize+1 != t.page {
		page := t.pageIndices()
		if delta < 0 {
			t.active = t.ids[page[len(page)-1]]
		} else {
			t.active = t.ids[page[0]]
		}
		return true
	}
	if delta < -pos || delta >= t.Count()-pos {
		return false
	}
	return t.Activate(t.ids[t.order[pos+delta]])
}
