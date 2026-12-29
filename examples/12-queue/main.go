// Queue is a local conference schedule editor.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/commandpalette"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/dragdrop"
	"github.com/akapril/tailnative/examples/internal/localfile"
	"github.com/akapril/tailnative/shortcut"
	"github.com/akapril/tailnative/sortablelist"
	"github.com/akapril/tailnative/widgets"
)

//go:embed ui.html
var ui string

type talk struct {
	ID, Title, Kind string
	Minutes         int
}

var catalog = []talk{
	{"intro", "开场与欢迎", "开场", 10},
	{"design", "设计系统的下一步", "主题演讲", 25},
	{"coffee", "咖啡与自由交流", "休息", 15},
	{"panel", "小团队如何做出好产品", "圆桌对谈", 35},
	{"demo", "原生应用现场演示", "演示", 20},
	{"questions", "观众提问与答疑", "互动", 15},
}
var initial = []string{"intro", "design", "coffee", "panel"}

type view struct {
	List                                                    sortablelist.View
	Palette                                                 commandpalette.View
	Waiting                                                 []talk
	Count, Total                                            int
	End, Hint, Selected, Message                            string
	AppendHover, WaitingHover, Clean, NoUndo, Failed, Empty bool
}

type queue struct {
	app     *tn.App
	file    *localfile.File
	saved   []string
	history [][]string
	list    *sortablelist.List
	pal     *commandpalette.Palette
	keys    *shortcut.Manager
	drag    dragdrop.State
	v       view
}

func main() {
	path := os.Getenv("QUEUE_FILE")
	if path == "" {
		base, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		path = filepath.Join(base, "TailNative", "Queue", "schedule.json")
	}
	q, err := newQueue(path)
	if err != nil {
		log.Fatal(err)
	}
	if err = q.app.Run(ui, &q.v); err != nil {
		log.Fatal(err)
	}
}

func lookup(id string) (talk, bool) {
	for _, t := range catalog {
		if t.ID == id {
			return t, true
		}
	}
	return talk{}, false
}

func newQueue(path string) (*queue, error) {
	f, data, err := localfile.Read(path)
	if err != nil {
		return nil, err
	}
	q := &queue{file: f, saved: slices.Clone(initial)}
	if data != nil {
		if err = json.Unmarshal(data, &q.saved); err != nil || q.saved == nil {
			return nil, errors.New("queue: invalid schedule")
		}
	}
	q.list, _ = sortablelist.New(nil)
	if !q.replace(q.saved) {
		return nil, errors.New("queue: unknown or duplicate session")
	}
	q.pal, err = commandpalette.New(nil, 6)
	if err != nil {
		return nil, err
	}
	lib := component.Library{widgets.SortableList(), widgets.DragHandle(), widgets.DropTarget(), widgets.CommandPalette()}
	q.app = tn.New("Queue", 1090, 732).MinSize(1020, 720).TemplateCompiler(lib.Compile)
	var bindings []shortcut.Binding
	for _, b := range []struct{ id, key string }{{"open", "Mod+K"}, {"save", "Mod+S"}, {"undo", "Mod+Z"}, {"up", "Mod+Up"}, {"down", "Mod+Down"}, {"remove", "Mod+Shift+R"}} {
		bindings = append(bindings, shortcut.Binding{ID: b.id, Key: b.key, Scope: "board", Enabled: func() bool { return q.allowed(b.id) }})
	}
	for _, id := range []string{"escape", "up", "down", "enter"} {
		bindings = append(bindings, shortcut.Binding{ID: id, Key: id, Scope: "palette"})
	}
	q.keys, err = shortcut.New(bindings)
	if err != nil {
		return nil, err
	}
	if err = q.keys.Bind(q.app, func(id string) {
		if q.pal.IsOpen() {
			q.paletteKey(id)
		} else {
			q.run(id)
		}
	}); err != nil {
		return nil, err
	}
	q.drag.Accept = func(p dragdrop.Pair) bool {
		if _, ok := lookup(p.Source); !ok {
			return false
		}
		inside := slices.Contains(q.order(), p.Source)
		switch p.Target {
		case "agenda":
			return !inside
		case "waiting":
			return inside
		default:
			return q.list.CanMove(p.Source, p.Target)
		}
	}
	q.bind()
	q.refresh()
	return q, nil
}

