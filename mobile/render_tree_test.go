package mobile

import (
	"testing"

	tn "github.com/akapril/tailnative"
)

func TestRenderTree(t *testing.T) {
	var s Session
	if _, err := s.RenderTree(nil); err == nil {
		t.Fatal("accepted nil tree")
	}
	frame := func(src string) (string, error) {
		root, err := tn.ParseHTML(src, false)
		if err != nil {
			t.Fatal(err)
		}
		tn.Layout(root, 320, 480)
		return s.RenderTree(root)
	}
	const src = "<span>before</span>"
	full, err := frame(src)
	if err != nil || len(full) == 0 || full[0] != '{' {
		t.Fatal(full, err)
	}
	if _, err := frame(`<progress progress="NaN"/>`); err == nil {
		t.Fatal("encoded NaN")
	}
	if out, err := frame(src); err != nil || out != "" {
		t.Fatal("lost previous frame", out, err)
	}
	if out, err := frame("<span>after</span>"); err != nil || len(out) == 0 || out[0] != '[' {
		t.Fatal(out, err)
	}
	s.Reset()
	if out, err := frame(src); err != nil || len(out) == 0 || out[0] != '{' {
		t.Fatal(out, err)
	}
}
