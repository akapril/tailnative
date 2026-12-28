package action_test

import (
	"errors"
	"slices"
	"testing"

	"github.com/akapril/tailnative/action"
)

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func wantErr(t *testing.T, err, want error) {
	t.Helper()
	if !errors.Is(err, want) {
		t.Fatalf("got %v, want %v", err, want)
	}
}

func counter(t *testing.T, limit int, persist func(int) error) *action.Session[int, int] {
	t.Helper()
	s := action.New[int, int](0, func(n int) int { return n }, persist, limit)
	must(t, s.Register("add", func(n *int, amount int) error { *n += amount; return nil }))
	return s
}

func add(n int) action.Call[int] { return action.Call[int]{Name: "add", Args: n} }

func check(t *testing.T, s *action.Session[int, int], want int, undo, redo bool) {
	t.Helper()
	if s.Snapshot() != want || s.CanUndo() != undo || s.CanRedo() != redo {
		t.Fatalf("got state %d undo=%v redo=%v, want %d undo=%v redo=%v", s.Snapshot(), s.CanUndo(), s.CanRedo(), want, undo, redo)
	}
}

func TestNilClone(t *testing.T) {
	defer func() {
		if recover() == nil {
			t.Fatal("nil clone accepted")
		}
	}()
	action.New[int, int](0, nil, nil, 1)
}

func TestRegistration(t *testing.T) {
	s := counter(t, 1, nil)
	change := func(n *int, v int) error { *n = v; return nil }
	for _, name := range []string{"", " \t", "add"} {
		if s.Register(name, change) == nil {
			t.Errorf("accepted %q", name)
		}
	}
	if s.Register("set", nil) == nil {
		t.Error("accepted nil callback")
	}
	must(t, s.Register("set", change))
	must(t, s.Execute(action.Call[int]{Name: "set", Args: 3}, add(7)))
	check(t, s, 10, true, false)
}

func TestBatchPreviewCommitAndHistory(t *testing.T) {
	var writes []int
	s := counter(t, 3, func(n int) error { writes = append(writes, n); return nil })
	batch := []action.Call[int]{add(3), add(-1), add(5)}
	preview, err := s.Preview(batch...)
	must(t, err)
	if preview != 7 || len(writes) != 0 {
		t.Fatalf("preview=%d writes=%v", preview, writes)
	}
	check(t, s, 0, false, false)

	must(t, s.Execute(batch...))
	check(t, s, 7, true, false)
	must(t, s.Undo())
	check(t, s, 0, false, true)
	wantErr(t, s.Undo(), action.ErrNoUndo)
	must(t, s.Execute())
	value, err := s.Preview()
	must(t, err)
	if value != 0 {
		t.Fatalf("empty preview=%d", value)
	}
	check(t, s, 0, false, true)
	must(t, s.Redo())
	check(t, s, 7, true, false)
	wantErr(t, s.Redo(), action.ErrNoRedo)
	if !slices.Equal(writes, []int{7, 0, 7}) {
		t.Fatalf("writes=%v", writes)
	}
}

func TestFailedBatchKeepsBothHistoryDirections(t *testing.T) {
	var writes []int
	s := counter(t, 2, func(n int) error { writes = append(writes, n); return nil })
	invalid := errors.New("invalid change")
	must(t, s.Register("reject", func(n *int, _ int) error { *n = 999; return invalid }))
	must(t, s.Execute(add(1)))
	must(t, s.Execute(add(2)))
	must(t, s.Undo())
	for name, cause := range map[string]error{"unknown": action.ErrUnknown, "reject": invalid} {
		batch := []action.Call[int]{add(77), {Name: name}, add(88)}
		v, err := s.Preview(batch...)
		wantErr(t, err, cause)
		if v != 0 {
			t.Fatalf("failed preview leaked %d", v)
		}
		wantErr(t, s.Execute(batch...), cause)
		check(t, s, 1, true, true)
	}
	if len(writes) != 3 {
		t.Fatalf("failed batch persisted: %v", writes)
	}
	must(t, s.Redo())
	check(t, s, 3, true, false)
}

func TestPersistenceFailureAndBranching(t *testing.T) {
	unavailable := errors.New("storage unavailable")
	var fail bool
	var attempts []int
	s := counter(t, 2, func(n int) error {
		attempts = append(attempts, n)
		if fail {
			return unavailable
		}
		return nil
	})
	must(t, s.Execute(add(1)))
	must(t, s.Execute(add(2)))
	must(t, s.Undo())
	fail = true
	wantErr(t, s.Execute(add(7), add(8)), unavailable)
	check(t, s, 1, true, true)
	wantErr(t, s.Undo(), unavailable)
	check(t, s, 1, true, true)
	wantErr(t, s.Redo(), unavailable)
	check(t, s, 1, true, true)
	fail = false
	must(t, s.Undo())
	must(t, s.Redo())
	must(t, s.Redo())
	must(t, s.Undo())
	must(t, s.Execute(add(4)))
	check(t, s, 5, true, false)
	wantErr(t, s.Redo(), action.ErrNoRedo)
	must(t, s.Undo())
	check(t, s, 1, true, true)
	want := []int{1, 3, 1, 16, 0, 3, 0, 1, 3, 1, 5, 1}
	if !slices.Equal(attempts, want) {
		t.Fatalf("persistence attempts=%v, want %v", attempts, want)
	}
}

