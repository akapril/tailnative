package widgets_test

import (
	"testing"

	tn "github.com/akapril/tailnative"
	"github.com/akapril/tailnative/component"
	"github.com/akapril/tailnative/splitpane"
	"github.com/akapril/tailnative/widgets"
)

func TestSplitLayoutAndEvents(t *testing.T) {
	for _, axis := range []string{"x", "y"} {
		p, _ := splitpane.New(splitpane.Config{Axis: axis, Initial: 250, Min: 100, MinSecond: 200})
		d := struct{ Split splitpane.View }{p.View()}
		a := tn.New("Split", 650, 650).TemplateCompiler(component.Library{widgets.SplitPane()}.Compile)
		a.On("adjust", func(e tn.Event) { p.Action(e.Value); d.Split = p.View() })
		const tpl = `<div><ui-split-pane id="s" on:drag="adjust"><slot name="first"><input id="entry"/></slot><slot name="second"><button id="ok" on:drag="adjust">Go</button></slot></ui-split-pane></div>`
		h, err := a.Headless(tpl, &d, false)
		if err != nil {
			t.Fatal(err)
		}
		check := func(size float64) {
			t.Helper()
			l, grip, r := h.Find("s-first"), h.Find("s-divider"), h.Find("s-second")
			if l == nil || grip == nil || r == nil {
				t.Fatal("missing pane")
			}
			if axis == "x" {
				if l.W != size || grip.X != size || r.X != size+12 || r.X+r.W != h.Root().W || r.H != h.Root().H {
					t.Fatalf("x size %g got %g %g %g %g", size, l.W, grip.X, r.X, r.W)
				}
			} else if l.H != size || grip.Y != size || r.Y != size+12 || r.Y+r.H != h.Root().H || r.W != h.Root().W {
				t.Fatal("y size", size, l.H, grip.Y, r.Y, r.H)
			}
		}
		check(250)
		if h.Send("ok", "drag", tn.Event{Value: "120"}) == nil {
			t.Fatal("accepted button drag")
		}
		if err := h.Send("s-divider", "drag", tn.Event{Value: "900"}); err != nil {
			t.Fatal(err)
		}
		check(438)
		tn.Layout(h.Root(), 162, 162)
		check(50)
		tn.Layout(h.Root(), 650, 650)
		check(438)
		if err := h.Send("s-divider", "drag", tn.Event{Value: "0"}); err != nil {
			t.Fatal(err)
		}
		check(100)
		p.Action("toggle-first")
		d.Split = p.View()
		if err := h.Render(); err != nil || h.Find("entry") != nil || h.Find("s-divider") != nil || h.Find("s-second").H != 650 || h.Find("s-second").W != 650 {
			t.Fatal("collapsed first", err)
		}
		p.Action("toggle-second")
		d.Split = p.View()
		if err := h.Render(); err != nil || h.Find("ok") != nil || h.Find("s-divider") != nil || h.Find("s-first").W != 650 || h.Find("s-first").H != 650 {
			t.Fatal("collapsed second", err)
		}
	}
}
