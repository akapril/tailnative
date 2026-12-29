package main

import (
	"cmp"
	"fmt"
	"strconv"
	"strings"
	"time"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/cascader"
	"github.com/akapril/tailnative/choice"
	"github.com/akapril/tailnative/datatable"
	"github.com/akapril/tailnative/datepicker"
	"github.com/akapril/tailnative/form"
	"github.com/akapril/tailnative/pagination"
	"github.com/akapril/tailnative/tabs"
	"github.com/akapril/tailnative/treeselect"
	"github.com/akapril/tailnative/treeview"
	"github.com/akapril/tailnative/virtuallist"
)

type trip struct {
	ID, City, Tour string
	Seats          int
}

var trips = []trip{
	{"hangzhou", "杭州", "沿湖骑行", 12},
	{"suzhou", "苏州", "园林漫步", 8},
	{"shanghai", "上海", "街巷摄影", 20},
	{"chengdu", "成都", "茶馆寻味", 16},
	{"chongqing", "重庆", "山城夜游", 6},
	{"kunming", "昆明", "湿地观鸟", 9},
	{"guangzhou", "广州", "早茶地图", 18},
	{"shenzhen", "深圳", "海岸徒步", 14},
}

type collections struct {
	Table              datatable.View
	Selected           int
	Detail             string
	Tree               treeview.View
	Path               string
	Tabs               tabs.View
	Trip               trip
	List               virtuallist.View[string]
	Pinned             string
	Category           treeselect.View
	Area               cascader.View
	Pages              pagination.View
	PageRows           []string
	PageError          string
	Date               datepicker.View
	Combo, Auto, Multi choice.View

	Name, Count           string
	NameError, CountError string
	Confirmation          string

	table              *datatable.Table[trip]
	tree               *treeview.Tree
	tabs               *tabs.Tabs
	list               *virtuallist.List[string]
	category           *treeselect.Picker
	area               *cascader.Picker
	pages              *pagination.Pager
	date               *datepicker.Picker
	combo, auto, multi *choice.Model
	draft              *form.Form
}

// All constructors below receive fixed gallery data.
func listMust[T any](value T, err error) T {
	if err != nil {
		panic(err)
	}
	return value
}

func tripAt(index int) string {
	t := trips[index%len(trips)]
	return fmt.Sprintf("路线 %04d      %s   ·   %s", index+1, t.City, t.Tour)
}

func (c *collections) reset() {
	*c = collections{}
	c.table = listMust(datatable.New([]datatable.Column[trip]{
		{Key: "city", Title: "目的地", Text: func(t trip) string { return t.City }, Compare: func(a, b trip) int { return cmp.Compare(a.City, b.City) }},
		{Key: "tour", Title: "体验", Text: func(t trip) string { return t.Tour }, Compare: func(a, b trip) int { return cmp.Compare(a.Tour, b.Tour) }},
		{Key: "seats", Title: "余位", Text: func(t trip) string { return strconv.Itoa(t.Seats) }, Compare: func(a, b trip) int { return cmp.Compare(a.Seats, b.Seats) }},
	}, func(t trip) string { return t.ID }, 4))
	if err := c.table.SetRows(trips); err != nil {
		panic(err)
	}
	nodes := []treeview.Node{{ID: "east", Label: "华东"}, {ID: "west", Label: "西南"}, {ID: "south", Label: "华南"}}
	var cities []choice.Option
	var panels []tabs.Tab
	for i, t := range trips {
		nodes = append(nodes, treeview.Node{ID: t.ID, Parent: nodes[i/3].ID, Label: t.City})
		cities = append(cities, choice.Option{ID: t.ID, Label: t.City, Keywords: t.ID})
		panels = append(panels, tabs.Tab{ID: t.ID, Label: t.City, Closable: i != 0})
	}
	c.tree = listMust(treeview.New(nodes, 7))
	c.tree.Select(trips[0].ID)
	c.tabs = listMust(tabs.New(panels, 4))
	c.list = listMust(virtuallist.New(1000, 44, 308, 2, tripAt))
	c.category = listMust(treeselect.New(nodes, 5))
	c.area = listMust(cascader.New(nodes, 5))
	c.pages = listMust(pagination.New(96, 5))
	c.date = listMust(datepicker.New(datepicker.Config{
		FirstDay: time.Monday, MonthFormat: "2006 年 1 月",
		Weekdays: [7]string{"日", "一", "二", "三", "四", "五", "六"},
	}))
	c.combo = listMust(choice.New(choice.ComboBox, cities, 4, 0))
	c.auto = listMust(choice.New(choice.AutoComplete, cities, 4, 0))
	c.multi = listMust(choice.New(choice.MultiSelect, cities, 4, 3))
	c.draft = form.New(form.Schema{
		"name":  {form.Required("请填写姓名"), form.MaxLength(12, "姓名不能超过 12 个字")},
		"count": {form.Required("请填写人数"), form.IntRange(1, 8, "请输入 1 到 8 的整数")},
	}, form.Values{"count": "2"})
	c.updateTable()
	c.updateTree()
	c.updateTabs()
	c.updatePage()
	c.updateForm()
	c.List, c.Date = c.list.View(), c.date.View()
	c.updatePickers()
}