func (q *queue) order() []string {
	rows := q.list.Items()
	ids := make([]string, len(rows))
	for i, r := range rows {
		ids[i] = r.ID
	}
	return ids
}

func clock(minutes int) string { return fmt.Sprintf("%02d:%02d", minutes/60, minutes%60) }

func (q *queue) replace(ids []string) bool {
	rows := make([]sortablelist.Item, 0, len(ids))
	start := 9 * 60
	for _, id := range ids {
		t, ok := lookup(id)
		if !ok {
			return false
		}
		info := struct {
			Time, Kind string
			Minutes    int
		}{clock(start), t.Kind, t.Minutes}
		rows = append(rows, sortablelist.Item{ID: id, Label: t.Title, Data: info})
		start += t.Minutes
	}
	return q.list.SetItems(rows) == nil
}

func (q *queue) refresh() {
	v := &q.v
	v.List = q.list.View()
	v.Palette = q.pal.View()
	v.Waiting = nil
	v.Total = 0
	ids := q.order()
	for _, t := range catalog {
		if slices.Contains(ids, t.ID) {
			v.Total += t.Minutes
		} else {
			v.Waiting = append(v.Waiting, t)
		}
	}
	v.Count = len(ids)
	v.Empty = len(ids) == 0
	v.End = clock(540 + v.Total)
	v.Clean = slices.Equal(q.saved, ids)
	v.NoUndo = len(q.history) == 0
	t, _ := lookup(q.list.Selected())
	v.Selected = t.Title
	v.AppendHover = q.drag.Over().Target == "agenda"
	v.WaitingHover = q.drag.Over().Target == "waiting"
	q.keys.SetScope("board")
	v.Hint = q.keys.Label("open")
	if q.pal.IsOpen() {
		q.keys.SetScope("palette")
	}
}

func (q *queue) allowed(id string) bool {
	order := q.order()
	i := slices.Index(order, q.list.Selected())
	switch id {
	case "open":
		return true
	case "save":
		return !slices.Equal(q.saved, order)
	case "undo":
		return len(q.history) > 0
	case "up":
		return i > 0
	case "down":
		return i >= 0 && i+1 < len(order)
	case "remove":
		return i >= 0
	case "reset":
		return !slices.Equal(order, initial)
	}
	_, ok := lookup(id)
	return ok && !slices.Contains(order, id)
}

func (q *queue) open() {
	cmds := []commandpalette.Command{
		{ID: "up", Label: "上移选中议程", Keywords: "up move earlier"},
		{ID: "down", Label: "下移选中议程", Keywords: "down move later"},
		{ID: "remove", Label: "移回候场区", Keywords: "remove"},
		{ID: "undo", Label: "撤销上一步", Keywords: "undo"},
		{ID: "save", Label: "保存排程", Keywords: "save"},
		{ID: "reset", Label: "恢复初始议程", Keywords: "reset"},
	}
	for _, t := range q.v.Waiting {
		cmds = append(cmds, commandpalette.Command{ID: t.ID, Label: "加入 · " + t.Title, Keywords: t.Kind + " " + t.ID})
	}
	for i, c := range cmds {
		cmds[i].Disabled = !q.allowed(c.ID)
		cmds[i].Shortcut = q.keys.Label(c.ID)
	}
	// Keep unavailable actions searchable while giving the first page
	// to commands that can run in the current schedule.
	slices.SortStableFunc(cmds, func(a, b commandpalette.Command) int {
		if a.Disabled == b.Disabled {
			return 0
		}
		if a.Disabled {
			return 1
		}
		return -1
	})
	if err := q.pal.SetCommands(cmds); err != nil {
		q.v.Message = err.Error()
		q.v.Failed = true
		return
	}
	q.pal.Open()
}

