// Proof edits a set of local magazine covers. Layout and drafts are saved together.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"log"
	"maps"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/examples/internal/localfile"
	"github.com/akapril/tailnative/sidebar"
	"github.com/akapril/tailnative/splitpane"
	"github.com/akapril/tailnative/toolbar"
	"github.com/akapril/tailnative/treeview"
	"github.com/akapril/tailnative/widgets"
)

//go:embed ui.html
var ui string

const initialWidth = 386

type document struct {
	Title   string `json:"title"`
	Caption string `json:"caption"`
	Byline  string `json:"byline"`
}

type page struct {
	id, parent, label, number string
	sample                    document
}

var pages = []page{
	{"sea", "", "蓝色海岸", "01", document{"蓝色海岸", "沿着海岸线，记录潮间带的生活。", "海岸编辑部"}},
	{"tide", "sea", "潮汐档案", "02", document{"潮汐档案", "潮水退去后，岩缝里的小小世界才刚刚苏醒。", "林  澄"}},
	{"light", "sea", "灯塔手记", "03", document{"灯塔手记", "在岛屿的尽头，和一束光相遇。", "陆  遥"}},
	{"port", "sea", "渔港清晨", "04", document{"渔港清晨", "船只靠岸的声音，是港口一天的序曲。", "陈小禾"}},
	{"land", "", "山野来信", "05", document{"山野来信", "从林线出发，向山谷深处走去。", "山野编辑部"}},
	{"wood", "land", "森林散步", "06", document{"森林散步", "夏日的林荫下，鸟鸣一路相随。", "周  朔"}},
	{"peak", "land", "雪山以北", "07", document{"雪山以北", "穿过最后一片松林，雪峰出现在云海之上。", "沈  言"}},
	{"city", "", "街巷漫游", "08", document{"街巷漫游", "一本关于城市角落的步行指南。", "城市编辑部"}},
	{"map", "city", "旧城地图", "09", document{"旧城地图", "消失的小巷，仍然留在旧地图的褶皱里。", "顾  青"}},
}

type project struct {
	Drafts    map[string]document `json:"drafts"`
	Width     int                 `json:"width"`
	Collapsed bool                `json:"collapsed"`
	Selected  string              `json:"selected"`
}

type screen struct {
	Nav                                             sidebar.View
	Toolbar                                         toolbar.View
	Split                                           splitpane.View
	Doc                                             document
	Number, Status, Warning, Title, Caption, Byline string
	Changed, Length                                 int
	LayoutChanged, SideBySide, Failed, Green, City  bool
}

type studio struct {
	app    *tn.App
	nav    *sidebar.Model
	bar    *toolbar.Bar
	split  *splitpane.Pane
	file   *localfile.File
	drafts map[string]document
	saved  project
	v      screen
}

func main() {
	path := os.Getenv("PROOF_FILE")
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		path = filepath.Join(dir, "TailNative", "Proof", "covers.json")
	}
	p, err := newStudio(path)
	if err != nil {
		log.Fatal(err)
	}
	if err := p.app.Run(ui, &p.v); err != nil {
		log.Fatal(err)
	}
}

func validate(d document) string {
	for _, f := range []struct {
		text, name string
		limit      int
	}{{d.Title, "标题", 12}, {d.Caption, "引言", 42}, {d.Byline, "署名", 14}} {
		if strings.TrimSpace(f.text) == "" {
			return f.name + "不能为空"
		}
		if strings.IndexFunc(f.text, func(r rune) bool { return r < 32 || r == 0xfffe || r == 0xffff }) >= 0 {
			return f.name + "只能使用单行文字"
		}
		if utf8.RuneCountInString(f.text) > f.limit {
			return f.name + "最多 " + strconv.Itoa(f.limit) + " 个字"
		}
	}
	return ""
}

