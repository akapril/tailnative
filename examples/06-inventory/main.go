// Inventory demonstrates a paged data table and a validated draft editor.
// All 10,000 records are generated in memory on launch.
package main

import (
	_ "embed"
	"log"
	"strconv"
	"strings"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/datatable"
	"github.com/akapril/tailnative/form"
	"github.com/akapril/tailnative/widgets"
)

//go:embed ui.html
var ui string

type screen struct {
	Table                                                   datatable.View
	Total, Available, Low, Matches, Selected, SelectedUnits int
	OnlyLow, Dirty                                          bool
	ID, Query, Message, Preview, PageInput                  string
	Draft, Errors                                           form.Values
}

type inventory struct {
	app   *tn.App
	table *datatable.Table[item]
	draft *form.Form
	items []item
	index map[string]int
	v     screen
}

func main() {
	w, err := newInventory()
	if err != nil {
		log.Fatal(err)
	}
	if err := w.app.Run(ui, &w.v); err != nil {
		log.Fatal(err)
	}
}

func newInventory() (*inventory, error) {
	grid, err := datatable.New(columns(), func(r item) string { return r.ID }, 10)
	if err != nil {
		return nil, err
	}
	lib := component.Library{widgets.Search, widgets.Badge, widgets.DataTable(), widgets.FormField()}
	w := &inventory{
		app:   tn.New("Inventory", 1200, 804).MinSize(1120, 804).TemplateCompiler(lib.Compile),
		table: grid,
		draft: form.New(itemSchema(), nil),
		items: sampleItems(),
	}
	w.index = make(map[string]int, len(w.items))
	for i, r := range w.items {
		w.index[r.ID] = i
	}
	if err := w.reload(); err != nil {
		return nil, err
	}
	grid.Activate(w.items[0].ID)
	w.reset()
	w.bind()
	return w, nil
}

func (w *inventory) reload() error {
	if err := w.table.SetRows(w.items); err != nil {
		return err
	}
	w.v.Total, w.v.Low, w.v.Available = len(w.items), 0, 0
	for _, r := range w.items {
		w.v.Available += r.available()
		if r.low() {
			w.v.Low++
		}
	}
	w.selection()
	return nil
}

func (w *inventory) refresh() {
	w.v.Table = w.table.View()
	w.v.Matches = w.table.Count()
}

func (w *inventory) selection() {
	w.v.Selected = w.table.SelectedCount()
	w.v.SelectedUnits = 0
	for _, id := range w.table.SelectedIDs() {
		w.v.SelectedUnits += w.items[w.index[id]].available()
	}
	w.refresh()
}

func (w *inventory) filter() {
	query, low := strings.ToLower(strings.TrimSpace(w.v.Query)), w.v.OnlyLow
	w.table.Filter(func(r item) bool {
		return (!low || r.low()) && (query == "" || strings.Contains(strings.ToLower(r.ID), query) || strings.Contains(strings.ToLower(r.Name), query))
	})
	w.refresh()
}

func (w *inventory) syncDraft() {
	v := &w.v
	v.Dirty, v.Draft = w.draft.Dirty(), w.draft.Values()
	v.Errors = form.Values{}
	for name := range v.Draft {
		v.Errors[name] = w.draft.Error(name)
	}
	stock, e1 := number(v.Draft["stock"])
	reserved, e2 := number(v.Draft["reserved"])
	v.Preview = "—"
	if e1 == nil && e2 == nil && stock >= reserved && reserved >= 0 && stock <= 99999 {
		v.Preview = strconv.Itoa(stock - reserved)
	}
}

func (w *inventory) reset() {
	w.v.ID = w.table.Active()
	w.draft.Reset(w.items[w.index[w.v.ID]].values())
	w.v.Message = ""
	w.syncDraft()
	w.refresh()
}

func (w *inventory) save(tn.Event) {
	if !w.draft.Validate() {
		w.syncDraft()
		w.v.Message = "请修正标出的字段，原记录已保留"
		return
	}
	idx := w.index[w.v.ID]
	old := w.items[idx]
	next := old
	next.Name = strings.TrimSpace(w.draft.Value("name"))
	next.Stock, _ = number(w.draft.Value("stock"))
	next.Reserved, _ = number(w.draft.Value("reserved"))
	next.Limit, _ = number(w.draft.Value("limit"))
	w.items[idx] = next
	if err := w.reload(); err != nil {
		w.items[idx] = old
		w.v.Message = err.Error()
		return
	}
	// Re-sort and follow the edited item when it still matches the filter.
	w.table.Activate(next.ID)
	w.reset()
	w.v.Message = next.ID + " 已更新，本次演示关闭后重置"
}

func (w *inventory) canSwitch() bool {
	if w.draft.Dirty() {
		w.v.Message = "请先保存或还原当前商品的修改"
		return false
	}
	return true
}

func (w *inventory) move(delta int) {
	if w.canSwitch() && w.table.Move(delta) {
		w.reset()
	}
}

func (w *inventory) bind() {
	a, t := w.app, w.table
	a.On("page", func(e tn.Event) { w.v.PageInput = e.Value })
	a.On("jump", func(tn.Event) {
		page, err := number(w.v.PageInput)
		if err != nil || !t.GoTo(page) {
			w.v.Message = "请输入 1 到 " + strconv.Itoa(t.Pages()) + " 之间的页码"
			return
		}
		w.v.PageInput, w.v.Message = "", ""
		w.refresh()
	})
	a.On("sort", func(e tn.Event) { t.Sort(e.Value); w.refresh() })
	a.On("toggle", func(e tn.Event) { t.Toggle(e.Value); w.selection() })
	a.On("all", func(tn.Event) { t.TogglePage(); w.selection() })
	a.On("deselect", func(tn.Event) { t.ClearSelection(); w.selection() })
	a.On("next", func(tn.Event) { t.GoTo(t.Page() + 1); w.refresh() })
	a.On("prev", func(tn.Event) { t.GoTo(t.Page() - 1); w.refresh() })
	a.On("open", func(e tn.Event) {
		if w.canSwitch() && t.Activate(e.Value) {
			w.reset()
		}
	})
	a.On("query", func(e tn.Event) { w.v.Query = e.Value })
	a.On("search", func(tn.Event) { w.filter() })
	a.On("low", func(tn.Event) { w.v.OnlyLow = !w.v.OnlyLow; w.filter() })
	a.On("clear", func(tn.Event) { w.v.Query, w.v.OnlyLow = "", false; w.filter() })
	a.On("locate", func(tn.Event) {
		w.v.Query, w.v.OnlyLow = "", false
		t.Filter(nil)
		t.Activate(w.v.ID)
		w.refresh()
	})
	edit := func(e tn.Event) {
		w.draft.Set(e.Name, e.Value)
		w.v.Message = ""
		w.syncDraft()
		a.Update()
	}
	a.On("name", edit).On("stock", edit).On("reserved", edit).On("limit", edit)
	a.On("reset", func(tn.Event) { w.reset() })
	a.On("save", w.save)
	a.OnKey("j", func(tn.Event) { w.move(1) })
	a.OnKey("k", func(tn.Event) { w.move(-1) })
	a.OnKeyWhen("x", func() bool {
		for _, row := range w.v.Table.Rows {
			if row.Active {
				return true
			}
		}
		return false
	}, func(tn.Event) { t.Toggle(t.Active()); w.selection() })
}
