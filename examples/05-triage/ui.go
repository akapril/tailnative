package main

import (
	_ "embed"
	"errors"
	"fmt"
	"os"
	"slices"
	"strconv"
	"strings"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/examples/05-triage/internal/localfile"
	"github.com/akapril/tailnative/widgets"
)

//go:embed ui.html
var ui string

const pageSize = 7

type row struct {
	ID                                                  int
	Title, Priority, PriorityStyle, Status, StatusStyle string
	Active, Marked                                      bool
}

type difference struct {
	Label         string
	Before, After Item
}

type screen struct {
	Demo, CanUndo, CanRedo, Failed, Dirty, HasPrev, HasNext, AllMarked bool
	Message, Query, Filter, Sort, Status, Priority                     string
	Total, Inbox, Doing, Done, Count, Page, Pages, Marked, Revision    int
	Percent                                                            float64
	Rows                                                               []row
	Draft                                                              Item
	Review, Before, After, Summary                                     string
	Index, Changes                                                     int
	HasEarlier, HasLater                                               bool
	Batch                                                              int
}

type workspace struct {
	app      *tn.App
	path     string
	s        *session
	v        screen
	marked   map[int]bool
	original Item
	pending  []command
	changes  []difference
	reveal   bool
	query    string
}

func launch(path string, demo bool) error {
	w, err := newWorkspace(path, demo)
	if err != nil {
		return err
	}
	return w.app.Run(ui, &w.v)
}

func newWorkspace(path string, demo bool) (*workspace, error) {
	w := &workspace{app: tn.New("Triage", 1120, 748).MinSize(990, 716), path: path}
	lib := component.Library{widgets.Badge, widgets.Field, widgets.Search, widgets.Pager, widgets.EmptyState}
	w.app.TemplateCompiler(lib.Compile)
	w.v.Demo = demo
	if err := w.load(); err != nil {
		return nil, err
	}
	w.bind()
	return w, nil
}

func (w *workspace) load() error {
	b := Board{NextID: 1, Items: []Item{}}
	var save func(Board) error
	if w.v.Demo {
		var err error
		b, err = newSession(b, nil).Preview(sample()...)
		if err != nil {
			return err
		}
	} else {
		var err error
		b, save, err = openBoard(w.path)
		if err != nil {
			return err
		}
	}
	w.s = newSession(b, save)
	w.resetList()
	w.v.Sort = "最近添加"
	w.follow(0)
	w.refresh()
	return nil
}

func (w *workspace) resetList() {
	w.v.Page = 1
	w.query, w.v.Query, w.v.Filter = "", "", ""
	w.marked = map[int]bool{}
}

func (w *workspace) selectItem(i Item) {
	w.original, w.v.Draft = i, i
	w.v.Dirty = false
	w.v.Status, w.v.Priority = statuses[i.Status], priorities[i.Priority]
	w.v.Revision++
}

func (w *workspace) follow(id int) {
	w.reveal = true
	b := w.s.Snapshot()
	if i, found := b.get(id); found {
		w.selectItem(i)
	} else if len(b.Items) > 0 {
		w.selectItem(b.Items[len(b.Items)-1])
	} else {
		w.selectItem(Item{Status: "inbox", Priority: "normal"})
	}
}

var statusStyle = map[string]string{
	"inbox": "bg-slate-100 text-slate-600 dark:bg-slate-700 dark:text-slate-200",
	"doing": "bg-indigo-50 text-indigo-700 dark:bg-indigo-950 dark:text-indigo-100",
	"done":  "bg-emerald-50 text-emerald-700 dark:bg-emerald-950 dark:text-emerald-100",
}
var priorityStyle = map[string]string{
	"high":   "text-rose-600 dark:text-rose-400",
	"normal": "text-amber-700 dark:text-amber-400",
	"low":    "text-slate-500 dark:text-slate-300",
}

func (w *workspace) refresh() {
	v := &w.v
	b := w.s.Snapshot()
	v.CanUndo, v.CanRedo = w.s.CanUndo(), w.s.CanRedo()
	v.Total, v.Inbox, v.Doing, v.Done = len(b.Items), 0, 0, 0
	var items []Item
	for k := len(b.Items) - 1; k >= 0; k-- {
		i := b.Items[k]
		switch i.Status {
		case "inbox":
			v.Inbox++
		case "doing":
			v.Doing++
		case "done":
			v.Done++
		}
		if v.Filter != "" && v.Filter != i.Status {
			continue
		}
		if w.query != "" && !strings.Contains(strings.ToLower(i.Title+" "+i.Notes), w.query) {
			continue
		}
		items = append(items, i)
	}
	v.Percent = float64(v.Done) * 100 / float64(max(v.Total, 1))
	if v.Sort == "优先级" {
		rank := map[string]int{"high": 0, "normal": 1, "low": 2}
		slices.SortStableFunc(items, func(a, b Item) int { return rank[a.Priority] - rank[b.Priority] })
	}
	v.Count = len(items)
	v.Pages = max(1, (v.Count+pageSize-1)/pageSize)
	if w.reveal {
		for k, i := range items {
			if i.ID == v.Draft.ID {
				v.Page = 1 + k/pageSize
				break
			}
		}
		w.reveal = false
	}
	v.Page = max(1, min(v.Page, v.Pages))
	v.HasNext, v.HasPrev = v.Page < v.Pages, v.Page > 1
	v.Marked = len(w.marked)
	v.AllMarked = v.Count != 0
	v.Rows = nil
	for _, i := range items[(v.Page-1)*pageSize : min(v.Page*pageSize, v.Count)] {
		v.Rows = append(v.Rows, row{ID: i.ID, Title: i.Title, Status: statuses[i.Status], Priority: priorities[i.Priority], StatusStyle: statusStyle[i.Status], PriorityStyle: priorityStyle[i.Priority], Active: v.Draft.ID == i.ID, Marked: w.marked[i.ID]})
		v.AllMarked = v.AllMarked && w.marked[i.ID]
	}
}

