package widgets_test

import (
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/markdown"
	rt "github.com/akapril/tailnative/richtext"
	"github.com/akapril/tailnative/widgets"
)

func TestRichText(t *testing.T) {
	blocks := []rt.Block{
		{Kind: rt.Heading, Level: 2, Runs: []rt.Run{{Text: "示例 <&>"}}},
		{Kind: rt.Quote, Runs: []rt.Run{{Text: "Style", Emphasis: true}}},
		{Kind: rt.ListItem, Marker: "1.", Runs: []rt.Run{{Text: "Go", Code: true}, {Text: "Read", Link: "doc:a&b"}}},
		{Kind: rt.Image, Src: "assets/test.png", Height: 64},
		{Kind: rt.Rule},
	}
	v, err := rt.Layout(blocks, 315)
	if err != nil {
		t.Fatal(err)
	}
	app := tn.New("Notes", 360, 740).TemplateCompiler(component.Library{widgets.RichText()}.Compile)
	var got string
	app.On("link", func(e tn.Event) { got = e.Value })
	h, err := app.Headless(`<div><ui-rich-text id="intro" on:link="link"/></div>`, struct{ Rich rt.View }{v}, true)
	if err != nil {
		t.Fatal(err)
	}
	control := h.Find("intro")
	if control.W != 315 || control.H != float64(v.Height) || h.Find("intro-text-1").Text != "示例 <&>" || h.Find("intro-text-1").Style.FontSize != 20 || !h.Find("intro-text-3").Style.Mono || h.Find("intro-image-4").Src != "assets/test.png" {
		t.Fatal("rich text styles")
	}
	if err := h.Send("intro-link-1", "click", tn.Event{Value: "override"}); err != nil || got != "doc:a&b" {
		t.Fatal("link callback", got, err)
	}
}

func TestMarkdownLiteralData(t *testing.T) {
	const src = `<img src="https://example.com/" on:click="run"/> {{.Secret}}

![cover](secret.png) [Learn](doc:a&b"onclick="p)

> **Bold** and *more*

- 演示文稿`
	v, err := markdown.Layout(src, 640)
	if err != nil {
		t.Fatal(err)
	}
	for _, dark := range []bool{false, true} {
		app := tn.New("Markup", 680, 440).TemplateCompiler(component.Library{widgets.Markdown()}.Compile)
		var got string
		app.On("follow", func(e tn.Event) { got = e.Value })
		h, err := app.Headless(`<div><ui-markdown id="doc" data=".Body" on:link="follow"/></div>`, struct{ Body rt.View }{v}, dark)
		if err != nil {
			t.Fatal(err)
		}
		var inspect func(*tn.Node)
		inspect = func(n *tn.Node) {
			if n.Tag == "img" || n.Src != "" || n.Events["click"] == "run" {
				t.Fatal("injected markup", n)
			}
			for _, child := range n.Children {
				inspect(child)
			}
		}
		inspect(h.Root())
		if h.Find("doc-text-1").Text != `<img src="https://example.com/" on:click="run"/> {{.Secret}}` {
			t.Fatal("markup must stay literal")
		}
		if err := h.Send("doc-link-1", "click", tn.Event{}); err != nil || got != `doc:a&b"onclick="p` {
			t.Fatal("callback", err, got)
		}
	}
}

func TestDocumentColors(t *testing.T) {
	for prop, classes := range widgets.RichText().Defaults {
		for _, token := range strings.Fields(classes) {
			style := tn.ParseStyle(strings.TrimPrefix(token, "dark:"), false)
			if strings.Contains(token, "text-") && !style.TextColor.Set || strings.Contains(token, "bg-") && !style.Bg.Set {
				t.Errorf("%s: unresolved color %q", prop, token)
			}
		}
	}
}

func TestDocumentLinkOptional(t *testing.T) {
	v, err := markdown.Layout("[Read](doc:1)", 240)
	if err != nil {
		t.Fatal(err)
	}
	app := tn.New("Read only", 300, 460).TemplateCompiler(component.Library{widgets.Markdown()}.Compile)
	h, err := app.Headless(`<div><ui-markdown id="view"/></div>`, struct{ Markdown rt.View }{v}, false)
	if err != nil {
		t.Fatal(err)
	}
	if h.Find("view-link-1") != nil || h.Send("view-link-1", "click", tn.Event{}) == nil {
		t.Fatal("link is interactive without a callback")
	}
}
