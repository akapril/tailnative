package tailnative

import "testing"

func TestRouterStackLifecycle(t *testing.T) {
	var actions []string
	var paths []string
	r := NewRouter(Route{Path: "/", Title: "Home"}).OnChange(func(cur Route, action string) {
		actions = append(actions, action)
		paths = append(paths, cur.Path)
	})

	if r.Depth() != 1 || r.CanPop() {
		t.Fatalf("unexpected initial state: depth=%d canPop=%v", r.Depth(), r.CanPop())
	}
	if _, ok := r.Pop(); ok {
		t.Fatal("expected Pop at root to return false")
	}

	r.Push(Route{Path: "/note", Title: "Note", Params: map[string]string{"id": "42"}})
	if r.Depth() != 2 || !r.CanPop() || r.Current().Params["id"] != "42" {
		t.Fatalf("unexpected state after push: %+v", r.Current())
	}

	r.Replace(Route{Path: "/edit", Title: "Edit"})
	if r.Depth() != 2 || r.Current().Path != "/edit" {
		t.Fatalf("unexpected state after replace: %+v", r.Current())
	}

	cur, ok := r.Pop()
	if !ok || cur.Path != "/" || r.Depth() != 1 {
		t.Fatalf("unexpected state after pop: cur=%+v ok=%v depth=%d", cur, ok, r.Depth())
	}

	r.Push(Route{Path: "/settings"})
	r.Push(Route{Path: "/about"})
	r.Reset(Route{Path: "/home"})
	if r.Depth() != 1 || r.Current().Path != "/home" {
		t.Fatalf("unexpected state after reset: %+v", r.Current())
	}

	want := []string{"push", "replace", "pop", "push", "push", "reset"}
	if len(actions) != len(want) {
		t.Fatalf("actions=%v want=%v", actions, want)
	}
	for i := range want {
		if actions[i] != want[i] {
			t.Fatalf("actions[%d]=%q want=%q", i, actions[i], want[i])
		}
	}
}
