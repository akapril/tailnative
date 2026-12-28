package main

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func runCLI(t *testing.T, mode, input string) string {
	t.Helper()
	var out strings.Builder
	if err := run([]string{mode}, strings.NewReader(input), &out); err != nil {
		t.Fatalf("triage %s: %v", mode, err)
	}
	return out.String()
}

func TestCLISamplePreviewApplyList(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	t.Setenv("TRIAGE_FILE", path)
	plan := runCLI(t, "sample", "")
	for _, args := range [][]string{{"aply"}, {"apply", "extra"}, {"--bad"}, {"gui", "--bad"}, {"apply", "--review"}, {"--screenshot"}} {
		var out strings.Builder
		if err := run(args, strings.NewReader(plan), &out); err == nil || out.Len() != 0 {
			t.Fatalf("invalid command %q returned %q, %v", args, out.String(), err)
		}
	}
	want := Board{NextID: 1, Items: []Item{}}
	for _, call := range sample() {
		item := call.Args
		item.ID = want.NextID
		want.NextID++
		want.Items = append(want.Items, item)
	}
	for _, mode := range []string{"preview", "apply"} {
		var result struct {
			Applied *bool `json:"applied"`
			Before  Board `json:"before"`
			After   Board `json:"after"`
		}
		if err := json.Unmarshal([]byte(runCLI(t, mode, plan)), &result); err != nil {
			t.Fatal(err)
		}
		if result.Applied == nil || *result.Applied != (mode == "apply") ||
			result.Before.NextID != 1 || len(result.Before.Items) != 0 || !reflect.DeepEqual(result.After, want) {
			t.Fatalf("unexpected %s result: %+v", mode, result)
		}
		if mode == "preview" {
			if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
				t.Fatalf("preview touched the board: %v", err)
			}
		}
	}
	var listed Board
	if err := json.Unmarshal([]byte(runCLI(t, "list", "")), &listed); err != nil || !reflect.DeepEqual(listed, want) {
		t.Fatalf("list did not reload the reviewed board: %+v, %v", listed, err)
	}
}

func TestCLIExistingBoardAndFailedBatches(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	t.Setenv("TRIAGE_FILE", path)
	const original = `{"version":1,"nextId":9,"items":[{"id":3,"title":"Keep","notes":"","status":"doing","priority":"high"}]}`
	if err := os.WriteFile(path, []byte(original), 0600); err != nil {
		t.Fatal(err)
	}
	const add = `{"name":"add","args":{"title":"New"}}`
	for name, input := range map[string]string{
		"missing target after valid add": `[` + add + `,{"name":"remove","args":{"id":7}}]`,
		"invalid status":                 `[{"name":"move","args":{"id":3,"status":"unknown"}}]`,
		"duplicate name":                 `[{"name":"add","name":"remove","args":{"id":3}}]`,
		"duplicate id":                   `[{"name":"remove","args":{"id":8,"id":3}}]`,
		"unknown field":                  `[{"name":"remove","args":{"id":3,"title":"Keep"}}]`,
		"unknown operation":              `[{"name":"delete","args":{"id":3}}]`,
		"partial edit":                   `[{"name":"edit","args":{"id":3,"title":"Partial"}}]`,
		"invalid utf8":                   strings.Replace("["+add+"]", "New", "\xff", 1),
		"empty":                          "[]",
		"too many":                       "[" + strings.Repeat(add+",", 500) + add + "]",
		"too large":                      strings.Repeat(" ", 1<<20) + "[" + add + "]",
	} {
		t.Run(name, func(t *testing.T) {
			var out strings.Builder
			if err := run([]string{"apply"}, strings.NewReader(input), &out); err == nil || out.Len() != 0 {
				t.Fatalf("expected failure with no success output, got %v, %q", err, out.String())
			}
			if data, err := os.ReadFile(path); err != nil || string(data) != original {
				t.Fatalf("failed batch changed existing board: %q, %v", data, err)
			}
		})
	}
	runCLI(t, "apply", `[`+add+`,
		{"name":"edit","args":{"id":9,"title":"Edited","notes":"Ready","status":"doing","priority":"low"}},
		{"name":"move","args":{"id":9,"status":"done"}},
		{"name":"remove","args":{"id":3}}]`)
	var got Board
	want := Item{ID: 9, Title: "Edited", Notes: "Ready", Status: "done", Priority: "low"}
	if err := json.Unmarshal([]byte(runCLI(t, "list", "")), &got); err != nil || got.NextID != 10 || len(got.Items) != 1 || got.Items[0] != want {
		t.Fatalf("unexpected persisted batch: %+v, %v", got, err)
	}
}

func TestReviewedApplyChecksBothStates(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("TRIAGE_FILE", filepath.Join(dir, "board.json"))
	runCLI(t, "apply", runCLI(t, "sample", ""))
	plan := `[{"name":"remove","args":{"id":1}}]`
	path := filepath.Join(dir, "review.json")
	preview := func() {
		t.Helper()
		data := strings.ReplaceAll(runCLI(t, "preview", plan), "\n", "\r\n")
		if err := os.WriteFile(path, []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	check := func(input string, ok bool) {
		t.Helper()
		before := runCLI(t, "list", "")
		var out strings.Builder
		err := run([]string{"apply", "--review", path}, strings.NewReader(input), &out)
		if (err == nil) != ok || (!ok && (out.Len() != 0 || runCLI(t, "list", "") != before)) {
			t.Fatalf("review ok=%v got %q, %v", ok, out.String(), err)
		}
	}
	check(plan, false)
	preview()
	check(`[{"name":"remove","args":{"id":2}}]`, false)
	runCLI(t, "apply", `[{"name":"move","args":{"id":1,"status":"doing"}}]`)
	check(plan, false) // Deleting id 1 would produce the same after-state.
	preview()
	check(plan, true)
	check(plan, false)
}

func TestDemoPreventsWrites(t *testing.T) {
	path := filepath.Join(t.TempDir(), "board.json")
	t.Setenv("TRIAGE_FILE", path)
	t.Setenv("TRIAGE_DEMO", "1")
	var out strings.Builder
	if err := run([]string{"apply"}, strings.NewReader(runCLI(t, "sample", "")), &out); err == nil {
		t.Fatal("demo allowed writing user data")
	}
	if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
		t.Fatal("demo touched the board")
	}
}
