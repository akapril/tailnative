package mobile_test

import (
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/canvas"
	"github.com/akapril/tailnative/widgets"
)

func TestMobileCanvas(t *testing.T) {
	const tpl = `<div><ui-canvas id="graph" data=".Scene" class="h-40"/><canvas id="blank" /></div>`
	s := canvas.Scene{Width: 100, Height: 50}
	s.Rect(2, 3, 20, 12, 0xaabbcc)
	s.Ellipse(25, 10, 9, 9, 0x114455)
	text, _ := s.Encode()
	v := struct{ Scene string }{text}
	h, err := tn.New("graph", 360, 740).TemplateCompiler(widgets.All().Compile).Headless(tpl, &v, false)
	if err != nil {
		t.Fatal(err)
	}
	frame := mobileFrames(t, h)
	a := frame()
	if it := a["graph"]; it.Value != text || it.Tag != "canvas" || it.W != 360 || it.H != 160 || a["blank"].H != 144 {
		t.Fatal(it)
	}
	s.Line(0, 0, 90, 30, 2, 0x001122)
	v.Scene, _ = s.Encode()
	b := frame()["graph"]
	if a["graph"].ID != b.ID || b.Value != v.Scene {
		t.Fatal("scene patch")
	}
	v.Scene = ""
	if got := frame()["graph"]; got.ID != b.ID || got.Value != "" {
		t.Fatal("did not clear")
	}
	if _, err := tn.ParseHTML(`<canvas><button>bad</button></canvas>`, false); err == nil {
		t.Fatal("non-leaf canvas")
	}
}
