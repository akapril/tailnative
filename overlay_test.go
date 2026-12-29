package tailnative

import "testing"

func TestOverlayPlacement(t *testing.T) {
	// An early panel must neither consume space nor be painted behind the page.
	r, err := ParseHTML(`<div class="p-5 gap-4">
	<div overlay="popover" anchor="open" class="w-40 h-20"/>
	<div class="flex-1 flex-row items-end justify-end p-2">
	<button class="w-20 h-8" id="open">Open</button></div></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	Layout(r, 400, 300)
	page, panel := r.Children[0], r.Children[1]
	if page.W != 360 || page.H != 260 || page.X != 20 || page.Y != 20 {
		t.Fatalf("page moved: %+v", page)
	}
	// Button top-left (292,240), right edge 372. Flip up and right-align.
	if panel.X != 212 || panel.Y != 152 || panel.W != 160 || panel.H != 80 {
		t.Fatalf("anchor: %+v", panel)
	}
	page.Style.ItemsEnd = false
	page.Style.JustifyEnd = false
	Layout(r, 400, 300)
	if panel.X != 28 || panel.Y != 68 {
		t.Fatalf("anchor after relayout: %+v", panel)
	}
	Layout(r, 128, 100)
	if panel.X < 8 || panel.X+panel.W > 120 || panel.Y < 8 || panel.Y+panel.H > 92 {
		t.Fatalf("out of bounds: %+v", panel)
	}
}

func TestToastAndMissingAnchor(t *testing.T) {
	r, err := ParseHTML(`<div><button id="b" on:click="go"/>
	<div overlay="toast" class="w-60 h-12"/>
	<div overlay="menu" anchor="missing" class="w-40"><button class="h-8">Click</button></div></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	Layout(r, 400, 320)
	b, n, p := r.Children[0], r.Children[1], r.Children[2]
	if b.Disabled || n.X != 80 || n.Y != 256 || p.X != 120 || p.Y != 144 || p.H != 32 {
		t.Fatalf("position or state: %+v %+v", n, p)
	}
}

func TestDialogBlocksOnlyBackground(t *testing.T) {
	data := struct{ Open bool }{}
	a := New("Dialog", 400, 300)
	a.On("open", func(e Event) {
		if e.Value != "record" {
			t.Errorf("payload: %+v", e)
		}
		data.Open = true
	})
	a.On("cancel", func(Event) { data.Open = false })
	h, err := a.Headless(`<div><div class="flex-1"><button id="b" value="record" on:contextmenu="open">Hello</button><input id="edit"/><button id="never" disabled="true"/></div>
	{{if .Open}}<div overlay="dialog" id="panel" class="w-64 h-40"><button id="x" on:click="cancel">Cancel</button></div>{{end}}</div>`, &data, false)
	if err != nil {
		t.Fatal(err)
	}
	if err = h.Send("b", "contextmenu", Event{Value: "fake"}); err != nil {
		t.Fatal(err)
	}
	p := h.Find("panel")
	if p == nil || p.X != 72 || p.Y != 70 || h.Find("edit") != nil || h.Find("b") != nil || !h.Root().Children[0].Children[0].Disabled {
		t.Fatal("dialog did not isolate its controls")
	}
	if err = h.Send("x", "click", Event{}); err != nil {
		t.Fatal(err)
	}
	if h.Find("b") == nil || h.Find("edit") == nil || h.Find("never") != nil || h.Find("panel") != nil {
		t.Fatal("background controls not restored")
	}
}

func TestOverlayMarkupValidation(t *testing.T) {
	for _, src := range []string{`<div overlay="dialog"/>`, `<div><div overlay="typo"/></div>`, `<div><div><div overlay="menu"/></div></div>`} {
		if _, err := ParseHTML(src, false); err == nil {
			t.Errorf("accepted %s", src)
		}
	}
}

func TestPanelReplacesDifferentNativeContainer(t *testing.T) {
	for _, key := range []string{"", "same"} {
		var r Reconciler
		render := func(kind string) uint32 {
			_, n := r.Reconcile(&Node{Tag: "div", Children: []*Node{{Tag: "div", Key: key, Overlay: kind}}})
			return n.Children[0].ID
		}
		base := render("")
		panel := render("menu")
		if base == panel || render("menu") != panel || render("dialog") == panel {
			t.Errorf("wrong container identity with key %q", key)
		}
	}
}

func TestModalAboveToast(t *testing.T) {
	root, err := ParseHTML(`<div><div overlay="dialog"/><div overlay="toast"/></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	Layout(root, 390, 240)
	if root.Children[1].Overlay != "dialog" || !root.Children[0].Disabled {
		t.Fatal("toast can obscure a modal action")
	}
}

func TestModalLeavesDecorativeDescendantsAlone(t *testing.T) {
	r, err := ParseHTML(`<div><div><div><span>Label</span><span on:click="follow">Link</span><input/></div></div><div overlay="dialog"/></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	Layout(r, 320, 480)
	group := r.Children[0].Children[0]
	if group.Disabled || group.Children[0].Disabled || !group.Children[1].Disabled || !group.Children[2].Disabled {
		t.Fatal("nested labels would accumulate disabled styling or leak events")
	}
}
