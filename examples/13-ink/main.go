// Ink keeps a Markdown report and a seven-day chart together in one file.
package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
	"strconv"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/codeeditor"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/examples/internal/localfile"
	"github.com/akapril/tailnative/markdown"
	"github.com/akapril/tailnative/richtext"
	"github.com/akapril/tailnative/widgets"
)

//go:embed ui.html
var ui string

type screen struct {
	Editor                                           codeeditor.View
	Markdown, Summary                                richtext.View
	Canvas, Status, Document                         string
	Values                                           [7]int
	Data, Bars, Invalid, Failed, Clean, SaveDisabled bool
}

type studio struct {
	app             *tn.App
	file            *localfile.File
	saved, drawn    notebook
	article, series *codeeditor.Editor
	v               screen
}

func main() {
	path := os.Getenv("INK_FILE")
	if path == "" {
		dir, err := os.UserConfigDir()
		if err != nil {
			log.Fatal(err)
		}
		path = filepath.Join(dir, "TailNative", "Ink", "report.json")
	}
	p, err := openStudio(path)
	if err != nil {
		log.Fatal(err)
	}
	if err := p.app.Run(ui, &p.v); err != nil {
		log.Fatal(err)
	}
}

func openStudio(path string) (*studio, error) {
	f, raw, err := localfile.Read(path)
	if err != nil {
		return nil, err
	}
	state := notebook{Article: starterArticle, Series: starterSeries}
	if raw != nil {
		var file struct {
			Article, Series *string
			Bars            bool
		}
		if err := json.Unmarshal(raw, &file); err != nil || file.Article == nil || file.Series == nil {
			return nil, errors.New("ink: incomplete project")
		}
		state = notebook{*file.Article, *file.Series, file.Bars}
	}
	p := &studio{file: f, saved: state, article: codeeditor.New(state.Article), series: codeeditor.New(state.Series)}
	p.article.SetLanguage("text")
	p.v.Bars = state.Bars
	if p.project() != state {
		return nil, errors.New("ink: invalid characters in project")
	}
	// Validate the file independently of the host's font metrics. The editor
	// stays usable even if the fallback layout exceeds the preview limit.
	if _, err := markdown.Parse(state.Article); err != nil {
		return nil, err
	}
	if _, err := readSeries(state.Series); err != nil {
		return nil, err
	}
	lib := component.Library{widgets.RichText(), widgets.Markdown(), widgets.Canvas(), widgets.CodeEditor()}
	p.app = tn.New("Ink", 1192, 784).MinSize(1140, 740).TemplateCompiler(lib.Compile)
	p.bind()
	p.refreshWithMetrics()
	// The native text measurer is installed by the time the UI queue runs.
	p.app.Dispatch(p.refreshWithMetrics)
	return p, nil
}

func (p *studio) editor() *codeeditor.Editor {
	if p.v.Data {
		return p.series
	}
	return p.article
}

func (p *studio) project() notebook {
	return notebook{p.article.Text(), p.series.Text(), p.v.Bars}
}

// Keep the previous successful result of each pane while its source is incomplete.
func (p *studio) render(force bool) error {
	doc := p.project()
	var articleErr error
	if force || p.drawn.Article != doc.Article {
		view, err := markdown.Layout(doc.Article, 448)
		if err != nil {
			articleErr = errors.New("文稿超出预览限制，请缩短内容。")
		} else {
			p.v.Markdown, p.drawn.Article = view, doc.Article
		}
	}
	if force || p.drawn.Series != doc.Series || p.drawn.Bars != doc.Bars {
		series, err := readSeries(doc.Series)
		if err != nil {
			return err
		}
		data, summary, err := chart(series, doc.Bars)
		if err != nil {
			return err
		}
		p.v.Canvas, p.v.Summary, p.v.Values = data, summary, series
		p.drawn.Series, p.drawn.Bars = doc.Series, doc.Bars
	}
	return articleErr
}

func (p *studio) refreshWithMetrics() {
	p.refreshView(true)
}

func (p *studio) refresh() {
	p.refreshView(false)
}

func (p *studio) refreshView(force bool) {
	v := &p.v
	v.Document = "article"
	if v.Data {
		v.Document = "series"
	}
	v.Editor = p.editor().View()
	v.Status = ""
	v.Failed = false
	err := p.render(force)
	v.Invalid = err != nil
	if err != nil {
		v.Status = err.Error()
	}
	v.Clean = p.project() == p.saved
	v.SaveDisabled = v.Invalid || v.Clean
}

func (p *studio) save() {
	p.refresh()
	if p.v.SaveDisabled {
		return
	}
	doc := p.project()
	raw, err := json.Marshal(doc)
	if err == nil {
		err = p.file.Save(raw)
	}
	if err != nil {
		p.v.Failed = true
		p.v.Status = "未能保存，请检查文件目录。"
		if errors.Is(err, localfile.ErrConflict) {
			p.v.Status = "文件已在别处修改，未覆盖。请先保留草稿再重新打开。"
		}
		return
	}
	p.saved = doc
	p.refresh()
	p.v.Status = "文稿与图表已保存到本机"
}

func (p *studio) bind() {
	a := p.app
	a.On("document", func(e tn.Event) { p.v.Data = e.Value == "series"; p.refresh() })
	a.On("chart", func(e tn.Event) { p.v.Bars = !p.v.Bars; p.refresh() })
	a.On("link", func(e tn.Event) {
		switch e.Value {
		case "ink:series":
			p.v.Data = true
			p.refresh()
		case "ink:article":
			p.v.Data = false
			p.refresh()
		default:
			p.v.Status = "仅支持文稿和数据之间的内部链接。"
		}
	})
	a.On("save", func(tn.Event) { p.save() })
	a.On("edit", func(e tn.Event) {
		if p.editor().Input(e.Value) {
			p.refresh()
			a.Update()
		}
	})
	a.On("query", func(e tn.Event) { p.editor().SetQuery(e.Value); p.refresh(); a.Update() })
	a.On("replacement", func(e tn.Event) { p.editor().SetReplacement(e.Value); p.refresh(); a.Update() })
	a.On("editorAction", func(e tn.Event) { p.editor().Action(e.Value); p.refresh() })
	a.On("line", func(e tn.Event) {
		i, err := strconv.Atoi(e.Value)
		ok := err == nil && p.editor().GoTo(i)
		p.refresh()
		if !ok && !p.v.Invalid {
			p.v.Status = "请输入文档范围内的行号。"
		}
	})
}