func TestHistoryLimit(t *testing.T) {
	s := counter(t, 2, nil)
	for range 5 {
		must(t, s.Execute(add(1)))
	}
	must(t, s.Undo())
	must(t, s.Undo())
	check(t, s, 3, false, true)
	wantErr(t, s.Undo(), action.ErrNoUndo)
	must(t, s.Redo())
	must(t, s.Redo())
	check(t, s, 5, true, false)
	for _, limit := range []int{0, -1} {
		writes := 0
		s := counter(t, limit, func(int) error { writes++; return nil })
		must(t, s.Execute(add(2)))
		check(t, s, 2, false, false)
		wantErr(t, s.Undo(), action.ErrNoUndo)
		wantErr(t, s.Redo(), action.ErrNoRedo)
		if writes != 1 {
			t.Fatalf("limit=%d writes=%d", limit, writes)
		}
	}
}

func TestStateIsolation(t *testing.T) {
	type state struct{ Items []int }
	initial := state{[]int{1}}
	var drafts []*state
	var persisted []state
	s := action.New[state, []int](initial,
		func(v state) state { return state{slices.Clone(v.Items)} },
		func(v state) error {
			persisted = append(persisted, v)
			v.Items[0] = -1
			return nil
		}, 2)
	initial.Items[0] = -2
	must(t, s.Register("replace", func(v *state, arg []int) error {
		v.Items = slices.Clone(arg)
		drafts = append(drafts, v)
		return nil
	}))
	must(t, s.Register("increment", func(v *state, _ []int) error {
		v.Items[0]++
		drafts = append(drafts, v)
		return nil
	}))
	args := []int{5}
	batch := []action.Call[[]int]{{Name: "replace", Args: args}, {Name: "increment"}}
	p, err := s.Preview(batch...)
	must(t, err)
	p.Items[0] = -3
	if drafts[1].Items[0] != 6 || args[0] != 5 {
		t.Fatal("preview aliases a draft or argument")
	}
	must(t, s.Execute(batch...))
	if args[0] != 5 || len(persisted) != 1 {
		t.Fatal("batch mutated its argument or saved more than once")
	}
	args[0] = -4
	for _, d := range drafts {
		d.Items[0] = -5
	}
	persisted[0].Items[0] = -6
	s.Snapshot().Items[0] = -7
	if s.Snapshot().Items[0] != 6 {
		t.Fatal("committed state aliases an external reference")
	}
	must(t, s.Undo())
	if s.Snapshot().Items[0] != 1 {
		t.Fatal("undo state aliases initial or persistence input")
	}
	must(t, s.Redo())
	if s.Snapshot().Items[0] != 6 {
		t.Fatal("redo state aliases persistence input")
	}
	failed := errors.New("failed")
	must(t, s.Register("reject", func(v *state, _ []int) error { v.Items[0] = 123; return failed }))
	wantErr(t, s.Execute(action.Call[[]int]{Name: "reject"}), failed)
	if s.Snapshot().Items[0] != 6 || len(persisted) != 3 {
		t.Fatal("failed change escaped the draft")
	}
}

func TestCallbackReentry(t *testing.T) {
	var s *action.Session[int, int]
	inspect := func() {
		check(t, s, 0, false, false)
		wantErr(t, s.Execute(add(2)), action.ErrBusy)
		wantErr(t, s.Undo(), action.ErrBusy)
		wantErr(t, s.Redo(), action.ErrBusy)
		wantErr(t, s.Register("nested", nil), action.ErrBusy)
		_, err := s.Preview(add(2))
		wantErr(t, err, action.ErrBusy)
	}
	s = counter(t, 1, func(int) error { inspect(); return nil })
	must(t, s.Register("inspect", func(n *int, _ int) error {
		*n = 5
		inspect()
		return nil
	}))
	must(t, s.Execute(action.Call[int]{Name: "inspect"}))
	check(t, s, 5, true, false)
}

func TestBatchCloneCount(t *testing.T) {
	copies := 0
	s := action.New[int, int](0, func(n int) int { copies++; return n }, func(int) error { return nil }, 1)
	must(t, s.Register("add", func(n *int, amount int) error { *n += amount; return nil }))
	calls := make([]action.Call[int], 1000)
	for i := range calls {
		calls[i] = add(1)
	}
	copies = 0
	n, err := s.Preview(calls...)
	must(t, err)
	if n != len(calls) || copies != 2 {
		t.Fatalf("preview=%d deep copies=%d, want %d and 2", n, copies, len(calls))
	}
	copies = 0
	must(t, s.Execute(calls...))
	if copies != 3 {
		t.Fatalf("commit made %d deep copies, want 3 including persistence", copies)
	}
	check(t, s, len(calls), true, false)
}
