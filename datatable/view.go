package datatable

import "strconv"

// View is the data expected by widgets.DataTable(). It contains just one page.
type View struct {
	Headers     []Header
	Rows        []Row
	Page, Pages int
	AllSelected bool
}

// Header includes the visual sort indicator in Title.
type Header struct {
	Key, Title, Width string
	Sortable, Sorted  bool
}

// Row uses the original ID for both template keys and event values.
type Row struct {
	ID               string
	Active, Selected bool
	Cells            []Cell
}

// Cell carries display text and the same width class as its header.
type Cell struct {
	Text, Width, Class string
}

// View formats only the current page, in display order. Refresh this snapshot
// after changing the table. Text and IDs are escaped by normal data bindings.
func (t *Table[T]) View() View {
	columns, rows := t.columns, t.pageIndices()
	v := View{
		Page: t.Page(), Pages: t.Pages(), AllSelected: t.AllSelected(),
		Headers: make([]Header, len(columns)), Rows: make([]Row, len(rows)),
	}
	key, descending := t.SortState()
	for i, c := range columns {
		h := Header{Key: c.Key, Title: c.Title, Width: "flex-1", Sortable: c.Compare != nil, Sorted: key == c.Key}
		if c.Width > 0 {
			h.Width = "w-[" + strconv.Itoa(c.Width) + "px]"
		}
		if h.Sorted {
			if descending {
				h.Title += " ↓"
			} else {
				h.Title += " ↑"
			}
		}
		v.Headers[i] = h
	}
	for i, index := range rows {
		r, id := t.rows[index], t.ids[index]
		cells := make([]Cell, len(columns))
		for j, c := range columns {
			cells[j] = Cell{Text: c.Text(r), Width: v.Headers[j].Width}
			if c.Class != nil {
				cells[j].Class = c.Class(r)
			}
		}
		v.Rows[i] = Row{ID: id, Active: id == t.Active(), Selected: t.Selected(id), Cells: cells}
	}
	return v
}
