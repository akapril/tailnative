package tailnative

import "testing"

func TestNestedPickerPreservesFormAndMobileAnchor(t *testing.T) {
	r, err := ParseHTML(`<div class="p-4"><div class="gap-3">
 <button id="open" class="h-10">Select</button>
 <div overlay="popover" portal="root" anchor="open" class="w-72 h-56"><button id="item">Item</button></div>
 <input id="after" class="h-10"/></div><span>Last</span></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	Layout(r, 360, 580)
	if len(r.Children) != 3 || len(r.Children[0].Children) != 2 || r.Children[0].Children[1].Y != 52 || r.Children[1].Y != 108 {
		t.Fatal("dropdown changed form layout")
	}
	n := r.Children[2]
	if n.Overlay != "popover" || n.X != 16 || n.Y != 64 || n.W != 288 || n.H != 224 {
		t.Fatalf("wrong position: %+v", n)
	}
}

func TestPortalInsideDialog(t *testing.T) {
	h, err := New("Picker", 520, 640).Headless(`<div>
 <button id="other"/>
 <div overlay="dialog" class="w-96 h-96 p-4">
 <div><input id="inside" class="h-10"/>
 <div portal="root" overlay="popover" anchor="inside" id="picker" class="w-64 h-32"><button id="pick"/></div></div>
 </div>
 <div overlay="toast" class="h-10"/>
 </div>`, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	n := h.Find("picker")
	if n == nil || h.Find("pick") == nil || h.Find("other") != nil || h.Find("inside") == nil || h.Root().Children[3] != n || n.X != 84 || n.Y != 192 {
		t.Fatalf("modal dropdown is not visible, anchored or usable: %+v", n)
	}
}

func TestPortalValidationAndVisibility(t *testing.T) {
	for _, markup := range []string{`<div portal="root"/>`, `<div><div portal="root"/></div>`, `<div><div portal="root" overlay="dialog"/></div>`, `<div><div overlay="popover" portal="missing" anchor="x"/></div>`, `<div><div overlay="popover" portal="root"/></div>`} {
		if _, err := ParseHTML(markup, false); err == nil {
			t.Errorf("accepted bad portal %s", markup)
		}
	}
	for _, attr := range []string{`class="hidden"`, `disabled="true"`, `class="opacity-0"`} {
		h, err := New("test", 320, 500).Headless(`<div><div `+attr+`><input id="a"/><div overlay="popover" anchor="a" portal="root"><button id="leaked"/></div></div></div>`, nil, false)
		if err != nil || h.Find("leaked") != nil || len(h.Root().Children) != 1 {
			t.Errorf("portal escaped %s: %v", attr, err)
		}
	}
}

func TestPickerInputKeys(t *testing.T) {
	a := New("Select", 340, 600)
	var got string
	a.On("nav", func(e Event) { got = e.Value })
	h, err := a.Headless(`<div><input id="q" on:up="nav" on:down="nav" on:escape="nav"/><button id="b" on:up="nav"/></div>`, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	for _, k := range []string{"up", "down", "escape"} {
		if err = h.Send("q", k, Event{Value: k}); err != nil || got != k {
			t.Fatalf("event %s = %s %v", k, got, err)
		}
	}
	if h.Send("b", "up", Event{}) == nil {
		t.Fatal("accepted input shortcut on button")
	}
}

func TestPickerInScrollingDialogRetainsOwnership(t *testing.T) {
	h, err := New("Picker", 520, 640).Headless(`<div>
 <button id="behind"/>
 <div overlay="dialog" class="w-96 h-96">
   <div class="overflow-y-auto h-64">
     <button id="due" class="h-10"/>
     <div portal="root" overlay="popover" anchor="due" id="calendar" class="w-64 h-32"><button id="choose"/></div>
   </div>
 </div>
 </div>`, nil, false)
	if err != nil {
		t.Fatal(err)
	}
	panel := h.Find("calendar")
	if panel == nil || h.Find("choose") == nil || h.Find("behind") != nil {
		t.Fatal("dialog must allow its own picker and block the page behind it")
	}
	if panel.X != 132 || panel.Y != 256 {
		t.Fatalf("unknown scroll offset should center the panel, got %v,%v", panel.X, panel.Y)
	}
}
