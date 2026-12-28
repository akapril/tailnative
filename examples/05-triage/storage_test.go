package main

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/akapril/tailnative/examples/05-triage/internal/localfile"
)

func TestBoardFileRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "new", "board.json")
	board, save, err := openBoard(path)
	if err != nil {
		t.Fatal(err)
	}
	if board.NextID != 1 || board.Items == nil || len(board.Items) != 0 {
		t.Fatalf("unexpected empty board: %+v", board)
	}
	if _, err := os.Stat(filepath.Dir(path)); !errors.Is(err, os.ErrNotExist) {
		t.Fatalf("opening a new board touched the disk: %v", err)
	}
	task := Item{ID: 1, Title: "Review 清单", Notes: "first\n\"second\" & <third>", Status: "doing", Priority: "high"}
	board.NextID, board.Items = 2, []Item{task}
	if err := save(board); err != nil {
		t.Fatal(err)
	}
	got, staleSave, err := openBoard(path)
	if err != nil || got.NextID != 2 || len(got.Items) != 1 || got.Items[0] != task {
		t.Fatalf("round trip: %+v, %v", got, err)
	}
	// Reuse the first writer. Removing the final item must retain the next ID.
	board.Items = nil
	if err := save(board); err != nil {
		t.Fatal(err)
	}
	if err := staleSave(got); !errors.Is(err, localfile.ErrConflict) {
		t.Fatalf("stale writer lost conflict error: %v", err)
	}
	if err := save(Board{}); err == nil {
		t.Fatal("saved an invalid board")
	}
	got, _, err = openBoard(path)
	if err != nil || got.NextID != 2 || got.Items == nil || len(got.Items) != 0 {
		t.Fatalf("last good snapshot lost: %+v, %v", got, err)
	}
}

func TestBoardFileConflictingUndoPreservesSessionAndDisk(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	open := func() *session {
		t.Helper()
		board, save, err := openBoard(path)
		if err != nil {
			t.Fatal(err)
		}
		return newSession(board, save)
	}
	gui := open()
	if err := gui.Execute(command{Name: "add", Args: Item{Title: "Draft"}}); err != nil {
		t.Fatal(err)
	}
	cli := open()
	if err := cli.Execute(command{Name: "move", Args: Item{ID: 1, Status: "done"}}); err != nil {
		t.Fatal(err)
	}
	if err := gui.Undo(); !errors.Is(err, localfile.ErrConflict) {
		t.Fatalf("expected a conflict, got %v", err)
	}
	if task, ok := gui.Snapshot().get(1); !ok || task.Status != "inbox" || !gui.CanUndo() || gui.CanRedo() {
		t.Fatal("failed undo altered the GUI snapshot or history")
	}
	if task, ok := open().Snapshot().get(1); !ok || task.Status != "done" {
		t.Fatal("failed undo overwrote the CLI update")
	}
}

func TestBoardFileRejectsDamagedOrUnknownData(t *testing.T) {
	const valid = `{"version":1,"nextId":2,"items":[{"id":1,"title":"OK","notes":"","status":"inbox","priority":"normal"}]}`
	if _, err := decodeBoard([]byte(valid)); err != nil {
		t.Fatalf("valid version 1 document: %v", err)
	}
	for name, data := range map[string]string{
		"empty":              "",
		"truncated":          valid[:len(valid)-1],
		"wrong root":         "[]",
		"trailing":           valid + "{}",
		"invalid utf8":       strings.Replace(valid, "OK", "\xff", 1),
		"version":            strings.Replace(valid, `"version":1`, `"version":2`, 1),
		"no version":         strings.Replace(valid, `"version":1,`, "", 1),
		"unknown field":      strings.Replace(valid, `"items"`, `"extra":0,"items"`, 1),
		"duplicate":          strings.Replace(valid, `"id":1`, `"id":2,"id":1`, 1),
		"unknown item field": strings.Replace(valid, `"notes"`, `"Notes"`, 1),
		"null text":          strings.Replace(valid, `"notes":""`, `"notes":null`, 1),
		"null array":         `{"version":1,"nextId":1,"items":null}`,
		"invalid state":      strings.Replace(valid, "inbox", "unknown", 1),
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "board.json")
			if err := os.WriteFile(path, []byte(data), 0600); err != nil {
				t.Fatal(err)
			}
			if _, save, err := openBoard(path); err == nil || save != nil {
				t.Fatal("invalid file opened for editing")
			}
			if after, err := os.ReadFile(path); err != nil || string(after) != data {
				t.Fatalf("original document changed: %q, %v", after, err)
			}
		})
	}
}