func (c *collections) updateTable() {
	c.Table, c.Selected = c.table.View(), c.table.SelectedCount()
	for _, t := range trips {
		if t.ID == c.table.Active() {
			c.Detail = fmt.Sprintf("%s  ·  %s  ·  剩余 %d 席", t.City, t.Tour, t.Seats)
		}
	}
}

func (c *collections) updateTree() {
	c.Tree = c.tree.View()
	var path []string
	for _, n := range c.tree.Path(c.tree.Selected()) {
		path = append(path, n.Label)
	}
	c.Path = strings.Join(path, "   /   ")
}

func (c *collections) updateTabs() {
	c.Tabs = c.tabs.View()
	for _, t := range trips {
		if t.ID == c.tabs.Active() {
			c.Trip = t
			break
		}
	}
}

func (c *collections) updatePage() {
	c.Pages = c.pages.View()
	c.PageRows = nil
	for i := c.Pages.Start; i < c.Pages.End; i++ {
		c.PageRows = append(c.PageRows, tripAt(i))
	}
}

func (c *collections) updateForm() {
	c.Name, c.Count = c.draft.Value("name"), c.draft.Value("count")
	c.NameError, c.CountError = c.draft.Error("name"), c.draft.Error("count")
}

func (c *collections) updatePickers() {
	c.Category, c.Area = c.category.View(), c.area.View()
	c.Combo, c.Auto, c.Multi = c.combo.View(), c.auto.View(), c.multi.View()
}

