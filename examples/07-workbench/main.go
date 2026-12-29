// Workbench pairs a searchable document tree with a bounded tab strip.
// A tab owns a draft independently of the lifetime of the native editor.
package main

import (
	_ "embed"
	"errors"
	"log"
	"os"
	"path/filepath"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/examples/internal/localfile"
	"github.com/akapril/tailnative/tabs"
	"github.com/akapril/tailnative/treeview"
	"github.com/akapril/tailnative/widgets"
)

//go:embed ui.html
var ui string

type screen struct {
	Tree                                  treeview.View
	Tabs                                  tabs.View
	ID, Title, Path, Query, Body, Message string
	Dirty, Closing, Failed                bool
	Open, Unsaved                         int
}

type workspace struct {
	app    *tn.App
	dir    string
	tree   *treeview.Tree
	strip  *tabs.Tabs
	docs   map[string]document
	drafts map[string]*draft
	v      screen
}

func main() {
	dir := os.Getenv("WORKBENCH_DIR")
	if dir == "" {
		config, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		dir = filepath.Join(config, "TailNative", "Workbench")
	}
	w, err := newWorkspace(dir)
	if err != nil {
		log.Fatal(err)
	}
	if err := w.app.Run(ui, &w.v); err != nil {
		log.Fatal(err)
	}
}

func newWorkspace(dir string) (*workspace, error) {
	lib := component.Library{widgets.TreeView(), widgets.Tabs(), widgets.EmptyState}
	w := &workspace{
		app: tn.New("Workbench", 1120, 752).MinSize(984, 716).TemplateCompiler(lib.Compile),
		dir: dir, docs: make(map[string]document), drafts: make(map[string]*draft),
	}
	var nodes []treeview.Node
	for _, d := range catalog {
		w.docs[d.id] = d
		nodes = append(nodes, treeview.Node{ID: d.id, Parent: d.parent, Label: d.title})
	}
	var err error
	if w.tree, err = treeview.New(nodes, 10); err != nil {
		return nil, err
	}
	if w.strip, err = tabs.New(nil, 4); err != nil {
		return nil, err
	}
	w.tree.Toggle("project")
	w.tree.Toggle("design")
	w.tree.Toggle("research")
	w.bind()
	for _, id := range []string{"brief", "plan", "notes"} {
		if !w.open(id) {
			break
		}
	}
	if w.strip.Activate("brief") {
		w.syncActive()
	}
	w.refresh()
	return w, nil
}

func (w *workspace) refresh() {
	v := &w.v
	v.Tree, v.Tabs = w.tree.View(), w.strip.View()
	v.Open, v.Unsaved = len(w.drafts), 0
	for _, d := range w.drafts {
		if d.saved != d.body {
			v.Unsaved++
		}
	}
	v.ID = w.strip.Active()
	v.Title, v.Path, v.Body, v.Dirty = "", "", "", false
	if d := w.drafts[v.ID]; d != nil {
		v.Title, v.Body, v.Dirty = w.docs[v.ID].title, d.body, d.saved != d.body
		v.Path = v.ID + ".md"
		for p := w.docs[v.ID].parent; p != ""; p = w.docs[p].parent {
			v.Path = w.docs[p].title + "   /   " + v.Path
		}
	}
}

func (w *workspace) resetNotice() {
	w.v.Message, w.v.Failed, w.v.Closing = "", false, false
}

func (w *workspace) syncActive() {
	if !w.tree.Select(w.strip.Active()) {
		w.v.Query = ""
		w.tree.Filter("")
		w.tree.Select(w.strip.Active())
	}
	w.refresh()
}

func (w *workspace) open(id string) bool {
	doc, ok := w.docs[id]
	if !ok {
		return false
	}
	w.resetNotice()
	if !w.strip.Activate(id) {
		draft, err := doc.load(w.dir)
		if err != nil {
			w.v.Failed, w.v.Message = true, "无法打开 "+doc.title+" · "+err.Error()
			return false
		}
		if err := w.strip.Open(tabs.Tab{ID: id, Label: doc.title, Closable: true}); err != nil {
			w.v.Failed, w.v.Message = true, err.Error()
			return false
		}
		w.drafts[id] = draft
	}
	w.syncActive()
	return true
}

