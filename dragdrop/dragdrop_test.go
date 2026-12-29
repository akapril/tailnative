package dragdrop

import "testing"

func TestLifecycle(t *testing.T) {
	var s State
	p := Pair{"一", "二"}
	if !s.Hover("一\n二") || s.Hover("一\n二") || s.Over() != p {
		t.Fatal("hover")
	}
	if !s.Hover("一\n") || s.Over() != (Pair{}) {
		t.Fatal("leave")
	}
	if got, ok := s.Drop("一\n二"); !ok || got != p {
		t.Fatal("quick drop")
	}
	s.Hover("一\n二")
	s.Accept = func(p Pair) bool { return p.Target == "ok" }
	for _, bad := range []string{"一\n二", "no target", "\ntwo", "one\ntwo\nthree", "x\ry\nok", "x\n"} {
		if _, ok := s.Drop(bad); ok || s.Over() != (Pair{}) {
			t.Fatal(bad)
		}
	}
	if _, ok := s.Drop("one\nok"); !ok {
		t.Fatal("accepted")
	}
}