func (w *workspace) notice(msg string, err error) {
	w.v.Failed = err != nil
	switch {
	case errors.Is(err, localfile.ErrConflict):
		w.v.Message = "文件已在别处修改。未覆盖原文件，请先复制草稿，再重新加载。"
	case err != nil:
		w.v.Message = err.Error()
	default:
		w.v.Message = msg
	}
}

func (w *workspace) discard() bool {
	return !w.v.Dirty || w.app.Confirm("放弃未保存的修改？", "当前草稿尚未保存。继续将放弃这些修改。")
}

func (w *workspace) commit(calls []command, id int) {
	if err := w.s.Execute(calls...); err != nil {
		w.notice("", err)
		return
	}
	w.clearReview()
	w.resetList()
	w.follow(id)
	w.refresh()
	w.notice(fmt.Sprintf("已应用 %d 项操作，可撤销", len(calls)), nil)
}

func (w *workspace) save() {
	i := w.v.Draft
	i.Title = strings.TrimSpace(i.Title)
	if i == w.original && i.ID != 0 {
		w.selectItem(i)
		w.notice("内容没有变化", nil)
		return
	}
	name, id := "edit", i.ID
	if id == 0 {
		name, id = "add", w.s.Snapshot().NextID
	}
	w.commit([]command{{Name: name, Args: i}}, id)
}

func (w *workspace) history(undo bool) {
	if w.v.Batch != 0 || !w.discard() {
		return
	}
	op, label := w.s.Redo, "已重做"
	if undo {
		op, label = w.s.Undo, "已撤销"
	}
	err := op()
	if err == nil {
		w.resetList()
		w.follow(w.v.Draft.ID)
		w.refresh()
	}
	w.notice(label, err)
}

// Review the exact net changes before applying the batch. A separate
// file writer still has to pass the current-version check during Save.
func (w *workspace) review(calls []command) {
	if len(calls) == 0 {
		w.notice("没有需要更新的任务", nil)
		return
	}
	next, err := w.s.Preview(calls...)
	if err != nil {
		w.notice("", err)
		return
	}
	before := w.s.Snapshot()
	byID := make(map[int]Item, len(next.Items))
	for _, i := range next.Items {
		byID[i.ID] = i
	}
	added, edited, removed := 0, 0, 0
	var changes []difference
	for _, i := range before.Items {
		if n, found := byID[i.ID]; !found {
			changes = append(changes, difference{Label: "删除", Before: i})
			removed++
		} else if n != i {
			changes = append(changes, difference{Label: "修改", Before: i, After: n})
			edited++
		}
	}
	for _, i := range next.Items {
		if i.ID >= before.NextID {
			changes = append(changes, difference{Label: "新增", After: i})
			added++
		}
	}
	if len(changes) == 0 {
		w.notice("操作没有改变任务", nil)
		return
	}
	w.pending, w.changes = calls, changes
	w.v.Batch, w.v.Changes = len(calls), len(changes)
	w.v.Summary = fmt.Sprintf("新增 %d   ·   修改 %d   ·   删除 %d", added, edited, removed)
	w.showChange(1)
	w.notice("预览中，尚未写入。确认后可以整批撤销。", nil)
}

func (w *workspace) showChange(index int) {
	if index < 1 || index > len(w.changes) {
		return
	}
	v, d := &w.v, w.changes[index-1]
	v.Index, v.HasEarlier, v.HasLater = index, index > 1, index < len(w.changes)
	v.Review = fmt.Sprintf("%s任务  #%d", d.Label, max(d.Before.ID, d.After.ID))
	v.Before, v.After = describe(d.Before), describe(d.After)
	if d.Before.ID == 0 {
		v.Before = "尚未创建"
	}
	if d.After.ID == 0 {
		v.After = "此任务将被删除"
	}
}

func describe(i Item) string {
	return fmt.Sprintf("%s   ·   %s优先级\n\n%s\n\n%s", statuses[i.Status], priorities[i.Priority], i.Title, i.Notes)
}

