// Folio is an offline index of synthetic journal issues with a local reading list.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"maps"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/cascader"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/examples/internal/localfile"
	"github.com/akapril/tailnative/pagination"
	"github.com/akapril/tailnative/treeselect"
	"github.com/akapril/tailnative/treeview"
	"github.com/akapril/tailnative/virtuallist"
	"github.com/akapril/tailnative/widgets"
)

//go:embed ui.html
var ui string

const records = 100_000
const pageSize = 250

type series struct{ group, id, kind, title, edition string }

var journals = []series{
	{"art", "design", "设计", "版面与秩序", "FORM"},
	{"art", "photo", "摄影", "光的切面", "LENS"},
	{"city", "architecture", "建筑", "空间笔记", "SPACE"},
	{"earth", "plant", "植物", "森林来信", "FLORA"},
	{"city", "travel", "旅行", "沿途风景", "ROUTE"},
	{"art", "drawing", "绘画", "纸上色彩", "PAINT"},
	{"earth", "ocean", "海洋", "潮汐手记", "TIDE"},
	{"city", "history", "地方志", "城南旧事", "LOCAL"},
}
var branches = []treeview.Node{
	{ID: "sh", Label: "上海", Parent: "east"}, {ID: "hz", Label: "杭州", Parent: "east"},
	{ID: "bj", Label: "北京", Parent: "north"}, {ID: "tj", Label: "天津", Parent: "north"},
	{ID: "gz", Label: "广州", Parent: "south"}, {ID: "sz", Label: "深圳", Parent: "south"},
}

type issue struct {
	ID                                         int
	Code, Title, Kind, Region, Number, Edition string
	Current, Pinned                            bool
}

type screen struct {
	Query, Status string
	Category      treeselect.View
	Area          cascader.View
	Pages         pagination.View
	List          virtuallist.View[issue]
	Book          issue
	Count         int
	Shelf, Failed bool
}

type catalog struct {
	app                *tn.App
	file               *localfile.File
	pins               map[int]bool
	category           *treeselect.Picker
	area               *cascader.Picker
	pages              *pagination.Pager
	list               *virtuallist.List[issue]
	matches            []int
	keyword            string
	categoryID, areaID string
	selected           int
	view               screen
}

func main() {
	path := os.Getenv("FOLIO_FILE")
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		path = filepath.Join(dir, "TailNative", "Folio", "reading.json")
	}
	c, err := newCatalog(path)
	if err != nil {
		log.Fatal(err)
	}
	if err = c.app.Run(ui, &c.view); err != nil {
		log.Fatal(err)
	}
}

func newCatalog(path string) (*catalog, error) {
	file, raw, err := localfile.Read(path)
	if err != nil {
		return nil, err
	}
	c := &catalog{file: file, pins: map[int]bool{}}
	if raw != nil {
		var ids []int
		if err := json.Unmarshal(raw, &ids); err != nil || ids == nil {
			return nil, errors.New("folio: invalid reading list")
		}
		for _, id := range ids {
			if id <= 0 || id > records || c.pins[id] {
				return nil, fmt.Errorf("folio: invalid or duplicate issue %d", id)
			}
			c.pins[id] = true
		}
	}
	categories := []treeview.Node{{ID: "art", Label: "艺术"}, {ID: "city", Label: "城市"}, {ID: "earth", Label: "自然"}}
	for _, s := range journals {
		categories = append(categories, treeview.Node{ID: s.id, Label: s.kind, Parent: s.group})
	}
	locations := []treeview.Node{{ID: "east", Label: "华东"}, {ID: "north", Label: "华北"}, {ID: "south", Label: "华南"}}
	c.category, err = treeselect.New(categories, 5)
	if err != nil {
		return nil, err
	}
	c.area, err = cascader.New(append(locations, branches...), 4)
	if err != nil {
		return nil, err
	}
	c.pages, err = pagination.New(records, pageSize)
	if err != nil {
		return nil, err
	}
	c.list, err = virtuallist.New(0, 48, 384, 2, func(i int) issue {
		return c.issue(c.matches[c.view.Pages.Start+i])
	})
	if err != nil {
		return nil, err
	}
	lib := component.Library{widgets.TreeSelect(), widgets.Cascader(), widgets.Pagination(), widgets.VirtualList()}
	c.app = tn.New("Folio", 1120, 752).MinSize(1080, 740).TemplateCompiler(lib.Compile)
	c.bind()
	c.filter()
	return c, nil
}

func source(id int) (series, treeview.Node) {
	i := id - 1
	return journals[i%len(journals)], branches[(i%len(journals)+i/len(journals))%len(branches)]
}

func (c *catalog) issue(id int) issue {
	if id == 0 {
		return issue{}
	}
	s, b := source(id)
	return issue{ID: id, Code: fmt.Sprintf("F-%06d", id), Title: s.title, Kind: s.kind, Edition: s.edition,
		Region: b.Label, Number: fmt.Sprintf("%04d", (id-1)/len(journals)+1), Current: c.selected == id, Pinned: c.pins[id]}
}