func (q *queue) commit(before []string) {
	after := q.order()
	if slices.Equal(before, after) {
		return
	}
	q.history = append(q.history, before)
	if len(q.history) > 32 {
		q.history = q.history[1:]
	}
	q.replace(after)
	q.v.Message, q.v.Failed = "时间已重新计算，记得保存。", false
}

func (q *queue) save() {
	ids := q.order()
	data, err := json.Marshal(ids)
	if err == nil {
		err = q.file.Save(data)
	}
	if err != nil {
		q.v.Failed = true
		q.v.Message = "保存失败，请检查目录。"
		if errors.Is(err, localfile.ErrConflict) {
			q.v.Message = "排程文件已在别处修改，未覆盖。请记录调整后重新打开。"
		}
		return
	}
	q.saved = ids
	q.v.Message = "排程已保存到本机"
}

func (q *queue) run(id string) {
	defer q.refresh()
	if !q.allowed(id) {
		return
	}
	before := q.order()
	q.v.Message, q.v.Failed = "", false
	switch id {
	case "open":
		q.open()
		return
	case "undo":
		last := len(q.history) - 1
		q.replace(q.history[last])
		q.history = q.history[:last]
		q.v.Message = "已撤销上一步"
		return
	case "save":
		q.save()
		return
	case "up":
		q.list.Step(q.list.Selected(), -1)
	case "down":
		q.list.Step(q.list.Selected(), 1)
	case "remove":
		i := slices.Index(before, q.list.Selected())
		q.replace(slices.Delete(slices.Clone(before), i, i+1))
	case "reset":
		q.replace(initial)
	default:
		q.replace(append(slices.Clone(before), id))
		q.list.Select(id)
	}
	q.commit(before)
}

func (q *queue) choose(id string) {
	if q.pal.Choose(id) {
		q.run(id)
	}
}

func (q *queue) paletteKey(key string) {
	switch key {
	case "enter":
		q.choose(q.pal.Current())
		return
	case "escape":
		q.pal.Close()
	default:
		q.pal.Action(key)
	}
	q.refresh()
}

func (q *queue) bind() {
	a := q.app
	a.On("run", func(e tn.Event) { q.run(e.Value) })
	a.On("select", func(e tn.Event) { q.list.Select(e.Value); q.refresh() })
	a.On("up", func(e tn.Event) {
		if q.list.Select(e.Value) {
			q.run("up")
		}
	})
	a.On("down", func(e tn.Event) {
		if q.list.Select(e.Value) {
			q.run("down")
		}
	})
	a.On("hover", func(e tn.Event) { q.drag.Hover(e.Value); q.list.Hover(e.Value); q.refresh() })
	a.On("drop", func(e tn.Event) {
		p, ok := q.drag.Drop(e.Value)
		q.list.Hover("")
		if !ok {
			q.refresh()
			return
		}
		switch p.Target {
		case "agenda":
			q.run(p.Source)
		case "waiting":
			q.list.Select(p.Source)
			q.run("remove")
		default:
			before := q.order()
			if q.list.Drop(e.Value) {
				q.commit(before)
			}
			q.refresh()
		}
	})
	a.On("search", func(e tn.Event) { q.pal.Input(e.Value); q.refresh(); a.Update() })
	a.On("choose", func(e tn.Event) { q.choose(e.Value) })
	a.On("act", func(e tn.Event) { q.paletteKey(e.Value) })
	a.On("prevCmd", func(tn.Event) { q.paletteKey("up") })
	a.On("nextCmd", func(tn.Event) { q.paletteKey("down") })
	a.On("submit", func(tn.Event) { q.paletteKey("enter") })
	a.On("escape", func(tn.Event) { q.paletteKey("escape") })
}
