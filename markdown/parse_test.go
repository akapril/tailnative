package markdown_test

import (
	"reflect"
	"strings"
	"testing"

	"github.com/akapril/tailnative/markdown"
	rt "github.com/akapril/tailnative/richtext"
)

func TestParse(t *testing.T) {
	source := "# 书架\r\n\r\nRead **Bold** then *em* and `a<1`.\nAll _notes_  \n[打开](doc:a&b)\n> Quote\n- First\n12. Second\n---\n```go\n  a := \"**OK**\"\n\nprint(a)\n```"
	got, err := markdown.Parse(source)
	want := []rt.Block{
		{Kind: rt.Heading, Level: 1, Runs: []rt.Run{{Text: "书架"}}},
		{Runs: []rt.Run{{Text: "Read "}, {Text: "Bold", Bold: true}, {Text: " then "}, {Text: "em", Emphasis: true}, {Text: " and "}, {Text: "a<1", Code: true}, {Text: ". All "}, {Text: "notes", Emphasis: true}, {Text: "\n"}, {Text: "打开", Link: "doc:a&b"}}},
		{Kind: rt.Quote, Runs: []rt.Run{{Text: "Quote"}}},
		{Kind: rt.ListItem, Marker: "•", Runs: []rt.Run{{Text: "First"}}},
		{Kind: rt.ListItem, Marker: "12.", Runs: []rt.Run{{Text: "Second"}}},
		{Kind: rt.Rule},
		{Kind: rt.CodeBlock, Runs: []rt.Run{{Text: "  a := \"**OK**\"\n\nprint(a)", Code: true}}},
	}
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("got %#v, err %v", got, err)
	}
	if v, err := markdown.Layout(source, 260); err != nil || len(v.Lines) < len(want) {
		t.Fatal(v, err)
	}
}

func TestLiteralData(t *testing.T) {
	doc, err := markdown.Parse("![alt](file:///somewhere) <img src=\"x\"/> [read](https://example.com/a(b))\n\n\\*literal\\* a_b_c \n\n~~~\n[raw](cmd)\n<img/>")
	if err != nil || len(doc) != 3 {
		t.Fatal(doc, err)
	}
	for _, b := range doc {
		if b.Kind == rt.Image || b.Src != "" {
			t.Fatal("injected resource", b)
		}
	}
	got := doc[0].Runs
	if len(got) != 2 || got[0].Text != "alt <img src=\"x\"/> " || got[1].Link != "https://example.com/a(b)" || doc[1].Runs[0].Text != "*literal* a_b_c" || doc[2].Runs[0].Text != "[raw](cmd)\n<img/>" {
		t.Fatal(doc)
	}
}

func TestRejectOversize(t *testing.T) {
	for _, s := range []string{strings.Repeat("x", rt.MaxBytes+1), strings.Repeat("- x\n", rt.MaxBlocks+1), strings.Repeat("*x* ", rt.MaxRuns), "a\x00b", "\xff"} {
		if _, err := markdown.Layout(s, 300); err == nil {
			t.Error("accepted", len(s))
		}
	}
}
