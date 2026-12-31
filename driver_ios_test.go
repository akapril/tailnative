//go:build ios && arm64 && !tailnative_web

package tailnative

import (
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"
)

// Objective-C classes survive repeated test runs. Keep the observer scoped to
// the current run instead of capturing the first run's views in the method.
var iosRemovalObserver func(iosID)

func TestIOSRemoveSubtreeAndReplaceRoot(t *testing.T) {
	const name = "TailNativeTestRemovalView"
	cls := objc.GetClass(name)
	if cls == 0 {
		var err error
		cls, err = objc.RegisterClass(name, objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
			{Cmd: iosSel("removeFromSuperview"), Fn: func(self iosID, cmd iosSEL) {
				iosRemovalObserver(self)
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	app := New("test", 300, 400)
	h := &iosHost{host: app, byView: map[iosID]*iosBinding{}, byNodeID: map[uint32]*iosBinding{}}
	bind := func(id uint32) *iosBinding {
		view := iosSend(iosID(cls), "new")
		t.Cleanup(func() { iosSend(view, "release") })
		b := &iosBinding{nodeID: id, view: view}
		h.byView[view], h.byNodeID[id] = b, b
		h.bindings = append(h.bindings, b)
		return b
	}
	root, sibling := bind(1), bind(2)
	h.rootID, h.rootView = root.nodeID, root.view
	tree := &ReconciledNode{ID: root.nodeID, Children: []*ReconciledNode{{ID: sibling.nodeID}}}
	var removed []iosID
	wantLive := 2
	iosRemovalObserver = func(view iosID) {
		removed = append(removed, view)
		if h.byView[view] != nil || len(h.byNodeID) != wantLive || len(h.byView) != wantLive || len(h.bindings) != wantLive {
			t.Error("stale bindings during native removal")
		}
	}
	t.Cleanup(func() { iosRemovalObserver = nil })
	for id := uint32(3); id < 33; id += 2 {
		field, editor := bind(id), bind(id+1)
		removed = nil
		h.applyIOSOps([]PatchOp{{Op: PatchRemove, ID: editor.nodeID}}, tree)
		if !slices.Equal(removed, []iosID{editor.view}) || h.byView[field.view] != nil ||
			h.byNodeID[field.nodeID] != nil || h.byNodeID[editor.nodeID] != nil ||
			!slices.Equal(h.bindings, []*iosBinding{root, sibling}) || h.byView[sibling.view] != sibling {
			t.Fatalf("incorrect cleanup after removing editor %d", id)
		}
	}
	// A hidden replacement needs no UIKit objects, so we can exercise the
	// real rerender branch with just our NSObject stand-ins.
	app.tpl = `<div class="hidden"></div>`
	wantLive = 0
	removed = nil
	if err := h.rerender(); err != nil {
		t.Fatal(err)
	}
	if !slices.Equal(removed, []iosID{root.view}) || len(h.byView)+len(h.byNodeID)+len(h.bindings) != 0 {
		t.Fatalf("replacement did not detach just the old root: %v", removed)
	}
}

type iosAppearanceRecorder struct {
	*App
	renders []bool
}

func (r *iosAppearanceRecorder) renderTree(dark bool) (*Node, error) {
	r.renders = append(r.renders, dark)
	return nil, nil
}

// Model a view that is also its own trait collection. This exercises the
// Objective-C reads without changing the system appearance or opening a window.
func iosTestView(t *testing.T, name string, style int) iosID {
	t.Helper()
	cls := objc.GetClass(name)
	if cls == 0 {
		var err error
		cls, err = objc.RegisterClass(name, objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
			{Cmd: iosSel("traitCollection"), Fn: func(self iosID, cmd iosSEL) iosID { return self }},
			{Cmd: iosSel("userInterfaceStyle"), Fn: func(self iosID, cmd iosSEL) int { return style }},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	view := iosSend(iosID(cls), "new")
	t.Cleanup(func() { iosSend(view, "release") })
	return view
}

func TestIOSAppearanceChanges(t *testing.T) {
	light := iosTestView(t, "TailNativeTestLightView", uiUserInterfaceStyleLight)
	dark := iosTestView(t, "TailNativeTestDarkView", uiUserInterfaceStyleDark)
	for _, mode := range []string{"auto", "light", "dark"} {
		t.Run(mode, func(t *testing.T) {
			var changes []bool
			app := New("test", 100, 100).OnThemeChange(func(dark bool) { changes = append(changes, dark) })
			rec := &iosAppearanceRecorder{App: app}
			h := iosHost{host: rec, cfg: windowConfig{darkMode: mode}, rootView: light}
			h.dark = h.detectDark()
			h.life.setTheme(rec, h.dark)
			if h.dark != (mode == "dark") {
				t.Fatalf("initial appearance dark=%v", h.dark)
			}
			for _, view := range []iosID{light, dark, dark, light, light} {
				h.rootView = view
				h.refreshAppearance(false)
			}
			var want []bool
			if mode == "auto" {
				want = []bool{true, false}
			}
			if !slices.Equal(changes, want) || !slices.Equal(rec.renders, want) {
				t.Fatalf("changes %v, renders %v, want both %v", changes, rec.renders, want)
			}
		})
	}
}

func TestIOSRootSafeAreaAcrossThemeChanges(t *testing.T) {
	h := iosHost{width: 390, height: 844, viewport: viewport{top: 47, bottom: 34}}
	const tpl = `<div class="bg-white dark:bg-slate-900"><p>Hello</p></div>`
	for i, dark := range []bool{false, false, true, true, false, true, false, false} {
		if i == 7 {
			h.viewport.top = 0
		}
		root, err := ParseHTML(tpl, dark)
		if err != nil {
			t.Fatal(err)
		}
		ops, rn := h.reconcileRoot(root)
		if rn.Node.Y != h.viewport.top || rn.Node.H != 844-h.viewport.top-34 || rn.Children[0].Node.Y != 0 {
			t.Fatalf("frame %d: root y=%v height=%v child y=%v", i, rn.Node.Y, rn.Node.H, rn.Children[0].Node.Y)
		}
		switch i {
		case 0:
			if len(ops) != 1 || ops[0].Op != PatchReplace {
				t.Fatalf("initial frame: %v", ops)
			}
		case 1, 3:
			if len(ops) != 0 {
				t.Fatalf("unchanged frame %d emitted %v", i, ops)
			}
		default:
			if len(ops) != 1 || ops[0].Op != PatchUpdate || ops[0].Node.Y != h.viewport.top {
				t.Fatalf("frame %d: want one root patch at y=%v, got %v", i, h.viewport.top, ops)
			}
		}
	}
}

func TestIOSViewportRotationAndDynamicType(t *testing.T) {
	defer SetTextMeasurer(nil)
	h := iosHost{}
	portrait := iosRect{w: 390, h: 844}
	landscape := iosRect{w: 844, h: 390}
	v := viewport{top: 47, bottom: 34, fontScale: 1}
	render := func() *ReconciledNode {
		root, err := ParseHTML(`<div><p class="text-sm">Hello</p></div>`, false)
		if err != nil {
			t.Fatal(err)
		}
		_, rn := h.reconcileRoot(root)
		return rn
	}
	if !h.setViewport(portrait, v) || h.setViewport(portrait, v) {
		t.Fatal("duplicate layout should not trigger a render")
	}
	first := render().Children[0]
	epoch := measurerEpoch
	v = viewport{left: 47, right: 23, bottom: 21, fontScale: 1}
	if !h.setViewport(landscape, v) || epoch != measurerEpoch {
		t.Fatal("rotation should relayout without resetting the text cache")
	}
	rotated := render()
	if r := rotated.Node; r.X != 47 || r.Y != 0 || r.W != 774 || r.H != 369 || rotated.Children[0].Node.X != 0 {
		t.Fatalf("incorrect safe area: %+v", r)
	}
	v.fontScale = 1.5
	if !h.setViewport(landscape, v) || h.setViewport(landscape, v) || measurerEpoch != epoch+1 {
		t.Fatal("a new font scale should invalidate the cache exactly once")
	}
	// Host tests run without UIKit. Use the fallback for the layout itself.
	SetTextMeasurer(nil)
	scaled := render().Children[0]
	if scaled.ID != first.ID || scaled.Node.Style.FontSize != first.Node.Style.FontSize*1.5 || scaled.Node.H <= first.Node.H {
		t.Fatalf("expected scaled text on the same binding: %+v", scaled)
	}
}

func TestIOSButtonEventsAndModalPlacement(t *testing.T) {
	var got []string
	a := New("Menu", 390, 844)
	for _, k := range []string{"select", "more"} {
		a.On(k, func(e Event) { got = append(got, e.Name+"="+e.Value) })
	}
	h := &iosHost{host: a, width: 390, height: 844, viewport: viewport{top: 47, bottom: 34}}
	b := &iosBinding{node: &Node{Tag: "button", Value: "row"}, events: map[string]string{"click": "select", "contextmenu": "more"}}
	h.byView = map[iosID]*iosBinding{8: b}
	h.handleButton(8, "contextmenu")
	h.handleButton(8, "click")
	b.node.Disabled = true
	h.handleButton(8, "contextmenu")
	h.handleButton(8, "click")
	if !slices.Equal(got, []string{"more=row", "select=row"}) {
		t.Fatalf("stale or disabled action: %v", got)
	}
	root, err := ParseHTML(`<div><textarea/><div overlay="dialog" class="w-80 h-40"/></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	_, rn := h.reconcileRoot(root)
	if rn.Node.Y != 47 || rn.Children[1].Node.Y != 301.5 || !rn.Children[0].Node.Disabled {
		t.Fatalf("modal placement or disabled: %+v", rn.Children)
	}
}

// Capture the patch on an Objective-C receiver without mounting a UIKit window.
var iosImageUpdate func(iosID)

func TestIOSClearReusedImage(t *testing.T) {
	const name = "TailNativeTestReusedImage"
	cls := objc.GetClass(name)
	if cls == 0 {
		var err error
		cls, err = objc.RegisterClass(name, objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
			{Cmd: iosSel("setImage:"), Fn: func(self iosID, cmd iosSEL, img iosID) { iosImageUpdate(img) }},
			{Cmd: iosSel("setTintColor:"), Fn: func(self iosID, cmd iosSEL, tint iosID) {}},
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	view := iosSend(iosID(cls), "new")
	defer iosSend(view, "release")
	count := 0
	iosImageUpdate = func(img iosID) {
		count++
		if img != 0 {
			t.Error("empty or missing source must clear the view")
		}
	}
	defer func() { iosImageUpdate = nil }()
	h := iosHost{}
	b := &iosBinding{view: view, node: &Node{Tag: "img", Src: "sf:star"}}
	h.patchIOSBinding(b, &Node{Tag: "img"})
	h.patchIOSBinding(b, &Node{Tag: "img"})
	if count != 1 {
		t.Fatalf("expected one clear, got %d", count)
	}
	h.patchIOSBinding(b, &Node{Tag: "img", Src: "/nonexistent/tailnative.png.absent"})
	if count != 2 {
		t.Fatalf("missing file must also clear the view, got %d updates", count)
	}
}

// Use a nil Objective-C target so the test can advance one main-loop turn at
// a time. TestSimulator checks the actual thread and UIKit callback delivery.
func TestIOSDispatchTurns(t *testing.T) {
	app := New("dispatch", 390, 844)
	rec := &iosAppearanceRecorder{App: app}
	h := &iosHost{host: rec}
	app.attachCallbacks(hostCallbacks{wake: h.wake})
	var order []string
	app.Dispatch(func() {
		order = append(order, "outer")
		app.Dispatch(func() { order = append(order, "nested") })
		order = append(order, "returned")
	})
	h.handleWake()
	if len(order) != 0 || len(rec.renders) != 0 {
		t.Fatal("dispatched before mount")
	}
	h.rootView = 1
	app.Update()
	app.Update()
	if len(order) != 0 || !h.wakeQueued {
		t.Fatal("wake ran synchronously or did not queue a frame")
	}
	h.handleWake()
	if !slices.Equal(order, []string{"outer", "returned"}) || !h.wakeQueued || len(rec.renders) != 1 {
		t.Fatalf("first turn: %v queued=%v renders=%d", order, h.wakeQueued, len(rec.renders))
	}
	h.handleWake()
	h.handleWake() // an empty wake should not trigger a render
	if !slices.Equal(order, []string{"outer", "returned", "nested"}) || h.wakeQueued || len(rec.renders) != 2 {
		t.Fatalf("next turn: %v queued=%v renders=%d", order, h.wakeQueued, len(rec.renders))
	}
}