// The result index holds only record IDs. Build full issue data for the
// visible window and the selected issue, even when all 100,000 IDs match.
func (c *catalog) filter() {
	category, area := c.category.Selected(), c.area.Selected()
	c.categoryID, c.areaID = category, area
	q := strings.ToLower(strings.TrimSpace(c.keyword))
	number, _ := strconv.Atoi(strings.TrimPrefix(q, "f-"))
	c.matches = c.matches[:0]
	for id := 1; id <= records; id++ {
		if c.view.Shelf && !c.pins[id] {
			continue
		}
		s, b := source(id)
		if (category != "" && category != s.group && category != s.id) || (area != "" && area != b.ID) {
			continue
		}
		if q != "" && id != number && !strings.Contains(s.title, q) && !strings.Contains(s.kind, q) && !strings.Contains(b.Label, q) {
			continue
		}
		c.matches = append(c.matches, id)
	}
	c.pages.SetTotal(len(c.matches))
	c.pages.GoTo(1)
	c.loadPage()
}

func (c *catalog) loadPage() {
	v := c.pages.View()
	c.view.Pages = v
	c.selected = 0
	if v.End > v.Start {
		c.selected = c.matches[v.Start]
	}
	// Both bounds come from the fixed page size.
	if err := c.list.Reset(v.End - v.Start); err != nil {
		panic(err)
	}
	c.view.Failed, c.view.Status = false, ""
	c.refresh()
}

func (c *catalog) refresh() {
	v := &c.view
	v.Category, v.Area = c.category.View(), c.area.View()
	v.List = c.list.View()
	v.Book = c.issue(c.selected)
	v.Count = len(c.pins)
}

func (c *catalog) pin() {
	if c.selected == 0 {
		return
	}
	next := maps.Clone(c.pins)
	adding := !next[c.selected]
	if adding {
		next[c.selected] = true
	} else {
		delete(next, c.selected)
	}
	ids := slices.Sorted(maps.Keys(next))
	if ids == nil {
		ids = []int{}
	}
	raw, err := json.Marshal(ids)
	if err == nil {
		err = c.file.Save(raw)
	}
	if err != nil {
		c.view.Failed, c.view.Status = true, "书单保存失败，请检查目录。"
		if errors.Is(err, localfile.ErrConflict) {
			c.view.Status = "书单已在别处修改，请重新打开。"
		}
		return
	}
	c.pins = next
	if c.view.Shelf {
		c.filter()
	}
	c.view.Failed = false
	c.view.Status = "已从本地书单移除"
	if adding {
		c.view.Status = "已加入本地书单"
	}
}

func (c *catalog) closePanels() {
	c.category.Close()
	c.area.Close()
}

func (c *catalog) bind() {
	a := c.app
	a.On("scroll", func(e tn.Event) {
		if c.list.Scroll(e.Value) {
			c.view.List = c.list.View()
		}
	})
	a.On("page", func(e tn.Event) {
		c.closePanels()
		before := c.pages.Page()
		if !c.pages.Action(e.Value) {
			c.view.Failed, c.view.Status = true, fmt.Sprintf("请输入 1 到 %d 之间的页码", c.pages.Pages())
		} else if c.pages.Page() != before {
			c.loadPage()
			return
		} else {
			c.view.Failed, c.view.Status = false, ""
		}
		c.refresh()
	})
	a.On("open", func(e tn.Event) {
		c.closePanels()
		for _, r := range c.view.List.Rows {
			if strconv.Itoa(r.Data.ID) == e.Value {
				c.selected = r.Data.ID
				c.view.Failed, c.view.Status = false, ""
				break
			}
		}
		c.refresh()
	})
	a.On("pin", func(tn.Event) { c.closePanels(); c.pin(); c.refresh() })
	a.On("shelf", func(tn.Event) { c.closePanels(); c.view.Shelf = !c.view.Shelf; c.filter() })
	a.On("query", func(e tn.Event) { c.view.Query = e.Value })
	search := func() { c.closePanels(); c.keyword = c.view.Query; c.filter() }
	a.On("submit", func(e tn.Event) { c.view.Query = e.Value; search() })
	a.On("search", func(tn.Event) { search() })
	a.On("reset", func(tn.Event) {
		c.category.SetSelected("")
		c.area.SetSelected("")
		c.keyword, c.view.Query = "", ""
		c.view.Shelf = false
		c.filter()
	})
	update := func() {
		if c.categoryID != c.category.Selected() || c.areaID != c.area.Selected() {
			c.filter()
		} else {
			c.refresh()
		}
	}
	a.On("category", func(e tn.Event) { c.area.Close(); c.category.Action(e.Value); update() })
	a.On("area", func(e tn.Event) { c.category.Close(); c.area.Action(e.Value); update() })
	a.On("treeToggle", func(e tn.Event) { c.category.Toggle(e.Value); c.refresh() })
	a.On("treeQuery", func(e tn.Event) { c.category.Input(e.Value); c.refresh(); a.Update() })
	a.On("chooseCategory", func(e tn.Event) { c.category.Choose(e.Value); update() })
	a.On("chooseArea", func(e tn.Event) { c.area.Choose(e.Value); update() })
	key := func(cmd string) tn.Handler {
		return func(tn.Event) {
			if c.category.IsOpen() {
				c.category.Action(cmd)
			} else if c.area.IsOpen() {
				c.area.Action(cmd)
			}
			update()
		}
	}
	open := func() bool { return c.category.IsOpen() || c.area.IsOpen() }
	a.On("up", key("up"))
	a.On("down", key("down"))
	a.On("accept", key("submit"))
	a.On("close", key("close"))
	a.OnKeyWhen("up", open, key("up"))
	a.OnKeyWhen("down", open, key("down"))
	a.OnKeyWhen("enter", open, key("submit"))
	a.OnKeyWhen("escape", open, key("close"))
}