func (w *workspace) edit(e tn.Event) {
	id := w.strip.Active()
	d := w.drafts[id]
	if d == nil {
		return
	}
	d.body = e.Value
	w.v.Body = e.Value
	dirty := d.saved != d.body
	if dirty == w.v.Dirty && w.v.Message == "" && !w.v.Closing {
		return
	}
	w.resetNotice()
	w.strip.SetDirty(id, dirty)
	w.refresh()
	w.app.Update()
}

func (w *workspace) save() bool {
	id := w.strip.Active()
	d := w.drafts[id]
	if d == nil {
		return false
	}
	if err := d.file.Save([]byte(d.body)); err != nil {
		w.v.Failed = true
		w.v.Message = "保存失败，草稿已保留 · " + err.Error()
		if errors.Is(err, localfile.ErrConflict) {
			w.v.Message = "文件冲突，草稿已保留。复制正文后关闭再重开，读取磁盘上的版本。"
		}
		return false
	}
	d.saved = d.body
	w.resetNotice()
	w.v.Message = "已保存到本地 · " + id + ".md"
	w.strip.SetDirty(id, false)
	w.refresh()
	return true
}

func (w *workspace) close(id string) {
	d := w.drafts[id]
	if d == nil {
		return
	}
	w.resetNotice()
	if !w.strip.Close(id) {
		if d.saved != d.body && w.strip.Activate(id) {
			w.v.Closing = true
			w.syncActive()
		}
		return
	}
	delete(w.drafts, id)
	w.syncActive()
}

func (w *workspace) moveTab(delta int) {
	if w.strip.Move(delta) {
		w.resetNotice()
		w.syncActive()
	}
}

func (w *workspace) moveTree(delta int) {
	old, page := w.tree.Selected(), w.tree.Page()
	if w.tree.Move(delta) && !w.open(w.tree.Selected()) {
		w.tree.Select(old)
		w.tree.GoTo(page)
	}
}

func (w *workspace) filter(query string) {
	w.v.Query = query
	w.tree.Filter(query)
	w.refresh()
	w.app.Update()
}

func (w *workspace) bind() {
	a, t := w.app, w.tree
	a.On("query", func(e tn.Event) { w.filter(e.Value) })
	a.On("clear", func(tn.Event) { w.filter("") })
	a.On("toggle", func(e tn.Event) { t.Toggle(e.Value); w.refresh() })
	a.On("expand", func(tn.Event) { t.ExpandAll(); w.refresh() })
	a.On("collapse", func(tn.Event) { t.CollapseAll(); w.refresh() })
	a.On("back", func(tn.Event) { t.GoTo(t.Page() - 1); w.refresh() })
	a.On("more", func(tn.Event) { t.GoTo(t.Page() + 1); w.refresh() })
	a.On("open", func(e tn.Event) { w.open(e.Value) })
	a.On("reveal", func(tn.Event) { w.v.Query = ""; t.Filter(""); w.syncActive() })
	a.On("left", func(tn.Event) { w.moveTab(-1) })
	a.On("right", func(tn.Event) { w.moveTab(1) })
	a.On("close", func(e tn.Event) { w.close(e.Value) })
	a.On("edit", w.edit)
	a.On("copy", func(tn.Event) {
		a.CopyText(w.v.Body)
		if !w.v.Failed {
			w.v.Message = "已复制正文"
		}
	})
	a.On("save", func(tn.Event) { w.save() })
	a.On("cancel", func(tn.Event) { w.resetNotice() })
	a.On("discard", func(tn.Event) {
		if w.v.Closing {
			w.strip.SetDirty(w.v.ID, false)
			w.close(w.v.ID)
		}
	})
	a.On("saveClose", func(tn.Event) {
		if w.v.Closing && w.save() {
			w.close(w.v.ID)
		}
	})
	a.OnKey("j", func(tn.Event) { w.moveTree(1) })
	a.OnKey("k", func(tn.Event) { w.moveTree(-1) })
	a.OnKey("h", func(tn.Event) { w.moveTab(-1) })
	a.OnKey("l", func(tn.Event) { w.moveTab(1) })
}
