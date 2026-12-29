package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/canvas"
)

func start(t *testing.T, path string, dark bool) (*studio, *tn.Headless, func(string, string, string)) {
	t.Helper()
	p, err := openStudio(path)
	if err != nil {
		t.Fatal(err)
	}
	h, err := p.app.Headless(ui, &p.v, dark)
	if err != nil {
		t.Fatal(err)
	}
	return p, h, func(id, key, val string) {
		t.Helper()
		if key == "" {
			key = "click"
		}
		if err := h.Send(id, key, tn.Event{Value: val}); err != nil {
			t.Fatal(id, err)
		}
	}
}

func TestLiveReport(t *testing.T) {
	path := filepath.Join(t.TempDir(), "file.json")
	p, h, send := start(t, path, false)
	initial := h.Find("plot").Value
	if h.Find("save") != nil || h.Find("doc-text-1").Text != "城市漫步周报" {
		t.Fatal("startup")
	}
	const article = "# 测试简报\n\n**段落** \u0026 <button id=\"injected\">bad</button>\n\n[外部](https://example.org)"
	send("code-input", "change", article)
	if h.Find("doc-text-1").Text != "测试简报" || h.Find("injected") != nil || h.Find("code-input").Value != article {
		t.Fatal("literal markdown")
	}
	send("doc-link-1", "", "")
	if p.v.Data || p.v.Status == "" {
		t.Fatal("external link")
	}
	send("code-undo", "", "")
	send("doc-link-1", "", "")
	if !p.v.Data || p.v.Editor.Language != "go" {
		t.Fatal("internal link")
	}
	send("code-input", "change", "var visits=")
	if !p.v.Invalid || h.Find("save") != nil || h.Find("plot").Value != initial {
		t.Fatal("lost last good scene")
	}
	send("code-undo", "", "")
	send("code-search", "", "")
	send("code-query", "change", "36")
	send("code-replacement", "change", "99")
	send("code-replace-all", "", "")
	if p.v.Invalid || p.v.Values[0] != 99 || h.Find("plot").Value == initial {
		t.Fatal("replace", p.v.Status)
	}
	send("code-line", "submit", "5")
	if !p.v.Editor.Preview || p.v.Editor.Line != 5 {
		t.Fatal("line navigation")
	}
	send("chart", "", "")
	s, err := canvas.Decode(h.Find("plot").Value)
	if err != nil || len(s.Ops) != 11 || s.Ops[4].Kind != 'R' {
		t.Fatal("bars", err)
	}
	send("article", "", "")
	send("code-redo", "", "")
	if p.article.Text() != article {
		t.Fatal("lost independent history")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("premature save")
	}
	send("save", "", "")
	q, hh, send2 := start(t, path, true)
	if q.project() != p.project() || !q.v.Clean || !q.v.Bars || hh.Find("plot").Value != h.Find("plot").Value {
		t.Fatal("reload")
	}
	send2("figures-link-1", "", "")
	if !q.v.Data {
		t.Fatal("summary link")
	}
}

func TestDraftConflict(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ink.json")
	first, _, a := start(t, path, false)
	second, h, b := start(t, path, true)
	a("code-input", "change", "# One")
	a("save", "", "")
	b("code-input", "change", "# Two")
	b("save", "", "")
	if !second.v.Failed || h.Find("code-input").Value != "# Two" {
		t.Fatal("lost changes")
	}
	q, err := openStudio(path)
	if err != nil || q.project() != first.project() {
		t.Fatal("external file overwritten", err)
	}
	b("code-input", "change", strings.Repeat("word", 17000))
	if !second.v.Invalid || h.Find("save") != nil || h.Find("doc-text-1").Text != "Two" {
		t.Fatal("lost preview")
	}
	for _, bad := range []string{"", "{}", `{"article":"","series":"bad"}`, `{"article":"\u0000","series":""}`} {
		if err := os.WriteFile(path, []byte(bad), 0600); err != nil {
			t.Fatal(err)
		}
		if _, err := openStudio(path); err == nil {
			t.Fatal("bad project", bad)
		}
	}
}

func TestDataGrammar(t *testing.T) {
	const prefix = "package report\nvar visits=[]int{"
	const valid = prefix + "0,0,0,0,0,0,0}"
	v, err := readSeries(valid)
	if err != nil {
		t.Fatal(err)
	}
	empty, _, err := chart(v, true)
	if err != nil {
		t.Fatal(err)
	}
	s, err := canvas.Decode(empty)
	if err != nil || len(s.Ops) != 4 {
		t.Fatal("zero bars")
	}
	for _, bad := range []string{valid + "; EOF", valid + "\nfunc init(){}", prefix + "1,2}", prefix + "1,2,3,4,5,6,7,8}", prefix + "1,2,3,4,5,6,10000}", prefix + "1,2,3,4,5,6,2+1}", prefix + "1,2,3,4,5,6,-1}", prefix + "1,2,3,4,5,6,09}", valid + " /*", strings.Repeat(" ", 16384) + valid} {
		if _, err := readSeries(bad); err == nil {
			t.Fatal("accepted", bad)
		}
	}
}

func TestIndependentPreviews(t *testing.T) {
	p, h, send := start(t, filepath.Join(t.TempDir(), "report.json"), false)
	line := h.Find("plot").Value
	send("code-input", "change", strings.Repeat("word", 17000))
	send("chart", "", "")
	if h.Find("plot").Value == line {
		t.Fatal("invalid article blocked chart type change")
	}
	send("series", "", "")
	send("code-input", "change", strings.Replace(starterSeries, "36", "99", 1))
	if !p.v.Invalid || h.Find("save") != nil || p.v.Values[0] != 99 || h.Find("doc-text-1").Text != "城市漫步周报" {
		t.Fatal("article error blocked valid data or enabled save")
	}
	send("code-input", "change", "")
	send("article", "", "")
	send("code-input", "change", "# Revised")
	if !p.v.Invalid || h.Find("save") != nil || p.v.Values[0] != 99 || h.Find("doc-text-1").Text != "Revised" {
		t.Fatal("data error blocked valid article or enabled save")
	}
	send("series", "", "")
	send("code-undo", "", "")
	if p.v.Invalid || h.Find("save") == nil {
		t.Fatal("failed to recover")
	}
}

// Fallback and native fonts can wrap the same saved article differently.
func TestReopenWithUnavailablePreview(t *testing.T) {
	path := filepath.Join(t.TempDir(), "report.json")
	src := strings.Repeat("i", 64000)
	raw, err := json.Marshal(notebook{Article: src, Series: starterSeries})
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, raw, 0600); err != nil {
		t.Fatal(err)
	}
	p, h, send := start(t, path, false)
	if !p.v.Invalid || h.Find("code-input").Value != src || p.v.Values[0] != 36 {
		t.Fatal("source and chart must stay available when the article cannot fit")
	}
	send("code-input", "change", "# Recovered")
	if p.v.Invalid || h.Find("save") == nil || h.Find("doc-text-1").Text != "Recovered" {
		t.Fatal("editing did not restore the preview")
	}
}
