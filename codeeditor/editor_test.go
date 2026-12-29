package codeeditor

import (
	"strconv"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestNativeInputPositionAndHistory(t *testing.T) {
	e := New("A\r\nB\r\x00\xff")
	if v := e.View(); v.Text != "A\nB\n��" || v.Lines != 3 || v.Characters != 6 || v.Language != "go" || v.CanUndo || v.CanRedo || v.Rows != nil {
		t.Fatal(v)
	}
	e = New("package main\n\t世界")
	if e.Input(e.Text()) || e.Action("undo") || e.Action("redo") || e.Action("bogus") {
		t.Fatal("unexpected edit")
	}
	e.Input("package main\n\t你世界")
	if v := e.View(); v.Line != 2 || v.Column != 3 || v.Revision != 0 || !v.CanUndo || v.CanRedo {
		t.Fatal(v)
	}
	e.Input(e.Text() + "\n\n")
	e.Input(e.Text() + "\n")
	if v := e.View(); v.Line != 5 || v.Column != 1 {
		t.Fatal("repeated suffix", v)
	}
	if !e.Action("undo") || !e.View().CanRedo || !e.Action("redo") || e.View().Revision != 2 {
		t.Fatal("restore failed")
	}
	e.Action("undo")
	e.Input("abc")
	if e.Action("redo") {
		t.Fatal("stale redo")
	}
	for i := 0; i < 64; i++ {
		e.Input(strconv.Itoa(i))
	}
	for range historyLimit {
		if !e.Action("undo") {
			t.Fatal("short history")
		}
	}
	if e.Action("undo") || e.Text() != "15" {
		t.Fatal("unbounded", e.Text())
	}
	for range historyLimit {
		if !e.Action("redo") {
			t.Fatal("short redo")
		}
	}
	if e.Action("redo") || e.Text() != "63" {
		t.Fatal("unbounded redo")
	}
	shared := strings.Repeat("x", maxExpanded/3+1)
	h := remember([]snapshot{{shared, 0}, {shared, 0}}, snapshot{shared, 0})
	if len(h) != 2 {
		t.Fatal("snapshot byte budget")
	}
}

func TestLineCommands(t *testing.T) {
	e := New("top\n   🦊\ntail")
	if e.GoTo(-1) || e.GoTo(0) || e.GoTo(4) || e.View().Preview || !e.GoTo(2) {
		t.Fatal("bad jump")
	}
	for _, step := range []struct {
		cmd, want    string
		line, column int
	}{
		{"outdent", "top\n🦊\ntail", 2, 1},
		{"indent", "top\n\t🦊\ntail", 2, 2},
		{"duplicate", "top\n\t🦊\n\t🦊\ntail", 3, 2},
		{"outdent", "top\n\t🦊\n🦊\ntail", 3, 1},
		{"delete", "top\n\t🦊\ntail", 3, 1},
		{"delete", "top\n\t🦊", 2, 3},
		{"undo", "top\n\t🦊\ntail", 3, 1},
		{"redo", "top\n\t🦊", 2, 3},
		{"delete", "top", 1, 4},
		{"delete", "", 1, 1},
		{"duplicate", "\n", 2, 1},
	} {
		if !e.Action(step.cmd) {
			t.Fatal(step)
		}
		v := e.View()
		if v.Text != step.want || v.Line != step.line || v.Column != step.column || !v.Preview || !v.Rows[v.Line-1].Active {
			t.Fatal(step, v)
		}
	}
	if e.Action("outdent") || !e.Action("delete") || e.Action("delete") {
		t.Fatal("empty line commands")
	}
}

func TestLiteralFindAndReplace(t *testing.T) {
	e := New("界界界 x\n界界")
	if e.Action("next") || e.Action("replace-all") {
		t.Fatal("empty query")
	}
	e.Action("search")
	e.SetQuery("界界")
	e.SetReplacement("界界")
	if v := e.View(); v.Match != 1 || v.Matches != 2 || !v.Preview || !v.Searching || v.CanReplace || v.CanReplaceAll {
		t.Fatal(v)
	}
	if e.Action("replace") || !e.Action("prev") || e.View().Match != 2 || !e.Action("next") || e.View().Match != 1 {
		t.Fatal("navigation")
	}
	e.SetReplacement("X")
	if !e.Action("replace") || e.Text() != "X界 x\n界界" || e.View().Match != 1 || e.View().Line != 2 {
		t.Fatal(e.View())
	}
	e.Action("undo")
	if !e.Action("replace-all") || e.Text() != "X界 x\nX" || !e.Action("undo") || e.Text() != "界界界 x\n界界" {
		t.Fatal("bulk undo", e.View())
	}
	e.SetQuery("x\n界")
	e.SetReplacement("")
	if !e.Action("replace") || e.Text() != "界界界 界" || e.Action("replace") {
		t.Fatal(e.View())
	}
	e.SetQuery("absent")
	if e.Action("next") || e.Action("prev") || e.View().CanReplaceAll {
		t.Fatal("missing query")
	}
	e = New(strings.Repeat("x", 8192))
	e.SetQuery("x")
	e.SetReplacement(strings.Repeat("y", 1025))
	if e.View().CanReplaceAll || e.Action("replace-all") || !e.View().CanReplace || e.View().CanUndo {
		t.Fatal("oversized replacement")
	}
}

func TestPagedSyntax(t *testing.T) {
	text := "package main\nvar s = \"ok\"\n/*" + strings.Repeat("\nbody", 10) + "*/\nconst n = 42\n"
	e := New(text)
	if !e.Action("preview") || e.Action("page-prev") || e.SetLanguage("xml") || e.SetLanguage("go") {
		t.Fatal("bad mode")
	}
	v := e.View()
	if len(v.Rows) != 12 || v.HasPrev || !v.HasNext || v.Rows[0].Parts[0].Kind != "keyword" || v.Rows[1].Parts[2].Kind != "literal" {
		t.Fatal(v)
	}
	if !e.Action("page-next") || e.Action("page-next") {
		t.Fatal("bad second page")
	}
	v = e.View()
	if len(v.Rows) != 3 || !v.HasPrev || v.HasNext || v.Rows[0].Number != 13 || v.Rows[0].Parts[0].Kind != "comment" || v.Rows[1].Parts[0].Kind != "keyword" || len(v.Rows[2].Parts) > 0 {
		t.Fatal(v)
	}
	if !e.SetLanguage("text") || !e.Action("page-prev") || e.View().Rows[0].Parts[0].Kind != "plain" || e.Text() != text {
		t.Fatal("plain mode")
	}
	e.Action("preview")
	if e.View().Rows != nil || e.View().Preview {
		t.Fatal("stale preview")
	}
	e.Input("\t" + strings.Repeat("界", 200) + "needle" + strings.Repeat(" tail", 80))
	e.Action("search")
	e.SetQuery("needle")
	parts := e.View().Rows[0].Parts
	width := 0
	found := false
	for _, p := range parts {
		width += p.Width
		found = found || p.Kind == "match" && p.Text == "needle"
	}
	if !found || width > 432 || parts[0].Text != "…" || parts[len(parts)-1].Text != "…" {
		t.Fatal(parts)
	}
}

func FuzzInputAndOperations(f *testing.F) {
	f.Add("🦊\nline", "\tX", "X")
	f.Add("\xff\x00", "\r\n\r", "")
	f.Add("é", "ĩ", "\n")
	f.Fuzz(func(t *testing.T, initial, text, query string) {
		if len(initial)+len(text)+len(query) > 4096 {
			t.Skip()
		}
		e := New(initial)
		e.Input(text)
		e.Action("search")
		e.SetQuery(query)
		e.SetReplacement("好")
		e.Action("preview")
		for _, cmd := range []string{"next", "replace-all", "delete", "outdent", "duplicate", "indent", "undo", "redo", "page-next", "page-prev", "preview"} {
			e.Action(cmd)
			v := e.View()
			if !utf8.ValidString(v.Text) || !utf8.ValidString(e.text[:e.at]) || v.Line < 1 || v.Line > v.Lines || v.Column < 1 {
				t.Fatal(cmd, v)
			}
		}
	})
}

func TestPreviewInsetsAndRowBudget(t *testing.T) {
	e := New("var a = []int{\n\t99, 48, 72, 51,\n}\n" + strings.Repeat("1,", 1000))
	e.Action("preview")
	rows := e.View().Rows
	for i, row := range rows {
		var preview string
		width := 0
		for _, part := range row.Parts {
			width += part.Width
			if part.Text != "…" && part.Width < 8*len(part.Text)+4 {
				t.Fatalf("missing native label insets for %q", part.Text)
			}
			preview += part.Text
		}
		if width > 432 {
			t.Fatalf("overflow %d", width)
		}
		if i < 3 {
			want := []string{"var a = []int{", "    99, 48, 72, 51,", "}"}[i]
			if preview != want {
				t.Fatalf("incomplete row %q", preview)
			}
		} else if !strings.HasSuffix(preview, "…") {
			t.Fatal("long row missing ellipsis")
		}
	}
}
