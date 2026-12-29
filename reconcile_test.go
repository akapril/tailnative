package tailnative

import "testing"

func mustLayout(t *testing.T, html string, dark bool) *Node {
	t.Helper()
	n, err := ParseHTML(html, dark)
	if err != nil {
		t.Fatalf("ParseHTML: %v", err)
	}
	Layout(n, 400, 600)
	return n
}

func TestReconcilerFirstAndNoop(t *testing.T) {
	var r Reconciler
	html := `<div class="flex flex-col gap-2 p-4"><span>Hello</span><button on:click="go">Go</button></div>`
	n1 := mustLayout(t, html, false)
	ops, rn1 := r.Reconcile(n1)
	if len(ops) != 1 || ops[0].Op != PatchReplace {
		t.Fatalf("expected single PatchReplace on first render, got %+v", ops)
	}
	if rn1 == nil || len(rn1.Children) != 2 || rn1.ID == 0 {
		t.Fatalf("unexpected root reconciled node: %+v", rn1)
	}

	n2 := mustLayout(t, html, false)
	ops2, rn2 := r.Reconcile(n2)
	if len(ops2) != 0 {
		t.Fatalf("expected 0 ops on identical render, got %+v", ops2)
	}
	if rn2.Children[0].ID != rn1.Children[0].ID || rn2.Children[1].ID != rn1.Children[1].ID {
		t.Fatalf("expected stable IDs on noop render")
	}
}

func TestReconcilerSingleTextUpdate(t *testing.T) {
	var r Reconciler
	_, rn1 := r.Reconcile(mustLayout(t, `<div class="flex flex-col gap-2 p-4"><span>0 calls</span><button on:click="go">Go</button></div>`, false))
	countID := rn1.Children[0].ID

	ops, _ := r.Reconcile(mustLayout(t, `<div class="flex flex-col gap-2 p-4"><span>1 calls</span><button on:click="go">Go</button></div>`, false))
	if len(ops) != 1 || ops[0].Op != PatchUpdate || ops[0].ID != countID {
		t.Fatalf("expected single PatchUpdate for ID %d, got %+v", countID, ops)
	}
	if ops[0].Node.Text != "1 calls" {
		t.Fatalf("expected updated text '1 calls', got %q", ops[0].Node.Text)
	}
}

func TestReconcilerKeyedReorderInsertRemove(t *testing.T) {
	var r Reconciler
	_, rn1 := r.Reconcile(mustLayout(t, `<div class="flex flex-col gap-1">
		<span key="a">A</span>
		<span key="b">B</span>
		<span key="c">C</span>
	</div>`, false))
	idA := rn1.Children[0].ID
	idB := rn1.Children[1].ID
	idC := rn1.Children[2].ID

	// Remove b, reorder c before a, insert d.
	ops, rn2 := r.Reconcile(mustLayout(t, `<div class="flex flex-col gap-1">
		<span key="c">C</span>
		<span key="a">A</span>
		<span key="d">D</span>
	</div>`, false))

	if len(rn2.Children) != 3 {
		t.Fatalf("expected 3 children, got %d", len(rn2.Children))
	}
	if rn2.Children[0].ID != idC || rn2.Children[1].ID != idA {
		t.Fatalf("expected keyed IDs preserved (C=%d, A=%d), got %d, %d", idC, idA, rn2.Children[0].ID, rn2.Children[1].ID)
	}

	var sawRemoveB, sawCreateD, sawMove bool
	for _, op := range ops {
		if op.Op == PatchRemove && op.ID == idB {
			sawRemoveB = true
		}
		if op.Op == PatchCreate && op.Node.Key == "d" {
			sawCreateD = true
		}
		if op.Op == PatchMove && op.ID == idA {
			sawMove = true
		}
	}
	if !sawRemoveB || !sawCreateD || !sawMove {
		t.Fatalf("expected remove(b), create(d), move(a); got %+v", ops)
	}
}

func TestReconcilerTagSwapAndHidden(t *testing.T) {
	var r Reconciler
	_, rn1 := r.Reconcile(mustLayout(t, `<div><span>txt</span><span class="hidden">hide</span></div>`, false))
	if len(rn1.Children) != 1 {
		t.Fatalf("expected hidden child excluded, got %d", len(rn1.Children))
	}
	oldID := rn1.Children[0].ID

	ops, rn2 := r.Reconcile(mustLayout(t, `<div><button>btn</button></div>`, false))
	if rn2.Children[0].ID == oldID {
		t.Fatalf("expected new ID when tag changes span -> button")
	}
	var sawRemove, sawCreate bool
	for _, op := range ops {
		if op.Op == PatchRemove && op.ID == oldID {
			sawRemove = true
		}
		if op.Op == PatchCreate && op.Node.Tag == "button" {
			sawCreate = true
		}
	}
	if !sawRemove || !sawCreate {
		t.Fatalf("expected remove+create on tag swap, got %+v", ops)
	}
}

func TestRetainedNodeIDs(t *testing.T) {
	var r Reconciler
	page := func(key string) *Node {
		return mustLayout(t, `<div><button key="stay">Save</button><div key="`+key+`"><div><input/></div></div></div>`, false)
	}
	ops, prev := r.Reconcile(page("a"))
	if retainedNodeIDs(ops, prev) != nil || retainedNodeIDs(nil, prev) != nil {
		t.Fatal("unexpected removal scan on initial mount or no-op")
	}
	for i := 0; i < 50; i++ {
		ops, root := r.Reconcile(page([]string{"b", "a"}[i%2]))
		ids := retainedNodeIDs(ops, root)
		old, fresh := prev.Children[1], root.Children[1]
		if len(ids) != 5 || !ids[prev.ID] || !ids[prev.Children[0].ID] ||
			!ids[fresh.ID] || !ids[fresh.Children[0].ID] || !ids[fresh.Children[0].Children[0].ID] ||
			ids[old.ID] || ids[old.Children[0].Children[0].ID] {
			t.Fatalf("invalid retained IDs after switch %d: %v", i, ids)
		}
		prev = root
	}
	ops, root := r.Reconcile(nil)
	if ids := retainedNodeIDs(ops, root); ids == nil || len(ids) != 0 {
		t.Fatalf("unmount must discard every ID, got %#v", ids)
	}
}

func TestInputModeMountIdentity(t *testing.T) {
	for _, root := range []bool{false, true} {
		var r Reconciler
		render := func(mode string) uint32 {
			n := &Node{Tag: "input", Key: "value", Type: mode}
			if !root {
				n = &Node{Tag: "div", Children: []*Node{n}}
			}
			_, rn := r.Reconcile(n)
			if !root {
				rn = rn.Children[0]
			}
			return rn.ID
		}
		start := render("text")
		if render("") != start {
			t.Fatal("ordinary edit should preserve its identity")
		}
		secret := render("password")
		if start == secret || render("password") != secret || render("text") == secret {
			t.Fatal("native field reused across secure and plain modes")
		}
	}
}
