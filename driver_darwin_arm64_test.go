//go:build darwin && !ios && arm64 && !tailnative_web

package tailnative

import (
	"github.com/ebitengine/purego"
	"runtime"
	"testing"
)

func TestCanPatchScrollLayerTransition(t *testing.T) {
	unstyled, err := ParseHTML(`<div class="overflow-y-auto"><p>a</p></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	styled, err := ParseHTML(`<div class="overflow-y-auto bg-white border rounded-xl"><p>a</p></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	b := &widgetBinding{node: unstyled, kids: []*widgetBinding{{node: unstyled.Children[0]}}}
	if canPatch(b, styled) {
		t.Fatal("expected canPatch=false when ScrollY transitions from unstyled to styled")
	}
	bStyled := &widgetBinding{node: styled, kids: []*widgetBinding{{node: styled.Children[0]}}}
	if !canPatch(bStyled, styled) {
		t.Fatal("expected canPatch=true when ScrollY stays styled")
	}
	if canPatch(bStyled, unstyled) {
		t.Fatal("expected canPatch=false when ScrollY transitions from styled to unstyled")
	}
	if !hasLayerStyle(styled.Style) || hasLayerStyle(unstyled.Style) {
		t.Fatalf("hasLayerStyle mismatch: styled=%v unstyled=%v", hasLayerStyle(styled.Style), hasLayerStyle(unstyled.Style))
	}
}

func TestCanPatchVirtualScroll(t *testing.T) {
	big := &Node{Tag: "div", Style: Style{ScrollY: true}, Children: make([]*Node, virtualScrollThreshold+10)}
	for i := range big.Children {
		big.Children[i] = &Node{Tag: "span", Text: "row"}
	}
	b := &widgetBinding{node: big, virtual: true, kids: make([]*widgetBinding, len(big.Children))}
	if !canPatch(b, big) {
		t.Fatal("expected virtual scroll node with nil unmounted kids to stay patchable")
	}
	small := &Node{Tag: "div", Style: Style{ScrollY: true}, Children: big.Children[:5]}
	if canPatch(b, small) {
		t.Fatal("expected virtual -> non-virtual transition to require remount")
	}
}

func TestDarwinThemeNotifications(t *testing.T) {
	var events string
	app := New("test", 240, 160).OnThemeChange(func(dark bool) {
		if dark {
			events += "D"
		} else {
			events += "L"
		}
	})
	h := &darwinHost{host: app}
	for _, mode := range []string{"dark", "dark", "light", "light", "dark"} {
		h.cfg.darkMode = mode
		h.themePending = true
		h.syncTheme()
		if h.themePending || h.dark != (mode == "dark") {
			t.Fatalf("mode %s was not applied", mode)
		}
	}
	if events != "LD" {
		t.Fatalf("theme events %q, want LD", events)
	}
}

func TestDarwinThemePatchCompatibility(t *testing.T) {
	for _, tc := range []struct {
		tag        string
		compatible bool
	}{
		{"input", true}, {"textarea", true}, {"progress", true},
		{"span", false}, {"button", false},
	} {
		plain := &Node{Tag: tc.tag}
		styled := &Node{Tag: tc.tag, Style: Style{Bg: Color{Set: true}}}
		if canPatch(&widgetBinding{node: plain}, styled) != tc.compatible ||
			canPatch(&widgetBinding{node: styled}, plain) != tc.compatible {
			t.Errorf("unexpected theme patch compatibility for %s", tc.tag)
		}
	}
}

// A search result count change must not replace the search field or a sibling
// editor. Keep this test independent of an AppKit window and a display server.
func TestDarwinBranchChangeRetainsParent(t *testing.T) {
	old := &Node{Tag: "div", Children: []*Node{{Tag: "input", ID: "query"}, {Tag: "div", Key: "row"}}}
	b := &widgetBinding{node: old, kids: []*widgetBinding{{node: old.Children[0]}, {node: old.Children[1]}}}
	next := &Node{Tag: "div", Children: []*Node{{Tag: "input", ID: "query"}}}
	if !canPatch(b, next) {
		t.Fatal("removing a sibling forced a parent remount")
	}
	field := b.kids[0]
	h := &darwinHost{}
	h.patch(b, next)
	if len(b.kids) != 1 || b.kids[0] != field {
		t.Fatal("lost search binding")
	}
}

func TestDarwinKeyedBranchesReuseSurvivingBindings(t *testing.T) {
	old := &Node{Tag: "div", Children: []*Node{{Tag: "div", Key: "a"}, {Tag: "div", Key: "b"}, {Tag: "div", Key: "c"}}}
	a, b, c := &widgetBinding{node: old.Children[0]}, &widgetBinding{node: old.Children[1]}, &widgetBinding{node: old.Children[2]}
	root := &widgetBinding{node: old, kids: []*widgetBinding{a, b, c}}
	next := &Node{Tag: "div", Children: []*Node{{Tag: "div", Key: "c"}, {Tag: "div", Key: "a"}}}
	if !canPatch(root, next) {
		t.Fatal("keyed child changes should be local")
	}
	h := &darwinHost{}
	h.patch(root, next)
	if len(root.kids) != 2 || root.kids[0] != c || root.kids[1] != a || c.node != next.Children[0] || a.node != next.Children[1] {
		t.Fatal("surviving children lost their bindings")
	}
}

func TestDarwinDisabledButtonRejectsPendingAction(t *testing.T) {
	calls := 0
	a := New("test", 240, 160).On("open", func(Event) { calls++ })
	a.tpl = "<div></div>"
	n := &Node{Tag: "button", Disabled: true, Events: map[string]string{"click": "open"}}
	h := &darwinHost{
		host:   a,
		tree:   &widgetBinding{node: &Node{Tag: "div"}},
		byView: map[id]*widgetBinding{1: {node: n, events: n.Events}},
	}
	h.handleAction(1, "click")
	if calls != 0 {
		t.Fatal("delivered action after button became disabled")
	}
}

func TestDarwinContextBindingChangesNativeButton(t *testing.T) {
	button := &Node{Tag: "button"}
	withMenu := &Node{Tag: "button", Events: map[string]string{"contextmenu": "open"}}
	renamed := &Node{Tag: "button", Events: map[string]string{"contextmenu": "more"}}
	if canPatch(&widgetBinding{node: button}, withMenu) || canPatch(&widgetBinding{node: withMenu}, button) {
		t.Fatal("changed the presence of a menu without replacing the button class")
	}
	if !canPatch(&widgetBinding{node: withMenu}, renamed) {
		t.Fatal("rebinding a menu should reuse its button")
	}
}

func TestDarwinContextDispatch(t *testing.T) {
	var events []Event
	a := New("test", 240, 160)
	record := func(e Event) { events = append(events, e) }
	a.On("left", record).On("right", record)
	a.tpl = "<div></div>"
	n := &Node{Tag: "button", Value: "file", Events: map[string]string{"click": "left", "contextmenu": "right"}}
	h := &darwinHost{
		host:   a,
		tree:   &widgetBinding{node: &Node{Tag: "div"}},
		byView: map[id]*widgetBinding{1: {node: n, events: n.Events}},
	}
	h.handleAction(1, "contextmenu")
	if h.root == nil {
		t.Fatal("menu action did not refresh")
	}
	h.handleAction(1, "click")
	n.Disabled = true
	h.handleAction(1, "contextmenu")
	if len(events) != 2 || events[0] != (Event{Name: "right", Value: "file"}) || events[1] != (Event{Name: "left", Value: "file"}) {
		t.Fatalf("unexpected button actions: %+v", events)
	}
}

func TestDarwinNavigationKeys(t *testing.T) {
	var got string
	record := func(e Event) { got = e.Name }
	a := New("test", 240, 160)
	h := darwinHost{host: a}
	a.OnKey("\uf700", record)
	for chars, key := range map[string]string{
		"\x1b": "escape", " ": "space", "J": "j", "\r": "enter", "\n": "enter", "\x03": "enter", "\uf700": "up", "\uf701": "down",
	} {
		got = ""
		a.OnKey(key, record)
		if !h.emitShortcut(chars) || got != key {
			t.Fatalf("shortcut %q forwarded as %q", chars, got)
		}
	}
	a.OnKeyWhen("up", func() bool { return false }, record)
	if !h.emitShortcut("\uf700") || got != "\uf700" {
		t.Fatal("inactive menu shadowed a previously registered raw key")
	}
	if h.emitShortcut("q") {
		t.Fatal("unregistered shortcut was consumed")
	}
}

func TestDarwinOverlayCompatibility(t *testing.T) {
	plain := &Node{Tag: "div"}
	menu := &Node{Tag: "div", Overlay: "menu"}
	modal := &Node{Tag: "div", Overlay: "dialog"}
	if canPatch(&widgetBinding{node: plain}, menu) || canPatch(&widgetBinding{node: menu}, modal) {
		t.Fatal("changes to stacking role should remount the view")
	}
	if !canPatch(&widgetBinding{node: menu}, menu) {
		t.Fatal("unchanged menu should retain its native view")
	}
}

func TestDarwinButtonOpacityAcrossModal(t *testing.T) {
	n := &Node{Tag: "button", Disabled: true}
	if darwinAlpha(n) != 0.5 {
		t.Fatal("disabled button should be dimmed")
	}
	n.Disabled = false
	if darwinAlpha(n) != 1 {
		t.Fatal("closing a dialog left its trigger dimmed")
	}
	n.Style = Style{HasOpacity: true, Opacity: 0}
	n.Disabled = true
	if darwinAlpha(n) != 0 {
		t.Fatal("disabling a button made a transparent control visible")
	}
}

func TestDarwinOverlayFollowsInPlaceLayout(t *testing.T) {
	root, err := ParseHTML(`<div><div overlay="dialog" class="w-20 h-10"/></div>`, false)
	if err != nil {
		t.Fatal(err)
	}
	Layout(root, 320, 180)
	panel := root.Children[0]
	b := &widgetBinding{node: panel, frame: rect{120, 70, 80, 40}}
	Layout(root, 240, 140)
	if b.frame.x != 120 || b.frame.y != 70 {
		t.Fatal("layout discarded the mounted frame before patching")
	}
	h := darwinHost{}
	h.patch(b, panel)
	if b.frame != (rect{80, 50, 80, 40}) {
		t.Fatalf("frame after resize: %+v", b.frame)
	}
}

func TestDarwinInputCommands(t *testing.T) {
	b := &widgetBinding{node: &Node{Tag: "input"}, events: map[string]string{
		"up": "prev", "down": "next", "escape": "dismiss", "submit": "commit",
	}}
	for cmd, want := range map[string]string{
		"moveUp:": "prev", "moveDown:": "next", "cancelOperation:": "dismiss",
		"insertNewline:": "commit", "moveUpAndModifySelection:": "", "moveLeft:": "",
	} {
		if got := b.inputAction(selector(cmd), false, 0); got != want {
			t.Fatalf("%s routed to %q instead of %q", cmd, got, want)
		}
		if got := b.inputAction(selector(cmd), true, 0); got != "" {
			t.Fatalf("%s intercepted marked text", cmd)
		}
	}
	// Cocoa also translates Control-N and Control-P to moveDown: and moveUp:.
	for _, flags := range []uintptr{1 << 17, 1 << 18, 1 << 19, 1 << 20} {
		if b.inputAction(selector("moveDown:"), false, flags) != "" {
			t.Fatal("intercepted a native editing shortcut")
		}
	}
	delete(b.events, "down")
	if b.inputAction(selector("moveDown:"), false, 0) != "" {
		t.Fatal("unbound key intercepted")
	}
	b.node.Disabled = true
	if b.inputAction(selector("moveUp:"), false, 0) != "" {
		t.Fatal("disabled input action")
	}
	b.node.Disabled = false
	b.node.Tag = "textarea"
	if b.inputAction(selector("moveUp:"), false, 0) != "" {
		t.Fatal("multiline action")
	}
}

func TestManagedScrollPatchesAcrossThreshold(t *testing.T) {
	small := &Node{Tag: "div", Style: Style{ScrollY: true}, Events: map[string]string{"scroll": "window"}}
	large := *small
	large.Children = make([]*Node, virtualScrollThreshold+1)
	b := &widgetBinding{node: small, events: small.Events}
	if !canPatch(b, &large) {
		t.Fatal("managed list must retain the clip when its row count crosses the threshold")
	}
	plain := *small
	plain.Events = nil
	if canPatch(b, &plain) {
		t.Fatal("removing the observer requires replacing its container")
	}
}

func TestDividerNativeClass(t *testing.T) {
	n := &Node{Tag: "div", Key: "same", Type: "split-x", Events: map[string]string{"drag": "resize"}}
	b := &widgetBinding{node: n, events: n.Events}
	if !canPatch(b, n) {
		t.Fatal("lost divider")
	}
	if canPatch(b, &Node{Tag: "div", Key: "same"}) {
		t.Fatal("divider requires a distinct class")
	}
}

func TestDividerFirstMouse(t *testing.T) {
	var h *darwinHost
	if h.acceptsDividerMouse(0) {
		t.Fatal("inactive host accepted mouse")
	}
	n := &Node{Tag: "div", Type: "split-y", Events: map[string]string{"drag": "move"}}
	h = &darwinHost{byView: map[id]*widgetBinding{1: {node: n}, 2: {node: &Node{Tag: "div"}}}}
	if !h.acceptsDividerMouse(1) || h.acceptsDividerMouse(2) || h.acceptsDividerMouse(3) {
		t.Fatal("only a live handle should accept the initial mouse event")
	}
	n.Disabled = true
	if h.acceptsDividerMouse(1) {
		t.Fatal("disabled handle")
	}
}

func TestModifiedShortcuts(t *testing.T) {
	app := New("shortcuts", 200, 200)
	h := darwinHost{host: app}
	got := ""
	for _, tc := range []struct {
		raw, key string
		flags    uintptr
	}{
		{"K", "cmd+k", 1 << 20},
		{"\uf700", "cmd+up", 1 << 20},
		{" ", "ctrl+alt+space", 1<<18 | 1<<19},
		{"A", "cmd+ctrl+alt+shift+a", darwinEditModifiers},
	} {
		app.OnKey(tc.key, func(ev Event) { got = ev.Name })
		if !h.emitModifiedShortcut(tc.raw, tc.flags) || got != tc.key {
			t.Fatal(tc.key, got)
		}
	}
	app.OnKey("s", func(ev Event) { t.Fatal("modified event dispatched as plain") })
	if h.emitModifiedShortcut("s", 1<<20) {
		t.Fatal("menu shortcut consumed")
	}
}

func TestDarwinDetachDropsClosedDocument(t *testing.T) {
	w1, w2 := &subWindow{}, &subWindow{data: make([]byte, 4096)}
	h := darwinHost{subWins: []*subWindow{w1, w2}}
	original := h.subWins
	h.detachSubWindow(w2)
	if len(h.subWins) != 1 || h.subWins[0] != w1 || original[1] != nil {
		t.Fatal("closed document retained by the secondary window list")
	}
}

func TestDarwinDynamicStylesHaveBoundedOwnership(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		t.Fatal(err)
	}
	pool := send(class("NSAutoreleasePool"), "new")
	defer send(pool, "drain")
	for i := 0; i < 1024; i++ {
		if nsColor(Color{R: float64(i) / 1024, B: 1, A: 1, Set: true}) == 0 || makeFont(10+float64(i)/64, 400, false) == 0 {
			t.Fatal("missing style after reaching the cache limit")
		}
	}
	if len(colorCache) > 512 || len(fontCache) > 128 {
		t.Fatalf("unbounded style cache with %d colors and %d fonts", len(colorCache), len(fontCache))
	}
}

func TestDarwinRebindImage(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		t.Fatal(err)
	}
	pool := send(class("NSAutoreleasePool"), "new")
	defer send(pool, "drain")
	view := send(send(class("NSImageView"), "alloc"), "initWithFrame:", rect{0, 0, 24, 24})
	defer release(view)
	h := &darwinHost{}
	b := &widgetBinding{view: view, node: &Node{Tag: "img"}}
	patch := func(src string) id { h.patch(b, &Node{Tag: "img", Src: src}); return send(view, "image") }
	first := patch("sf:star")
	if second := patch("sf:heart"); first == 0 || second == 0 || first == second {
		t.Fatal("image not updated in place")
	}
	if patch("") != 0 || patch("sf:star") == 0 || patch("/nonexistent/tailnative.png") != 0 {
		t.Fatal("stale image after empty or invalid source")
	}
}