// Resolve model pointers on each event. Switching demos replaces all models.
func (c *collections) bind(app *tn.App) {
	on := func(update func(), fn func(string)) tn.Handler {
		return func(e tn.Event) { fn(e.Value); update() }
	}
	app.On("list-sort", on(c.updateTable, func(v string) { c.table.Sort(v) }))
	app.On("list-all", on(c.updateTable, func(string) { c.table.TogglePage() }))
	app.On("list-toggle", on(c.updateTable, func(v string) { c.table.Toggle(v) }))
	app.On("list-open", on(c.updateTable, func(v string) { c.table.Activate(v) }))
	app.On("list-prev", on(c.updateTable, func(string) { c.table.GoTo(c.table.Page() - 1) }))
	app.On("list-next", on(c.updateTable, func(string) { c.table.GoTo(c.table.Page() + 1) }))
	app.On("list-expand", on(c.updateTree, func(v string) { c.tree.Toggle(v) }))
	app.On("list-select", on(c.updateTree, func(v string) { c.tree.Select(v) }))
	app.On("list-tree-prev", on(c.updateTree, func(string) { c.tree.GoTo(c.tree.Page() - 1) }))
	app.On("list-tree-next", on(c.updateTree, func(string) { c.tree.GoTo(c.tree.Page() + 1) }))
	app.On("list-tab", on(c.updateTabs, func(v string) { c.tabs.Activate(v) }))
	app.On("list-tab-close", on(c.updateTabs, func(v string) { c.tabs.Close(v) }))
	app.On("list-tab-prev", on(c.updateTabs, func(string) { c.tabs.Move(-1) }))
	app.On("list-tab-next", on(c.updateTabs, func(string) { c.tabs.Move(1) }))
	app.On("list-scroll", func(e tn.Event) {
		if c.list.Scroll(e.Value) {
			c.List = c.list.View()
		}
	})
	app.On("list-pin", func(e tn.Event) { c.Pinned = e.Value })
	app.On("list-page", func(e tn.Event) {
		c.PageError = ""
		if !c.pages.Action(e.Value) {
			c.PageError = fmt.Sprintf("页码范围为 1 到 %d", c.pages.Pages())
		}
		c.updatePage()
	})
	date := func() { c.Date = c.date.View() }
	move := func(step int) tn.Handler {
		return on(date, func(v string) {
			if v == "12" {
				c.date.Move(step * 12)
			} else {
				c.date.Move(step)
			}
		})
	}
	app.On("list-date", on(date, func(string) { c.date.Toggle() }))
	app.On("list-date-prev", move(-1))
	app.On("list-date-next", move(1))
	app.On("list-date-pick", on(date, func(v string) { c.date.Select(v) }))
	app.On("list-today", on(date, func(string) { c.date.Today() }))
	app.On("list-date-clear", on(date, func(string) { c.date.Clear() }))

	queryChanged := func() { c.updatePickers(); app.Update() }
	app.On("list-category", on(c.updatePickers, func(v string) { c.category.Action(v) }))
	app.On("list-category-query", on(queryChanged, func(v string) { c.category.Input(v) }))
	app.On("list-category-toggle", on(c.updatePickers, func(v string) { c.category.Toggle(v) }))
	app.On("list-category-pick", on(c.updatePickers, func(v string) { c.category.Choose(v) }))
	app.On("list-area", on(c.updatePickers, func(v string) { c.area.Action(v) }))
	app.On("list-area-pick", on(c.updatePickers, func(v string) { c.area.Choose(v) }))
	app.On("list-combo", on(c.updatePickers, func(v string) { c.combo.Action(v) }))
	app.On("list-auto", on(c.updatePickers, func(v string) { c.auto.Action(v) }))
	app.On("list-multi", on(c.updatePickers, func(v string) { c.multi.Action(v) }))
	// Only one picker is mounted. AutoComplete also accepts text while closed.
	choiceField := func() *choice.Model {
		if c.combo.IsOpen() {
			return c.combo
		}
		if c.multi.IsOpen() {
			return c.multi
		}
		return c.auto
	}
	app.On("list-query", on(queryChanged, func(v string) { choiceField().Input(v) }))
	app.On("list-pick", on(c.updatePickers, func(v string) { choiceField().Choose(v) }))
	key := func(cmd string) tn.Handler {
		return on(c.updatePickers, func(string) {
			if c.category.IsOpen() {
				c.category.Action(cmd)
			} else {
				choiceField().Action(cmd)
			}
		})
	}
	app.On("list-up", key("up"))
	app.On("list-down", key("down"))
	app.On("list-accept", key("submit"))
	app.On("list-escape", key("close"))
	edit := func(name string) tn.Handler {
		return func(e tn.Event) {
			c.Confirmation = ""
			c.draft.Set(name, e.Value)
			c.updateForm()
			app.Update()
		}
	}
	app.On("list-name", edit("name"))
	app.On("list-count", edit("count"))
	app.On("list-validate", func(tn.Event) {
		if c.draft.Validate() {
			c.Confirmation = fmt.Sprintf("%s   ·   %s 人   ·   校验通过", c.Name, c.Count)
		}
		c.updateForm()
	})
}
