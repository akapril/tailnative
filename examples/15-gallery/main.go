// Gallery runs one interactive example for each registered widget.
package main

import (
	_ "embed"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/commandpalette"
	"github.com/akapril/tailnative/overlay"
	"github.com/akapril/tailnative/widgets"
)

//go:embed ui.html
var frame string

//go:embed visual.html
var visuals string

//go:embed collections.html
var lists string

//go:embed shell.html
var shells string

//go:embed basics.html
var basics string

//go:embed panels.html
var panels string

// ui is built only from trusted, embedded templates. All editable values
// stay in the model and are escaped by TailNative.
var ui = strings.NewReplacer(
	"<div id=\"visuals\"/>", visuals, "<div id=\"lists\"/>", lists,
	"<div id=\"shells\"/>", shells, "<div id=\"basics\"/>", basics,
	"<div id=\"panels\"/>", panelChildren(panels),
).Replace(frame)

// panels.html has its own root so the static checker can validate it.
// Insert just its children as direct overlays of the window root.
func panelChildren(src string) string {
	_, body, _ := strings.Cut(strings.TrimSpace(src), "\n")
	return strings.TrimSuffix(body, "</div>")
}

type navItem struct {
	ID, Label string
	Active    bool
}

type gallery struct {
	entry
	TagName, Group, Section, Query, Source, Status string
	Sections, Rows                                 []navItem
	Revision, Total                                int
	Code                                           bool
	Lists                                          collections
	Shell                                          shell
	Visual                                         visual
	Basic                                          basic
	Items                                          []overlay.Item
	Palette                                        commandpalette.View
	palette                                        *commandpalette.Palette
	app                                            *tn.App
	page                                           int
}

func main() {
	tag := os.Getenv("GALLERY_WIDGET")
	if tag == "" {
		tag = "ui-chart"
	}
	if _, i := findEntry(tag); i < 0 {
		log.Fatalf("unknown GALLERY_WIDGET %q", tag)
	}
	g := newGallery(tag)
	if err := g.app.Run(ui, g); err != nil {
		log.Fatal(err)
	}
}

func newGallery(tag string) *gallery {
	app := tn.New("TailNative Gallery", 1140, 740).MinSize(1120, 730).TemplateCompiler(widgets.All().Compile)
	g := &gallery{app: app}
	var commands []commandpalette.Command
	for _, entries := range pages {
		for _, it := range entries {
			commands = append(commands, commandpalette.Command{ID: it.Tag, Label: it.Name + "   ·   " + it.Title, Keywords: it.Tag})
		}
	}
	p, err := commandpalette.New(commands, 6)
	if err != nil {
		panic(err)
	}
	g.Total = len(commands)
	g.palette = p
	g.Items = []overlay.Item{{ID: "blue", Label: "标为蓝色"}, {ID: "green", Label: "标为绿色"}, {ID: "archive", Label: "归档手记"}}
	g.Lists.bind(app)
	g.Visual.bind(app)
	g.Shell.bind(app)
	g.bind()
	g.selectTag(tag)
	return g
}

func (g *gallery) selectTag(tag string) {
	item, page := findEntry(tag)
	if page < 0 {
		return
	}
	g.entry = item
	g.TagName = "<" + tag + ">"
	g.page = page
	g.Section = sections[page]
	g.Group = []string{"visual", "lists", "lists", "shell", "basic", "basic"}[page]
	g.Revision++
	g.Code = false
	g.Status = ""
	g.Source = snippet(ui, tag)
	g.palette.Close()
	g.Palette = g.palette.View()
	g.Basic = basic{Text: "北岸手记", Note: "待审核", Color: "蓝色", Page: 1}
	switch g.Group {
	case "visual":
		g.Visual.reset()
	case "lists":
		g.Lists.reset()
	case "shell":
		g.Shell.reset()
	}
	g.filter()
}

func (g *gallery) filter() {
	g.Sections = nil
	g.Rows = nil
	q := strings.ToLower(strings.TrimSpace(g.Query))
	for i, entries := range pages {
		g.Sections = append(g.Sections, navItem{strconv.Itoa(i), sections[i], i == g.page && q == ""})
		if q == "" && i != g.page {
			continue
		}
		for _, item := range entries {
			if q == "" || strings.Contains(strings.ToLower(item.Name+" "+item.Title+" "+item.Tag), q) {
				g.Rows = append(g.Rows, navItem{item.Tag, item.Name + "   ·   " + item.Title, item.Tag == g.Tag})
			}
		}
	}
}
func (g *gallery) choose(id string) {
	if g.palette.Choose(id) {
		g.Query = ""
		g.selectTag(id)
	}
}

