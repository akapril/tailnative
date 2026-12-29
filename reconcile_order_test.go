package tailnative

import (
	"slices"
	"testing"
)

// Check the public, sequential application of PatchOps as well as the Go snapshot.
func TestReconcilerSequentialReplay(t *testing.T) {
	var orders []string
	var visit func(prefix, remain string)
	visit = func(prefix, remain string) {
		orders = append(orders, prefix)
		for i := range len(remain) {
			visit(prefix+remain[i:i+1], remain[:i]+remain[i+1:])
		}
	}
	visit("", "ABCD")
	mk := func(order string) *Node {
		n := &Node{Tag: "div"}
		for _, c := range order {
			n.Children = append(n.Children, &Node{Tag: "span", Key: string(c)})
		}
		return n
	}
	failures := 0
	for _, old := range orders {
		for _, next := range orders {
			var r Reconciler
			_, a := r.Reconcile(mk(old))
			ops, b := r.Reconcile(mk(next))
			var got, want []uint32
			for _, n := range a.Children {
				got = append(got, n.ID)
			}
			for _, n := range b.Children {
				want = append(want, n.ID)
			}
			for _, op := range ops {
				if op.Op == PatchMove || op.Op == PatchRemove {
					idx := slices.Index(got, op.ID)
					if idx < 0 {
						t.Fatalf("%s->%s missing ID %d", old, next, op.ID)
					}
					got = slices.Delete(got, idx, idx+1)
				}
				if op.Op == PatchMove || op.Op == PatchCreate {
					if op.Index < 0 || op.Index > len(got) {
						t.Fatalf("%s->%s bad index %d", old, next, op.Index)
					}
					got = slices.Insert(got, op.Index, op.ID)
				}
			}
			if !slices.Equal(got, want) {
				if failures == 0 {
					t.Logf("%s->%s got %v, want %v", old, next, got, want)
				}
				failures++
			}
		}
	}
	if failures > 0 {
		t.Errorf("%d / %d replay failures", failures, len(orders)*len(orders))
	}
}

func TestSingleMoveRotation(t *testing.T) {
	for _, order := range []string{"BCDEA", "EABCD", "BACDE"} {
		mk := func(s string) *Node {
			root := &Node{Tag: "div"}
			for _, ch := range s {
				root.Children = append(root.Children, &Node{Tag: "button", Key: string(ch)})
			}
			return root
		}
		var r Reconciler
		r.Reconcile(mk("ABCDE"))
		ops, _ := r.Reconcile(mk(order))
		if len(ops) != 1 || ops[0].Op != PatchMove {
			t.Fatal(order, ops)
		}
	}
}