func newStudio(path string) (*studio, error) {
	f, raw, err := localfile.Read(path)
	if err != nil {
		return nil, err
	}
	state := project{Drafts: map[string]document{}, Selected: "tide", Width: initialWidth}
	var nodes []treeview.Node
	captions := map[string]string{}
	for _, d := range pages {
		nodes = append(nodes, treeview.Node{ID: d.id, Parent: d.parent, Label: d.label})
		captions[d.id] = d.number
		state.Drafts[d.id] = d.sample
	}
	if raw != nil {
		state = project{}
		if err := json.Unmarshal(raw, &state); err != nil {
			return nil, err
		}
		if len(state.Drafts) != len(pages) || state.Selected == "" {
			return nil, errors.New("proof: incomplete project")
		}
		for _, d := range pages {
			if validate(state.Drafts[d.id]) != "" {
				return nil, errors.New("proof: invalid draft " + d.id)
			}
		}
	}
	p := &studio{saved: state, drafts: maps.Clone(state.Drafts), file: f}
	p.nav, err = sidebar.New(nodes, state.Selected)
	if err != nil {
		return nil, err
	}
	if err = p.nav.SetShortcuts(captions); err != nil {
		return nil, err
	}
	if state.Collapsed {
		p.nav.Toggle()
	}
	p.split, err = splitpane.New(splitpane.Config{Initial: initialWidth, Min: 310, Max: 540, MinSecond: 380})
	if err != nil {
		return nil, err
	}
	if state.Width < 310 || state.Width > 540 {
		return nil, errors.New("proof: invalid pane width")
	}
	p.split.Action(strconv.Itoa(state.Width))
	p.bar, err = toolbar.New([]toolbar.Action{
		{ID: "write", Label: "编辑", Group: "mode"},
		{ID: "split", Label: "分栏", Group: "mode", Active: true},
		{ID: "preview", Label: "预览", Group: "mode"},
		{ID: "save", Label: "保存全部"},
	})
	if err != nil {
		return nil, err
	}
	lib := component.Library{widgets.AppShell(), widgets.Sidebar(), widgets.SplitPane(), widgets.Breadcrumb(), widgets.Toolbar()}
	p.app = tn.New("Proof", 1152, 756).MinSize(1050, 704).TemplateCompiler(lib.Compile)
	p.bind()
	p.refresh()
	return p, nil
}

func short(s string, limit int) string {
	for i := range s {
		if limit == 0 {
			return s[:i] + "…"
		}
		limit--
	}
	return s
}

func (p *studio) refresh() {
	v := &p.v
	v.Nav = p.nav.View()
	v.Split = p.split.View()
	v.SideBySide = p.bar.Active("split")
	v.Doc = p.drafts[v.Nav.Selected]
	v.Length = utf8.RuneCountInString(v.Doc.Title)
	v.Title, v.Caption, v.Byline = short(v.Doc.Title, 12), short(v.Doc.Caption, 42), short(v.Doc.Byline, 14)
	v.Changed = 0
	v.Warning = validate(v.Doc)
	for _, d := range pages {
		if d.id == v.Nav.Selected {
			v.Number = d.number
			v.Green = d.id == "land" || d.parent == "land"
			v.City = d.id == "city" || d.parent == "city"
		}
		if p.drafts[d.id] != p.saved.Drafts[d.id] {
			v.Changed++
		}
		if v.Warning == "" {
			if problem := validate(p.drafts[d.id]); problem != "" {
				v.Warning = d.label + " · " + problem
			}
		}
	}
	v.LayoutChanged = v.Split.Size != p.saved.Width || v.Nav.Collapsed != p.saved.Collapsed || v.Nav.Selected != p.saved.Selected
	p.bar.SetDisabled("save", (v.Changed == 0 && !v.LayoutChanged) || v.Warning != "")
	v.Toolbar = p.bar.View()
}

func (p *studio) save() {
	next := project{Drafts: maps.Clone(p.drafts), Width: p.split.View().Size, Collapsed: p.nav.View().Collapsed, Selected: p.nav.Selected()}
	raw, err := json.Marshal(next)
	if err == nil {
		err = p.file.Save(raw)
	}
	if err != nil {
		p.v.Failed, p.v.Status = true, "保存失败，请检查文件目录。"
		if errors.Is(err, localfile.ErrConflict) {
			p.v.Status = "文件已在别处修改。请先保留草稿再重新打开。"
		}
		return
	}
	p.saved = next
	p.v.Status = "全部文稿和布局已保存到本机"
}

func (p *studio) bind() {
	a := p.app
	update := func() { p.v.Status = ""; p.v.Failed = false; p.refresh() }
	a.On("go", func(e tn.Event) {
		if p.nav.Select(e.Value) {
			update()
		}
	})
	a.On("toggle", func(tn.Event) { p.nav.Toggle(); update() })
	a.On("resize", func(e tn.Event) {
		if p.split.Action(e.Value) {
			update()
		}
	})
	a.On("tool", func(e tn.Event) {
		if !p.bar.Invoke(e.Value) {
			return
		}
		p.v.Status, p.v.Failed = "", false
		v := p.split.View()
		switch e.Value {
		case "preview":
			if !v.FirstHidden {
				p.split.Action("toggle-first")
			}
		case "write":
			if !v.SecondHidden {
				p.split.Action("toggle-second")
			}
		case "split":
			if v.FirstHidden {
				p.split.Action("toggle-first")
			}
			if v.SecondHidden {
				p.split.Action("toggle-second")
			}
		case "save":
			p.save()
		}
		p.refresh()
	})
	edit := func(set func(*document, string)) tn.Handler {
		return func(e tn.Event) {
			id := p.nav.Selected()
			d := p.drafts[id]
			set(&d, e.Value)
			p.drafts[id] = d
			update()
			a.Update()
		}
	}
	a.On("title", edit(func(d *document, s string) { d.Title = s }))
	a.On("caption", edit(func(d *document, s string) { d.Caption = s }))
	a.On("byline", edit(func(d *document, s string) { d.Byline = s }))
}