func (g *gallery) bind() {
	a := g.app
	a.On("section", func(e tn.Event) {
		if i, err := strconv.Atoi(e.Value); err == nil && i >= 0 && i < len(pages) {
			g.Query = ""
			g.selectTag(pages[i][0].Tag)
		}
	})
	a.On("open-demo", func(e tn.Event) { g.selectTag(e.Value) })
	a.On("query", func(e tn.Event) { g.Query = e.Value; g.filter(); a.Update() })
	a.On("clear-query", func(tn.Event) { g.Query = ""; g.filter() })
	a.On("first-match", func(tn.Event) {
		if len(g.Rows) > 0 {
			g.selectTag(g.Rows[0].ID)
		}
	})
	a.On("reset", func(tn.Event) { g.selectTag(g.Tag) })
	a.On("show-code", func(tn.Event) {
		g.Code = !g.Code
		g.Status = ""
		g.Basic.Open = false
		g.palette.Close()
		g.Palette = g.palette.View()
	})
	a.On("copy", func(tn.Event) { a.CopyText(g.Source); g.Status = "已复制模板" })
	a.On("commands", func(tn.Event) { g.palette.Open(); g.Palette = g.palette.View() })
	a.On("cmd-query", func(e tn.Event) { g.palette.Input(e.Value); g.Palette = g.palette.View(); a.Update() })
	a.On("cmd-select", func(e tn.Event) { g.choose(e.Value) })
	a.On("cmd-action", func(e tn.Event) { g.palette.Action(e.Value); g.Palette = g.palette.View() })
	a.On("cmd-prev", func(tn.Event) { g.palette.Action("up"); g.Palette = g.palette.View() })
	a.On("cmd-next", func(tn.Event) { g.palette.Action("down"); g.Palette = g.palette.View() })
	a.On("cmd-enter", func(tn.Event) { g.choose(g.palette.Current()) })
	a.On("cmd-close", func(tn.Event) { g.palette.Close(); g.Palette = g.palette.View() })
	g.bindBasic()
}

type basic struct {
	Text, Note, Color, Search, Result string
	Page                              int
	Open, Archived, Created, Approved bool
}

func (g *gallery) bindBasic() {
	a, b := g.app, &g.Basic
	a.On("approve", func(tn.Event) {
		b.Approved = !b.Approved
		if b.Approved {
			b.Note = "已通过"
		} else {
			b.Note = "待审核"
		}
	})
	a.On("title", func(e tn.Event) { b.Text = e.Value; a.Update() })
	a.On("search-text", func(e tn.Event) { b.Search = e.Value })
	a.On("search-submit", func(tn.Event) {
		var results []string
		for _, title := range []string{"北岸手记", "港口手记", "城市夜色"} {
			if strings.Contains(title, strings.TrimSpace(b.Search)) {
				results = append(results, title)
			}
		}
		b.Result = fmt.Sprintf("找到 %d 条    %s", len(results), strings.Join(results, "   /   "))
	})
	a.On("search-clear", func(tn.Event) { b.Search = ""; b.Result = "" })
	a.On("page-prev", func(tn.Event) {
		if b.Page > 1 {
			b.Page--
		}
	})
	a.On("page-next", func(tn.Event) {
		if b.Page < 3 {
			b.Page++
		}
	})
	a.On("create", func(tn.Event) { b.Created = true })
	a.On("show", func(tn.Event) { b.Open = !b.Open })
	a.On("dismiss", func(tn.Event) { b.Open = false })
	a.On("archive", func(tn.Event) { b.Archived = true; b.Open = g.Tag == "ui-toast" })
	a.On("restore", func(tn.Event) { b.Archived = false; b.Open = false })
	a.On("mark", func(e tn.Event) {
		switch e.Value {
		case "blue":
			b.Color = "蓝色"
		case "green":
			b.Color = "绿色"
		case "archive":
			b.Archived = true
		}
		b.Open = false
	})
}
