package main

import (
	"os"
	"path/filepath"
	"testing"

	tn "github.com/akapril/tailnative"
)

func workspaceUI(t *testing.T, dark bool) (*workspace, *tn.Headless, func(string, ...string)) {
	t.Helper()
	w, err := newWorkspace(os.Getenv("TRIAGE_FILE"), false)
	if err != nil {
		t.Fatal(err)
	}
	h, err := w.app.Headless(ui, &w.v, dark)
	if err != nil {
		t.Fatal(err)
	}
	if bg := h.Root().Style.Bg; !bg.Set || (bg.R+bg.G+bg.B < 1.5) != dark {
		t.Fatalf("unexpected background for dark=%v: %+v", dark, bg)
	}
	return w, h, func(id string, value ...string) {
		t.Helper()
		if n := h.Find(id); n == nil || n.W <= 0 || n.H <= 0 {
			t.Fatalf("%q is unavailable or has no layout: %+v", id, n)
		}
		event, ev := "click", tn.Event{}
		if len(value) != 0 {
			event, ev.Value = "change", value[0]
		}
		if err := h.Send(id, event, ev); err != nil {
			t.Fatalf("%s %s: %v", id, event, err)
		}
	}
}

func TestWorkspaceEditorAndConflictingSave(t *testing.T) {
	t.Setenv("TRIAGE_FILE", filepath.Join(t.TempDir(), "board.json"))
	w, h, send := workspaceUI(t, false)
	send("title", "Review")
	send("notes", "One\nNeedle & thread")
	send("status", "进行中")
	send("priority", "高")
	send("save")
	send("new")
	send("title", "Other")
	send("save")
	send("query", "NEEDLE")
	send("search")
	if w.v.Count != 1 || h.Find("open-1") == nil || h.Find("open-2") != nil {
		t.Fatal("search did not narrow the rendered list by note text")
	}
	send("open-1")
	send("title", `Review "A" < B`)
	send("save")
	board, _, err := openBoard(w.path)
	want := Item{ID: 1, Title: `Review "A" < B`, Notes: "One\nNeedle & thread", Status: "doing", Priority: "high"}
	if got, ok := board.get(1); err != nil || !ok || got != want || w.v.Dirty {
		t.Fatalf("saved item: %+v, %v", got, err)
	}
	send("title", "Unsaved")
	runCLI(t, "apply", `[{"name":"move","args":{"id":1,"status":"done"}}]`)
	external := runCLI(t, "list", "")
	send("save")
	if field := h.Find("title"); !w.v.Failed || !w.v.Dirty || field == nil || field.Value != "Unsaved" {
		t.Fatalf("conflict lost the visible draft: %+v", w.v.Draft)
	}
	if got, _ := w.s.Snapshot().get(1); got != want || runCLI(t, "list", "") != external {
		t.Fatal("conflict modified the committed snapshot or overwrote the CLI update")
	}
}

func TestWorkspaceDarkBatchReviewAndHistory(t *testing.T) {
	t.Setenv("TRIAGE_FILE", filepath.Join(t.TempDir(), "board.json"))
	runCLI(t, "apply", runCLI(t, "sample", ""))
	w, h, send := workspaceUI(t, true)
	before, done := runCLI(t, "list", ""), w.v.Done
	send("filter-doing")
	if h.Find("open-7") == nil || h.Find("open-6") != nil {
		t.Fatal("status filter ignored")
	}
	send("filter-all")
	send("mark-7")
	send("mark-6")
	send("finish")
	if w.v.Batch != 2 || w.v.Review == "" || w.v.Done != done || h.Find("save") != nil || runCLI(t, "list", "") != before {
		t.Fatal("review did not stage exactly two changes")
	}
	send("cancel")
	if w.v.Batch != 0 || h.Find("apply") != nil || w.s.CanUndo() || runCLI(t, "list", "") != before {
		t.Fatal("cancel left a pending or committed change")
	}
	send("finish")
	send("apply")
	after := runCLI(t, "list", "")
	if w.v.Done != done+2 || before == after {
		t.Fatal("apply did not commit both tasks")
	}
	send("undo")
	if runCLI(t, "list", "") != before {
		t.Fatal("one undo should restore the entire batch")
	}
	send("redo")
	if runCLI(t, "list", "") != after {
		t.Fatal("one redo should reinstate the entire batch")
	}
}

func TestReviewNavigationAndDraft(t *testing.T) {
	t.Setenv("TRIAGE_FILE", filepath.Join(t.TempDir(), "board.json"))
	w, h, send := workspaceUI(t, true)
	send("samples")
	if w.v.Changes != 7 || w.v.Index != 1 || h.Find("earlier") != nil || w.v.Before != "尚未创建" {
		t.Fatalf("bad first change: %+v", w.v)
	}
	first := w.v.After
	send("later")
	if w.v.After == first || w.v.Index != 2 || h.Find("earlier") == nil {
		t.Fatal("next change was not shown")
	}
	send("earlier")
	if w.v.After != first {
		t.Fatal("wrong previous change")
	}
	send("apply")
	send("title", "草稿")
	if h.Find("copy") == nil || !w.v.Dirty {
		t.Fatal("no draft recovery action")
	}
	send("remove")
	if w.v.After != "此任务将被删除" || h.Find("later") != nil {
		t.Fatal("expected one removal")
	}
	send("cancel")
	if !w.v.Dirty || h.Find("title").Value != "草稿" {
		t.Fatal("review lost draft")
	}
	send("title", w.original.Title)
	if w.v.Dirty || h.Find("copy") != nil {
		t.Fatal("draft should be clean")
	}
}

func TestSaveRevealsSelectionOnLaterPage(t *testing.T) {
	t.Setenv("TRIAGE_FILE", filepath.Join(t.TempDir(), "board.json"))
	plan := runCLI(t, "sample", "")
	runCLI(t, "apply", plan)
	runCLI(t, "apply", plan)
	w, h, send := workspaceUI(t, false)
	send("next")
	send("open-1")
	send("title", "Older task")
	send("save")
	if w.v.Page != 2 || h.Find("open-1") == nil || w.v.Draft.Title != "Older task" {
		t.Fatal("editor no longer follows the saved task")
	}
	send("sort", "优先级")
	send("undo")
	if h.Find("open-1") == nil || w.v.Draft.Title == "Older task" {
		t.Fatal("undo lost the active row")
	}
}

func TestSearchSubmitAndResetPager(t *testing.T) {
	t.Setenv("TRIAGE_FILE", filepath.Join(t.TempDir(), "board.json"))
	plan := runCLI(t, "sample", "")
	runCLI(t, "apply", plan)
	runCLI(t, "apply", plan)
	w, h, send := workspaceUI(t, true)
	send("next")
	if h.Find("prev") == nil || h.Find("next") != nil {
		t.Fatal("unexpected navigation on second page")
	}
	send("query", "no such task")
	if err := h.Send("query", "submit", tn.Event{Value: w.v.Query}); err != nil {
		t.Fatal(err)
	}
	if w.v.Count != 0 || h.Find("samples") != nil || h.Find("prev") != nil || h.Find("next") != nil {
		t.Fatal("empty search must hide navigation and the initial sample action")
	}
	send("clear")
	if w.v.Page != 1 || h.Find("query").Value != "" || h.Find("next") == nil || h.Find("open-14") == nil {
		t.Fatal("reset did not restore the first page")
	}
}
