# Reversible actions and headless tests

Use the optional [`action.Session[S, A]`](../action/session.go) to share validation and undo behavior between a GUI and a CLI. `S` is the state type and `A` is the argument type. Register the same changes in both entry points, then build calls from button events or command-line arguments.

## Preview and commit a batch

Save this as `main.go` in a new directory inside the module and run `go run .`. The example queues two jobs. The persistence callback prints each state it would save.

```go
package main

import (
	"errors"
	"fmt"
	"log"
	"slices"

	"github.com/akapril/tailnative/action"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}

func main() {
	clone := func(jobs []string) []string { return slices.Clone(jobs) }
	persist := func(jobs []string) error {
		fmt.Println("save", jobs)
		return nil
	}
	s := action.New[[]string, string](nil, clone, persist, 20)
	check(s.Register("queue", func(jobs *[]string, name string) error {
		if name == "" {
			return errors.New("job name is required")
		}
		*jobs = append(*jobs, name)
		return nil
	}))

	batch := []action.Call[string]{
		{Name: "queue", Args: "build"},
		{Name: "queue", Args: "test"},
	}
	next, err := s.Preview(batch...)
	check(err)
	fmt.Println("preview", next, "committed", s.Snapshot())
	check(s.Execute(batch...))
	check(s.Undo())
	check(s.Redo())
}
```

```text
preview [build test] committed []
save [build test]
save []
save [build test]
```

`Preview` runs the changes in order on one draft. `Execute` runs them again against the current state and commits the batch as one undo step. If the second job has an empty name, the whole batch fails before saving. Undo and redo restore snapshots without running the changes again. A new commit clears redo. The last argument to `New` limits undo history. Set it to zero to disable history.

- **Copy state.** Supply a clone function that copies every mutable part of the state. Copying the slice is enough for strings. For nested maps, slices or pointers, copy their contents too. Treat arguments as read-only and copy mutable values before storing them in the draft.
- **Keep writes in `persist`.** Changes should only edit the draft and must never keep a reference to it. The optional persistence callback receives a separate copy before each commit, undo or redo. An error preserves the session state and history. Your storage code must prevent partial external writes. Pass `nil` for in-memory use.
- **Serialize access.** Keep the session on one goroutine or serialize all access externally, including reads. During a change or save, `Snapshot()` returns the last committed state. Nested operations return `action.ErrBusy`.

## Test a template binding without opening a window

Save this as `main_test.go` alongside the first example and run `go test .`. Use a dedicated app on one goroutine and leave it detached from a native host. [`App.Headless`](../headless.go) renders the first frame immediately. The final argument selects dark mode.

```go
package main

import (
	"testing"

	"github.com/akapril/tailnative"
)

func TestQueueButton(t *testing.T) {
	app := tailnative.New("Jobs", 320, 180)
	model := struct{ Job, Result string }{}
	app.On("edit", func(e tailnative.Event) { model.Job = e.Value })
	app.On("queue", func(e tailnative.Event) { model.Result = e.Value + " " + model.Job })

	const tpl = `<div>
	  <input id="job" value="{{.Job}}" on:change="edit" />
	  <button id="add" value="Queued" on:click="queue">Add</button>
	  <span id="result">{{.Result}}</span>
	</div>`
	h, err := app.Headless(tpl, &model, false)
	if err != nil {
		t.Fatal(err)
	}
	if err := h.Send("job", "change", tailnative.Event{Value: "build"}); err != nil {
		t.Fatal(err)
	}
	if err := h.Send("add", "click", tailnative.Event{}); err != nil {
		t.Fatal(err)
	}
	if node := h.Find("result"); node == nil || node.Text != "Queued build" {
		t.Fatalf("unexpected result %v", node)
	}
}
```

`Send` resolves the handler from the template and renders again. The input receives the supplied `Value`. The button gets `Queued` from its own `value` attribute. `Find` requires a unique, visible, enabled ID. Look up the node again after each render.

Call `Render()` after changing the model directly. If rendering fails, `Root()` still exposes the last successful layout and the model retains any edits. Use native tests for focus, hit testing, input methods and OS dialogs.
