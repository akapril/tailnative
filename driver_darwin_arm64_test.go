//go:build darwin && !ios && arm64 && !tailnative_web

package tailnative

import (
	"runtime"
	"strconv"
	"testing"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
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
	b := &widgetBinding{node: big, virtual: true}
	if !canPatch(b, big) {
		t.Fatal("expected virtual scroll node with no mounted rows to stay patchable")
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

func TestDarwinVirtualScrollPool(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		t.Fatal(err)
	}
	pool := send(class("NSAutoreleasePool"), "new")
	defer send(pool, "drain")
	// A real flipped document and clip, without a window or application run loop.
	flipped := class("TNTestScrollDocument")
	if flipped == 0 {
		cls, err := objc.RegisterClass("TNTestScrollDocument", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{
			{Cmd: selector("isFlipped"), Fn: func(self id, cmd sel) bool { return true }},
			{Cmd: selector("onScrollBounds:"), Fn: func(self id, cmd sel, notif id) {
				activeHost.handleScrollBounds(send(notif, "object"))
			}},
		})
		if err != nil {
			t.Fatal(err)
		}
		flipped = id(cls)
	}
	parent := send(send(flipped, "alloc"), "initWithFrame:", rect{0, 0, 240, 100})
	defer release(parent)
	h := &darwinHost{flippedClass: flipped, target: parent, byView: map[id]*widgetBinding{}, byClip: map[id]*widgetBinding{}}
	oldHost := activeHost
	activeHost = h
	defer func() { activeHost = oldHost }()
	list := func(start, end int) *Node {
		n := &Node{Tag: "div", W: 240, H: 100, Style: Style{ScrollY: true}}
		for i := start; i < end; i++ {
			key := strconv.Itoa(i)
			child := &Node{
				Tag: "button", Key: key, ID: "row" + key, Value: key, Text: "Row " + key,
				W: 200, H: 20, Y: float64((i - start) * 20),
				Events: map[string]string{"click": "action" + key}, Style: Style{FontSize: 12},
			}
			n.Children = append(n.Children, child)
		}
		return n
	}
	b := h.mount(parent, list(0, 200))
	clip := send(b.scrollView(), "contentView")
	top := func() float64 { return objc.Send[rect](clip, selector("bounds")).y }
	scroll := func(y float64) {
		send(clip, "scrollToPoint:", nsPoint{0, y})
		send(b.scrollView(), "reflectScrolledClipView:", clip)
	}
	initial := b.kids[0].view
	scroll(1007)
	if b.vFirst == 0 || len(b.kids) > 24 {
		t.Fatalf("unexpected mounted window %d + %d", b.vFirst, len(b.kids))
	}
	row := h.byView[initial]
	if row == nil || row.node.Key == "0" || row.events["click"] != "action"+row.node.Key || str(send(initial, "title")) != "Row "+row.node.Key {
		t.Fatalf("button did not rebind to a new record: %+v", row)
	}
	var clicked string
	app := New("test", 240, 100).On(row.events["click"], func(e Event) { clicked = e.Value })
	app.tpl = "<div></div>"
	h.host, h.tree = app, &widgetBinding{node: &Node{Tag: "div"}}
	h.handleAction(initial, "click")
	if clicked != row.node.Key {
		t.Fatalf("recycled action delivered %q, want %q", clicked, row.node.Key)
	}
	anchor := b.kids[50-b.vFirst]
	h.patch(b, list(-3, 200))
	if top() != 1067 || b.kids[53-b.vFirst] != anchor {
		t.Fatalf("lost anchor after prepend at %v", top())
	}
	h.patch(b, list(1, 200))
	if top() != 987 || b.kids[49-b.vFirst] != anchor {
		t.Fatalf("lost anchor after removal at %v", top())
	}
	scroll(0)
	h.patch(b, list(-5, 200))
	if top() != 0 || len(b.vPool) == 0 || len(h.byView) != len(b.kids)+1 {
		t.Fatalf("top=%v cached=%d active=%d", top(), len(b.vPool), len(h.byView))
	}
	for _, row := range b.vPool {
		if send(row.view, "superview") != 0 || h.byView[row.view] != nil {
			t.Fatal("detached button can still send actions")
		}
	}
	// A tall viewport followed by a short viewport must evict surplus rows.
	tall := list(-5, 200)
	tall.H = 1200
	h.patch(b, tall)
	h.patch(b, list(-5, 200))
	if len(b.vPool) != virtualPoolLimit || len(h.byView) != len(b.kids)+1 {
		t.Fatalf("cached=%d active=%d", len(b.vPool), len(h.byView))
	}
	scroll(3000)
	h.patch(b, list(0, 30))
	if top() != 500 {
		t.Fatalf("missing anchor did not clamp to document end: %v", top())
	}
	// An editor can follow its own key, but it must never be lent to another
	// record, even when both have the same model value.
	withEditor := func(start, key int) *Node {
		n := list(start, 30)
		field := n.Children[key-start]
		field.Tag, field.Events, field.Value = "input", nil, ""
		return n
	}
	h.patch(b, withEditor(0, 25))
	editor := b.kids[25-b.vFirst].view
	send(editor, "setStringValue:", ns("draft"))
	h.patch(b, withEditor(-2, 25))
	if b.kids[27-b.vFirst].view != editor || str(send(editor, "stringValue")) != "draft" {
		t.Fatal("surviving keyed editor lost native state")
	}
	scroll(0)
	h.patch(b, withEditor(-2, 0))
	replacement := b.kids[2].view
	if replacement == editor || str(send(replacement, "stringValue")) != "" || h.byView[editor] != nil {
		t.Fatal("editor state leaked to another record")
	}
	h.unmountBinding(b)
	if len(h.byClip)+len(h.byView)+len(b.vPool) != 0 {
		t.Fatal("bindings remained registered after list teardown")
	}
}

func TestDarwinVirtualRowEligibility(t *testing.T) {
	for _, child := range []*Node{
		{Tag: "input"}, {Tag: "textarea"}, {Tag: "checkbox"}, {Tag: "select"}, {Tag: "toggle"},
		{Tag: "div", Style: Style{ScrollY: true}}, {Tag: "div", Type: "stage"},
	} {
		if reusableRow(&Node{Tag: "div", Children: []*Node{child}}) {
			t.Errorf("stateful descendant eligible for reuse: %+v", child)
		}
	}
}

func TestDarwinVirtualAnchor(t *testing.T) {
	rows := []*Node{{Key: "overscan"}, {Key: "a"}, {Key: "b"}}
	b := &widgetBinding{node: &Node{Children: rows}}
	for i, n := range rows {
		b.kids = append(b.kids, &widgetBinding{node: n, frame: rect{y: float64(i * 20), h: 20}})
	}
	bounds := rect{y: 25.5, h: 30}
	next := []*Node{{Key: "overscan", Y: 10, H: 10}, {Key: "b", Y: 60, H: 20}}
	if got := b.anchoredTop(bounds, next); got != 45.5 {
		t.Fatalf("deleted first visible row: top=%v", got)
	}
	next = append(next, &Node{Key: "b", Y: 90, H: 20})
	if got := b.anchoredTop(bounds, next); got != bounds.y {
		t.Fatalf("duplicate new key: top=%v", got)
	}
	b.node.Children = append(rows, &Node{Key: "b"})
	if got := b.anchoredTop(bounds, next[:2]); got != bounds.y {
		t.Fatalf("duplicate old key: top=%v", got)
	}
}

func TestDarwinNativeViewport(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if _, err := purego.Dlopen("/System/Library/Frameworks/AppKit.framework/AppKit", purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
		t.Fatal(err)
	}
	pool := send(class("NSAutoreleasePool"), "new")
	defer send(pool, "drain")
	if macTextScale() <= 0 {
		t.Fatal("invalid preferred body size")
	}
	content := send(send(class("NSView"), "alloc"), "initWithFrame:", rect{0, 0, 320, 200})
	defer release(content)
	send(content, "setAdditionalSafeAreaInsets:", struct{ top, left, bottom, right float64 }{7, 12, 9, 4})
	h := &darwinHost{content: content, width: 320, height: 200, fontScale: 1, flippedClass: class("NSView"), byView: map[id]*widgetBinding{}}
	v := h.macViewport(content)
	if v.top != 7 || v.left != 12 || v.bottom != 9 || v.right != 4 {
		t.Fatalf("insets: %+v", v)
	}
	build := func() *Node {
		n, err := ParseHTML(`<div><span class="text-base">示例</span></div>`, false)
		if err != nil {
			t.Fatal(err)
		}
		return n
	}
	h.commitTree(build(), true)
	defer h.unmountBinding(h.tree)
	label := h.tree.kids[0].view
	h.fontScale = 1.5
	h.commitTree(build(), false)
	h.handleResize()
	f := objc.Send[rect](h.tree.view, selector("frame"))
	if f != (rect{12, 7, 304, 184}) || h.tree.kids[0].view != label || objc.Send[float64](send(label, "font"), selector("pointSize")) != 21 {
		t.Fatalf("unexpected frame/font after resize: %+v", f)
	}
}