func (w *workspace) clearReview() {
	w.pending, w.changes = nil, nil
	w.v.Batch, w.v.Changes, w.v.Index = 0, 0, 0
	w.v.Before, w.v.After, w.v.Review, w.v.Summary = "", "", "", ""
}

func (w *workspace) importPlan() {
	path := w.app.PickFile("选择 JSON 操作文件")
	if path == "" {
		return
	}
	f, err := os.Open(path)
	if err != nil {
		w.notice("", err)
		return
	}
	defer f.Close()
	calls, err := readPlan(f)
	if err != nil {
		w.notice("", err)
		return
	}
	w.review(calls)
}

func (w *workspace) mark(id int, set bool) {
	if set {
		w.marked[id] = true
	} else {
		delete(w.marked, id)
	}
}

func (w *workspace) bind() {
	a, v := w.app, &w.v
	a.On("new", func(tn.Event) {
		if !w.discard() {
			return
		}
		w.selectItem(Item{Status: "inbox", Priority: "normal"})
		w.refresh()
		w.notice("填写标题后保存任务", nil)
	})
	a.On("open", func(e tn.Event) {
		id, _ := strconv.Atoi(e.Value)
		if v.Draft.ID == id || !w.discard() {
			return
		}
		w.follow(id)
		w.refresh()
		w.notice("", nil)
	})
	changed := func() {
		if dirty := v.Draft != w.original; dirty != v.Dirty {
			v.Dirty = dirty
			a.Update()
		}
	}
	a.On("title", func(e tn.Event) { v.Draft.Title = e.Value; changed() })
	a.On("notes", func(e tn.Event) { v.Draft.Notes = e.Value; changed() })
	a.On("status", func(e tn.Event) {
		for code, label := range statuses {
			if e.Value == label {
				v.Status, v.Draft.Status = label, code
				changed()
			}
		}
	})
	a.On("priority", func(e tn.Event) {
		for code, label := range priorities {
			if e.Value == label {
				v.Priority, v.Draft.Priority = label, code
				changed()
			}
		}
	})
	a.On("save", func(tn.Event) { w.save() })
	a.On("remove", func(tn.Event) {
		w.review([]command{{Name: "remove", Args: Item{ID: v.Draft.ID}}})
	})
	a.On("undo", func(tn.Event) { w.history(true) })
	a.On("redo", func(tn.Event) { w.history(false) })
	a.On("filter", func(e tn.Event) {
		v.Filter, v.Page = e.Value, 1
		clear(w.marked)
		w.refresh()
	})
	a.On("query", func(e tn.Event) { v.Query = e.Value })
	a.On("search", func(tn.Event) {
		w.query = strings.ToLower(strings.TrimSpace(v.Query))
		v.Page = 1
		clear(w.marked)
		w.refresh()
	})
	a.On("clear", func(tn.Event) { w.resetList(); w.refresh() })
	a.On("sort", func(e tn.Event) { v.Sort, v.Page = e.Value, 1; w.refresh() })
	a.On("prev", func(tn.Event) { v.Page--; w.refresh() })
	a.On("next", func(tn.Event) { v.Page++; w.refresh() })
	a.On("mark", func(e tn.Event) {
		id, _ := strconv.Atoi(e.Value)
		w.mark(id, !w.marked[id])
		w.refresh()
	})
	a.On("page", func(tn.Event) {
		for _, r := range v.Rows {
			w.mark(r.ID, !v.AllMarked)
		}
		w.refresh()
	})
	a.On("finish", func(tn.Event) {
		var calls []command
		for _, i := range w.s.Snapshot().Items {
			if w.marked[i.ID] && i.Status != "done" {
				calls = append(calls, command{Name: "move", Args: Item{ID: i.ID, Status: "done"}})
			}
		}
		w.review(calls)
	})
	a.On("earlier", func(tn.Event) { w.showChange(v.Index - 1) })
	a.On("later", func(tn.Event) { w.showChange(v.Index + 1) })
	a.On("copy", func(tn.Event) {
		a.CopyText(describe(v.Draft))
		w.notice("已复制草稿。重新加载前请先将草稿粘贴到安全位置。", nil)
	})
	a.On("plan", func(tn.Event) { w.importPlan() })
	a.On("samples", func(tn.Event) { w.review(sample()) })
	a.On("cancel", func(tn.Event) {
		w.clearReview()
		w.notice("已取消，任务未变更", nil)
	})
	a.On("apply", func(tn.Event) {
		if len(w.pending) > 0 && w.discard() {
			w.commit(w.pending, v.Draft.ID)
		}
	})
	a.On("reload", func(tn.Event) {
		if w.discard() && a.Confirm("重新加载工作台？", "将重读本地文件并清空本次撤销历史。") {
			w.notice("已重新加载", w.load())
		}
	})
	a.Menu("任务", tn.MenuItem{Title: "撤销", OnClick: func() {
		if w.s.CanUndo() {
			w.history(true)
		}
	}}, tn.MenuItem{Title: "重做", OnClick: func() {
		if w.s.CanRedo() {
			w.history(false)
		}
	}})
}
