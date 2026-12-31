//go:build linux && !android && !tailnative_web

package tailnative

import (
	"os"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/ebitengine/purego"
)

func TestGTKRemoveSubtreeDropsDescendantRefs(t *testing.T) {
	h := &gtkHost{nextRef: 10, byNodeID: map[uint32]*gtkWidgetRef{}, refs: map[uintptr]*gtkWidgetRef{}}
	add := func(id uint32) *gtkWidgetRef {
		r := &gtkWidgetRef{nodeID: id, widget: uintptr(id + 200)}
		r.rid = h.allocRef(r, &h.mainRefs)
		h.byNodeID[id] = r
		return r
	}
	sibling := add(1)
	root := &ReconciledNode{ID: 1000, Children: []*ReconciledNode{{ID: sibling.nodeID}}}
	sub := &gtkSubWindow{}
	other := &gtkWidgetRef{}
	other.rid = h.allocRef(other, &sub.refs)
	original := gtk
	t.Cleanup(func() { gtk = original })
	var destroyed []uintptr
	gtk = &gtkLib{widgetDestroy: func(widget uintptr) {
		if len(h.mainRefs) != 1 || len(h.refs) != 2 || len(h.byNodeID) != 1 {
			t.Fatal("stale signal references still present at destruction")
		}
		destroyed = append(destroyed, widget)
	}}
	for id := uint32(2); id < 100; id += 2 {
		editor, field := add(id), add(id+1)
		destroyed = nil
		h.applyGtkOps([]PatchOp{{Op: PatchRemove, ID: editor.nodeID}}, root)
		if len(destroyed) != 1 || destroyed[0] != editor.widget {
			t.Fatalf("expected to destroy only the editor, got %v", destroyed)
		}
		if h.mainRefs[0] != sibling.rid || h.byNodeID[1] != sibling || h.refs[sibling.rid] != sibling ||
			h.refs[field.rid] != nil || h.refs[other.rid] != other || sub.refs[0] != other.rid {
			t.Fatalf("incorrect signal indexes after removing editor %d", id)
		}
	}
}

func TestGTKLifecycleCoalescesWindowAndDialogFocus(t *testing.T) {
	original := gtk
	t.Cleanup(func() { gtk = original })
	var active uintptr
	var jobs int
	gtk = &gtkLib{
		windowIsActive: func(win uintptr) int32 {
			if win == active {
				return 1
			}
			return 0
		},
		timeoutAdd: func(_ uint32, fn, data uintptr) uint32 {
			jobs++
			return 10
		},
	}
	var events string
	app := New("test", 100, 100).
		OnResume(func() { events += "R" }).
		OnPause(func() { events += "P" })
	h := gtkHost{host: app, cfg: windowConfig{darkMode: "light"}, mainWin: 1, subWins: []*gtkSubWindow{{win: 2}}}
	active = 1
	h.syncLifecycle()
	active = 0
	h.scheduleLifecycle()
	active = 2
	h.scheduleLifecycle()
	h.syncLifecycle()
	h.dialog, active = 3, 3
	h.syncLifecycle()
	active = 0
	h.syncLifecycle()
	h.syncLifecycle()
	active = 1
	h.syncLifecycle()
	if jobs != 1 || events != "RPR" {
		t.Fatalf("jobs=%d, events=%q", jobs, events)
	}
}

func TestGTKThemeSourcePriority(t *testing.T) {
	original := gtk
	t.Cleanup(func() { gtk = original })
	t.Setenv("GTK_THEME", "")
	var preferred int32
	var theme string
	var freed int
	gtk = &gtkLib{
		settingsGetDefault: func() uintptr { return 1 },
		objectGetTheme: func(obj uintptr, key string, name **byte, key2 string, dark *int32, end uintptr) {
			if key != "gtk-theme-name" || key2 != "gtk-application-prefer-dark-theme" || end != 0 {
				t.Fatal("incorrect GTK settings query")
			}
			buf := new([4096]byte)
			copy(buf[:], theme)
			*name = &buf[0]
			*dark = preferred
		},
		free: func(*byte) { freed++ },
	}
	theme = "Adwaita"
	if detectGtkDark("auto") {
		t.Fatal("unexpected dark theme")
	}
	preferred = 1
	if !detectGtkDark("auto") {
		t.Fatal("dark preference ignored")
	}
	preferred, theme = 0, "Adwaita-Dark"
	if !detectGtkDark("auto") {
		t.Fatal("dark variant ignored")
	}
	t.Setenv("GTK_THEME", "Adwaita")
	if detectGtkDark("auto") || !detectGtkDark("dark") {
		t.Fatal("environment or dark override ignored")
	}
	t.Setenv("GTK_THEME", "Adwaita:dark")
	if !detectGtkDark("auto") || detectGtkDark("light") || freed != 3 {
		t.Fatalf("unexpected forced theme or release count (%d)", freed)
	}
}

func TestGTKThemePatchPreservesDraftAndClearsStyles(t *testing.T) {
	original := gtk
	t.Cleanup(func() { gtk = original })
	var css string
	var opacity float64
	gtk = &gtkLib{
		widgetSetOpacity: func(_ uintptr, value float64) { opacity = value },
		cssLoadFromData: func(_ uintptr, rules string, _ int64, _ uintptr) int32 {
			css = rules
			return 1
		},
	}
	for _, tag := range []string{"input", "textarea"} {
		opacity, css = 0, "dark"
		ref := &gtkWidgetRef{node: &Node{Tag: tag, Style: Style{HasOpacity: true}}, widget: 1, buf: 2, css: 3}
		// Text accessors are intentionally nil. No reads or writes are needed.
		(&gtkHost{}).patchGtkRef(ref, &Node{Tag: tag})
		if opacity != 1 || css != "" {
			t.Fatalf("%s still has theme styles: opacity=%v CSS=%q", tag, opacity, css)
		}
	}
}

func TestGTKCompactControlsRespectLayout(t *testing.T) {
	original := gtk
	t.Cleanup(func() { gtk = original })
	var css string
	gtk = &gtkLib{cssLoadFromData: func(_ uintptr, rules string, _ int64, _ uintptr) int32 {
		css = rules
		return 1
	}}
	provider := uintptr(1)
	applyGtkCSS(1, 2, "button", Style{HasWidth: true, HasHeight: true, Width: 20, Height: 20, Bg: Color{Set: true}}, &provider)
	for _, rule := range []string{"min-width:0", "min-height:0", "padding-left:0", "padding-top:0", "background-image:none"} {
		if !strings.Contains(css, rule) {
			t.Errorf("styled 20px button is vulnerable to theme override %s in %q", rule, css)
		}
	}
	applyGtkCSS(1, 2, "button", Style{HasHeight: true, Height: 28, FlexGrow: 1}, &provider)
	if !strings.Contains(css, "min-height:0") || strings.Contains(css, "min-width:0") {
		t.Errorf("header button should keep only its horizontal theme sizing: %s", css)
	}
	applyGtkCSS(1, 2, "button", Style{}, &provider)
	if css != "" {
		t.Errorf("unstyled button lost the native theme: %s", css)
	}
}

func TestGTKEntryWidthFollowsExplicitLayout(t *testing.T) {
	original := gtk
	t.Cleanup(func() { gtk = original })
	var chars int32 = -1
	gtk = &gtkLib{entrySetWidthChars: func(_ uintptr, n int32) { chars = n }}
	ref := &gtkWidgetRef{node: &Node{Tag: "input"}, widget: 1}
	h := gtkHost{}
	h.patchGtkRef(ref, &Node{Tag: "input", Style: Style{HasWidth: true, Width: 64}})
	if chars != 1 {
		t.Fatalf("GTK may expand the page input beyond its 64px slot, width chars=%d", chars)
	}
	h.patchGtkRef(ref, &Node{Tag: "input"})
	if chars != -1 {
		t.Errorf("missing default entry width after removing explicit width, chars=%d", chars)
	}
}

func TestGTKContainerBackgroundAddedByPatch(t *testing.T) {
	original := gtk
	t.Cleanup(func() { gtk = original })
	draws := 0
	gtk = &gtkLib{
		signalConnectData: func(w uintptr, signal string, handler, data, destroy uintptr, flags uint32) uint64 {
			if w != 1 || signal != "draw" || flags != 0 {
				t.Fatalf("unexpected signal for patched container: widget=%d signal=%s flags=%d", w, signal, flags)
			}
			draws++
			return 1
		},
		cssLoadFromData: func(uintptr, string, int64, uintptr) int32 { return 1 },
	}
	h := gtkHost{}
	ref := &gtkWidgetRef{node: &Node{Tag: "div"}, widget: 1, container: 1, css: 3}
	for _, bg := range []bool{true, false, true} {
		h.patchGtkRef(ref, &Node{Tag: "div", Style: Style{Bg: Color{Set: bg}}})
	}
	if draws != 1 {
		t.Errorf("want one GTK background handler through theme changes, got %d", draws)
	}
}

func TestGTKTextBufferPatchReleasesEveryRead(t *testing.T) {
	original := gtk
	t.Cleanup(func() { gtk = original })
	for _, body := range []string{"", strings.Repeat("笔记🌲\n", 1024) + "末尾"} {
		var reads, frees int
		var native []byte
		var writes []string
		gtk = &gtkLib{
			textBufferGetBounds: func(uintptr, *gtkTextIter, *gtkTextIter) {},
			textBufferGetText: func(_ uintptr, _, _ *gtkTextIter, _ int32) *byte {
				reads++
				native = append([]byte(body), 0)
				return &native[0]
			},
			free: func(p *byte) {
				if p != &native[0] {
					t.Fatal("freed a different buffer")
				}
				clear(native)
				frees++
			},
			textBufferSetText: func(_ uintptr, value string, _ int32) { writes = append(writes, value) },
		}
		if got := gtkBufferText(2); got != body || frees != 1 {
			t.Fatalf("expected an independent copy of %d bytes, got %d bytes and %d frees", len(body), len(got), frees)
		}
		ref := &gtkWidgetRef{node: &Node{Tag: "textarea"}, widget: 1, buf: 2}
		h := gtkHost{}
		for _, next := range []string{body, body + "!"} {
			h.patchGtkRef(ref, &Node{Tag: "textarea", Value: next, Events: map[string]string{"change": "edit"}})
			if reads != frees {
				t.Fatalf("textarea read %d buffers and freed %d", reads, frees)
			}
		}
		if reads != 3 || len(writes) != 1 || writes[0] != body+"!" {
			t.Errorf("expected to replace only changed text, got %d reads, %d writes", reads, len(writes))
		}
	}
}

func TestGTKTextBufferMissingResult(t *testing.T) {
	original := gtk
	t.Cleanup(func() { gtk = original })
	gtk = &gtkLib{
		textBufferGetBounds: func(uintptr, *gtkTextIter, *gtkTextIter) {},
		textBufferGetText:   func(uintptr, *gtkTextIter, *gtkTextIter, int32) *byte { return nil },
	}
	if gtkBufferText(2) != "" {
		t.Fatal("a missing result should leave no text to copy or free")
	}
}

func TestGTKPressDoesNotStealPrimaryClicksOrTriggerDisabledContext(t *testing.T) {
	app := New("Menu", 320, 240)
	var got []Event
	listen := func(e Event) { got = append(got, e) }
	app.On("open", listen)
	app.On("options", listen)
	n := &Node{Tag: "button", Value: "folder", Events: map[string]string{"click": "open", "contextmenu": "options"}}
	ref := &gtkWidgetRef{node: n, events: n.Events, widget: 89}
	h := &gtkHost{host: app, refs: map[uintptr]*gtkWidgetRef{5: ref}}
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	var focus uintptr
	gtk = &gtkLib{widgetGrabFocus: func(w uintptr) { focus = w }}
	if h.press(5, 1) || h.press(5, 2) || h.press(4, 3) || len(got) != 0 {
		t.Fatal("button press should leave a regular click to GtkButton")
	}
	if !h.press(5, 3) || len(got) != 1 || got[0].Name != "options" || got[0].Value != "folder" || focus != 89 {
		t.Fatalf("secondary press did not select the current target, got %+v, focus=%d", got, focus)
	}
	n.Disabled = true
	if h.press(5, 3) || len(got) != 1 || h.inAction {
		t.Fatal("disabled button accepted a secondary press")
	}
	n.Disabled = false
	delete(n.Events, "contextmenu")
	if h.press(5, 3) || len(got) != 1 {
		t.Fatal("missing context menu triggered another action")
	}
	n.Tag = "div"
	if !h.press(5, 1) || len(got) != 2 || got[1].Name != "open" {
		t.Fatalf("event box failed to forward ordinary clicks: %+v", got)
	}
}

func TestGTKOverlayUsesOwnInputWindow(t *testing.T) {
	// A bare GtkFixed paints on top of background buttons but lets a press in
	// its padding hit the button underneath. Keep the window separate from
	// the fixed container used to mount and move the panel's content.
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	var owner, mounted uintptr
	gtk = &gtkLib{
		fixedNew:    func() uintptr { return 5 },
		eventBoxNew: func() uintptr { return 6 },
		containerAdd: func(parent, child uintptr) {
			if child == 5 {
				owner = parent
			}
		},
		signalConnectData:    func(uintptr, string, uintptr, uintptr, uintptr, uint32) uint64 { return 1 },
		widgetSetSizeRequest: func(uintptr, int32, int32) {},
		fixedPut:             func(parent, child uintptr, x, y int32) { mounted = child },
	}
	h := gtkHost{nextRef: 1, refs: make(map[uintptr]*gtkWidgetRef)}
	h.mountTree(2, &Node{Tag: "div", Overlay: "menu"}, &h.mainRefs)
	if owner != 6 || mounted != 6 || h.refs[1].container != 5 {
		t.Fatalf("menu input can reach background controls: owner=%d mounted=%d container=%d", owner, mounted, h.refs[1].container)
	}
	h.mountTree(2, &Node{Tag: "div"}, &h.mainRefs)
	if mounted != 5 {
		t.Error("ordinary containers must stay windowless")
	}
}

func TestGTKKeepOverlayAbovePatchedBackground(t *testing.T) {
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	var raised []uintptr
	gtk = &gtkLib{
		widgetGetWindow: func(w uintptr) uintptr { return w + 10 },
		windowRaise:     func(w uintptr) { raised = append(raised, w) },
	}
	h := gtkHost{byNodeID: map[uint32]*gtkWidgetRef{
		1: {widget: 100}, 2: {widget: 200}, 3: {widget: 300},
	}}
	root := &ReconciledNode{Children: []*ReconciledNode{
		{ID: 1, Node: &Node{Tag: "button"}},
		{ID: 3, Node: &Node{Tag: "div", Overlay: "toast"}},
		{ID: 2, Node: &Node{Tag: "div", Overlay: "menu"}},
	}}
	h.applyGtkOps([]PatchOp{{Op: PatchMove, ID: 2, Index: 2}}, root)
	if len(raised) != 2 || raised[0] != 310 || raised[1] != 210 {
		t.Fatalf("wrong native overlay stacking order after a structural patch: %v", raised)
	}
}

func TestGTKBindContextOnlyOnDemand(t *testing.T) {
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	calls := 0
	gtk = &gtkLib{
		buttonNewWithLabel: func(string) uintptr { return 5 },
		signalConnectData: func(_ uintptr, signal string, handler, data, _ uintptr, _ uint32) uint64 {
			if signal == "button-press-event" {
				calls++
			}
			return 1
		},
		widgetSetSizeRequest: func(uintptr, int32, int32) {},
		fixedPut:             func(uintptr, uintptr, int32, int32) {},
	}
	h := gtkHost{nextRef: 1, refs: make(map[uintptr]*gtkWidgetRef)}
	h.mountTree(2, &Node{Tag: "button"}, &h.mainRefs)
	if calls != 0 {
		t.Fatal("ordinary buttons must avoid the extra signal")
	}
	for _, name := range []string{"one", "", "two"} {
		h.patchGtkRef(h.refs[1], &Node{Tag: "button", Events: map[string]string{"contextmenu": name}})
	}
	if calls != 1 {
		t.Fatalf("expected one context handler over successive patches, got %d", calls)
	}
}

func TestGTKSingleLineNavigation(t *testing.T) {
	a := New("test", 360, 120)
	var got Event
	for _, name := range []string{"prev", "next", "dismiss", "commit"} {
		a.On(name, func(e Event) { got = e })
	}
	n := &Node{Tag: "input", Value: "old"}
	ref := &gtkWidgetRef{node: n, widget: 11, events: map[string]string{"up": "prev", "down": "next", "escape": "dismiss", "submit": "commit"}}
	h := gtkHost{host: a, refs: map[uintptr]*gtkWidgetRef{2: ref}}
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	var ime bool
	gtk = &gtkLib{
		entryGetText: func(w uintptr) string {
			if w != 11 {
				t.Fatal("wrong widget")
			}
			return " 上海 "
		},
		entryFilterKey: func(_ uintptr, _ *gdkEventKey) int32 {
			if ime {
				return 1
			}
			return 0
		},
	}
	for key, want := range map[uint32]string{0xff52: "prev", 0xff54: "next", 0xff1b: "dismiss", 0xff97: "prev", 0xff99: "next", 0xff0d: "", 0xff51: ""} {
		got = Event{}
		ev := &gdkEventKey{keyval: key}
		if h.entryKey(2, ev) != (want != "") || got.Name != want || (want != "" && got.Value != " 上海 ") {
			t.Fatalf("%#x fired %+v", key, got)
		}
	}
	got = Event{}
	ev := &gdkEventKey{keyval: 0xff54}
	ime = true
	if !h.entryKey(2, ev) || got.Name != "" {
		t.Fatal("composing key escaped input method")
	}
	ime = false
	ev.state = gdkShiftMask
	if h.entryKey(2, ev) {
		t.Fatal("stole selection key")
	}
	ev.state = 0
	n.Disabled = true
	if h.entryKey(2, ev) || h.entryAction(ref, "submit") {
		t.Fatal("disabled action")
	}
	n.Disabled = false
	if !h.entryAction(ref, "submit") || got != (Event{Name: "commit", Value: " 上海 "}) {
		t.Fatalf("submit payload: %+v", got)
	}
	delete(ref.events, "down")
	if h.entryKey(2, ev) || h.entryKey(9, ev) {
		t.Fatal("unbound input intercepted")
	}
	n.Tag = "textarea"
	if h.entryKey(2, &gdkEventKey{keyval: 0xff52}) {
		t.Fatal("intercepted multiline")
	}
}

func TestGTKScrollCoalescesAndIgnoresDetachedView(t *testing.T) {
	original := gtk
	t.Cleanup(func() { gtk = original })
	var top float64
	var connected, queued int
	gtk = &gtkLib{
		scrolledVAdjustment: func(sw uintptr) uintptr {
			if sw != 9 {
				t.Fatalf("not the scrolled window: %d", sw)
			}
			return 7
		},
		adjustmentValue: func(adj uintptr) float64 {
			if adj != 7 {
				t.Fatalf("wrong adjustment: %d", adj)
			}
			return top
		},
		signalConnectData: func(adj uintptr, signal string, handler, data, _ uintptr, _ uint32) uint64 {
			if signal != "value-changed" || adj != 7 || handler != 4 || data != 5 {
				t.Fatal("bad scroll binding")
			}
			connected++
			return 1
		},
		idleAdd: func(fn, data uintptr) uint32 {
			if fn != 3 || data != 5 {
				t.Fatal("bad idle callback")
			}
			queued++
			return 1
		},
	}
	var values string
	app := New("test", 360, 360).On("list", func(e Event) {
		if e.Name != "list" {
			t.Fatal(e.Name)
		}
		values += e.Value + " "
	})
	n := &Node{Tag: "div", Style: Style{ScrollY: true}}
	ref := &gtkWidgetRef{node: n, rid: 5, widget: 9, container: 10}
	h := gtkHost{host: app, refs: map[uintptr]*gtkWidgetRef{5: ref}, cbScroll: 4, cbScrollIdle: 3}
	h.configureWidget(ref)
	if connected != 0 {
		t.Fatal("unbound scroll signal")
	}
	ref.events = map[string]string{"scroll": "list"}
	h.configureWidget(ref)
	h.configureWidget(ref)
	if connected != 1 {
		t.Fatal("duplicate or missing scroll signal")
	}
	top = 10
	h.queueScroll(5)
	top = 189.9
	h.queueScroll(5)
	if queued != 1 || values != "" {
		t.Fatal("synchronous or redundant dispatch")
	}
	h.deliverScroll(5)
	top = 189.1
	h.queueScroll(5)
	h.deliverScroll(5)
	top = -8
	h.queueScroll(5)
	h.deliverScroll(5)
	top = 50
	h.queueScroll(5)
	n.Disabled = true
	h.deliverScroll(5)
	n.Disabled = false
	h.queueScroll(5)
	delete(h.refs, 5)
	h.deliverScroll(5)
	if values != "189 0 " {
		t.Fatalf("got %q", values)
	}
}

func TestGTKScrollDisabledBinding(t *testing.T) {
	original := gtk
	t.Cleanup(func() { gtk = original })
	var enabled []int32
	gtk = &gtkLib{
		widgetSetSensitive: func(_ uintptr, yes int32) { enabled = append(enabled, yes) },
	}
	h := &gtkHost{}
	ref := &gtkWidgetRef{widget: 7, container: 8, scrollAdj: 9, node: &Node{Tag: "div", Style: Style{ScrollY: true}}}
	for _, disabled := range []bool{true, false} {
		h.patchGtkRef(ref, &Node{Tag: "div", Style: Style{ScrollY: true}, Disabled: disabled, Events: map[string]string{"scroll": "move"}})
	}
	if len(enabled) != 2 || enabled[0] != 0 || enabled[1] != 1 {
		t.Fatalf("disabled scroll sensitivity: %v", enabled)
	}
}

func TestGTKDividerGesture(t *testing.T) {
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	var x, y float64
	var button uint32 = 1
	var state uint32 = 1 << 8
	gtk = &gtkLib{
		eventGetButton:     func(_ *gdkEvent, out *uint32) int32 { *out = button; return 1 },
		eventGetRootCoords: func(_ *gdkEvent, px, py *float64) int32 { *px, *py = x, y; return 1 },
		eventGetState:      func(_ *gdkEvent, out *uint32) int32 { *out = state; return 1 },
	}
	n := &Node{Tag: "div", Type: "split-x", X: 160, Y: 72, Events: map[string]string{"drag": "resize"}}
	ref := &gtkWidgetRef{rid: 5, node: n, events: n.Events}
	var got string
	h := &gtkHost{refs: map[uintptr]*gtkWidgetRef{5: ref}, host: New("test", 360, 440).On("resize", func(e Event) { got += e.Value + " " })}
	step := func(typ int32) bool { return h.pointerEvent(5, &gdkEvent{typ: typ}) }
	const press, motion, release, broken = 4, 3, 7, 35
	x, y = 310, 85
	button = 3
	if step(press) || step(motion) {
		t.Fatal("right click started a drag")
	}
	button = 1
	if !step(press) {
		t.Fatal("left click should start drag")
	}
	x, y = 365, 95
	step(motion)
	n.X = 204 // Clamped by the application while dragging.
	x = 368
	step(motion)
	step(release)
	x = 455
	if step(motion) || got != "215 218 " {
		t.Fatalf("x drag %q", got)
	}
	n.Type = "split-y"
	step(press)
	y = 12
	step(release)
	if got != "215 218 0 " {
		t.Fatalf("y drag %q", got)
	}
	for _, cancel := range []func(){
		func() { step(broken) },
		func() { state = 0; step(motion); state = 1 << 8 },
		func() { n.Disabled = true },
		func() { delete(h.refs, 5) },
		func() { n.Type = "split-x" },
	} {
		step(press)
		cancel()
		y += 20
		step(release)
		h.refs[5], n.Disabled, n.Type = ref, false, "split-y"
		if h.drag.rid != 0 || got != "215 218 0 " {
			t.Fatalf("stale gesture %q", got)
		}
	}
}

func TestGTKDividerInputWindow(t *testing.T) {
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	var above, signals int
	gtk = &gtkLib{
		fixedNew: func() uintptr { return 5 }, eventBoxNew: func() uintptr { return 6 },
		eventBoxSetAboveChild: func(w uintptr, b int32) {
			if w != 6 || b != 1 {
				t.Fatal("drag handle behind decoration")
			}
			above++
		},
		widgetAddEvents: func(_ uintptr, _ int32) {},
		containerAdd: func(w, c uintptr) {
			if w != 6 || c != 5 {
				t.Fatal("wrapper")
			}
		},
		signalConnectData: func(_ uintptr, s string, cb, data, _ uintptr, _ uint32) uint64 {
			if cb == 23 && data == 1 {
				signals++
			}
			return 1
		},
		widgetSetSizeRequest: func(uintptr, int32, int32) {},
		fixedPut:             func(uintptr, uintptr, int32, int32) {},
	}
	h := &gtkHost{cbPointer: 23, nextRef: 1, refs: map[uintptr]*gtkWidgetRef{}}
	h.mountTree(2, &Node{Tag: "div", Type: "split-x", Events: map[string]string{"drag": "resize"}}, &h.mainRefs)
	if above != 1 || signals < 4 || h.refs[1].widget != 6 {
		t.Fatalf("above=%d signals=%d", above, signals)
	}
}

func TestGTKSplitCursorFollowsBinding(t *testing.T) {
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	var current uintptr
	var released int
	gtk = &gtkLib{
		widgetGetWindow:  func(w uintptr) uintptr { return 33 },
		widgetGetDisplay: func(w uintptr) uintptr { return 88 },
		cursorForDisplay: func(d uintptr, kind int32) uintptr {
			if d != 88 {
				t.Fatal("wrong display")
			}
			return uintptr(kind)
		},
		windowSetCursor: func(win, cursor uintptr) {
			if win != 33 {
				t.Fatal("wrong target")
			}
			current = cursor
		},
		objectUnref: func(obj uintptr) {
			if obj != current || obj == 0 {
				t.Fatal("wrong unref")
			}
			released++
		},
	}
	n := &Node{Tag: "div", Type: "split-x", Events: map[string]string{"drag": "resize"}}
	r := &gtkWidgetRef{node: n}
	setGTKPointerCursor(r)
	if current != 108 {
		t.Fatal("horizontal cursor")
	}
	n.Type = "split-y"
	setGTKPointerCursor(r)
	if current != 116 {
		t.Fatal("vertical cursor")
	}
	n.Disabled = true
	setGTKPointerCursor(r)
	if current != 0 || released != 2 {
		t.Fatal("disabled cursor or leak")
	}
}

func TestGTKDropGesture(t *testing.T) {
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	var x, y float64
	gtk = &gtkLib{
		eventGetButton:      func(_ *gdkEvent, out *uint32) int32 { *out = 1; return 1 },
		eventGetRootCoords:  func(_ *gdkEvent, px, py *float64) int32 { *px, *py = x, y; return 1 },
		eventGetState:       func(_ *gdkEvent, out *uint32) int32 { *out = 1 << 8; return 1 },
		widgetGetWindow:     func(w uintptr) uintptr { return w },
		windowGetOrigin:     func(w uintptr, px, py *int32) int32 { *px, *py = -90, 100; return 1 },
		widgetGetAllocation: func(w uintptr, a *gtkAllocation) { a.x, a.y = 10, 20 },
	}
	source := &Node{Tag: "div", Type: "drag-source", Value: "a", W: 32, H: 32, Events: map[string]string{"drop": "move", "dragover": "over"}}
	target := &Node{Tag: "div", Type: "drop-target", Value: "b", X: 210, Y: 70, W: 60, H: 40, Events: map[string]string{"drop": "move"}}
	root := &Node{Tag: "div", W: 300, H: 200, Children: []*Node{source, target}}
	var got string
	observe := func(e Event) { got += e.Name + "=" + e.Value + ";" }
	h := &gtkHost{mainWin: 2, fixed: 3, host: New("test", 300, 200).On("move", observe).On("over", observe),
		refs: map[uintptr]*gtkWidgetRef{5: {rid: 5, node: source, nodeID: 2, events: source.Events}}}
	h.rec.Reconcile(root)
	const press, motion, release, broken = 4, 3, 7, 35
	step := func(typ int32) bool { return h.pointerEvent(5, &gdkEvent{typ: typ}) }
	hover := func() {
		x, y = -75, 125
		if !step(press) {
			t.Fatal("inactive source")
		}
		x, y = 132, 192
		step(11) // GDK_LEAVE_NOTIFY may arrive before any motion.
		step(motion)
	}
	hover()
	step(release)
	if step(motion) || got != "over=a\nb;move=a\nb;" {
		t.Fatalf("drop result %q", got)
	}
	got = ""
	hover()
	step(broken)
	step(release)
	if got != "over=a\nb;over=a\n;" || h.drag.rid != 0 {
		t.Fatalf("lost grab %q", got)
	}
	got = ""
	hover()
	changed := *source
	changed.Value = "other"
	h.patchGtkRef(h.refs[5], &changed)
	h.patchGtkRef(h.refs[5], source)
	step(release)
	if got != "over=a\nb;over=a\n;" {
		t.Fatalf("restored drag source %q", got)
	}
	got = ""
	hover()
	source.Disabled = true
	if step(release) || step(press) || got != "over=a\nb;over=a\n;" {
		t.Fatalf("disabled %q", got)
	}
}

func TestGTKCommandFocusMountOnly(t *testing.T) {
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	var focus uintptr
	gtk = &gtkLib{
		entryNew:             func() uintptr { return 23 },
		signalConnectData:    func(uintptr, string, uintptr, uintptr, uintptr, uint32) uint64 { return 1 },
		widgetSetSizeRequest: func(uintptr, int32, int32) {},
		widgetSetSensitive:   func(uintptr, int32) {},
		fixedPut:             func(uintptr, uintptr, int32, int32) {},
		widgetGrabFocus:      func(w uintptr) { focus = w },
	}
	h := &gtkHost{nextRef: 1, refs: map[uintptr]*gtkWidgetRef{}}
	mount := func(typ string, disabled bool) {
		h.mountTree(2, &Node{Tag: "input", Type: typ, Disabled: disabled}, &h.mainRefs)
		h.focusCommand()
	}
	mount("text", false)
	mount("search-command", true)
	if focus != 0 {
		t.Fatal("ordinary or disabled input stole focus")
	}
	mount("search-command", false)
	if focus != 23 {
		t.Fatal("new command field did not take focus")
	}
	focus = 41
	h.focusCommand()
	if focus != 41 {
		t.Fatal("existing command field stole focus")
	}
}

func TestGTKCanvasPatchesRetainDrawingArea(t *testing.T) {
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	draws, queued := 0, 0
	gtk = &gtkLib{
		drawingAreaNew: func() uintptr { return 23 },
		signalConnectData: func(w uintptr, signal string, cb, id, _ uintptr, _ uint32) uint64 {
			if w == 23 && signal == "draw" && cb == 8 && id == 1 {
				draws++
			}
			return 1
		},
		widgetSetSizeRequest: func(uintptr, int32, int32) {},
		fixedPut:             func(uintptr, uintptr, int32, int32) {},
		widgetQueueDraw: func(w uintptr) {
			if w != 23 {
				t.Fatal("wrong widget")
			}
			queued++
		},
	}
	h := &gtkHost{cbDraw: 8, nextRef: 1, refs: map[uintptr]*gtkWidgetRef{}}
	n := &Node{Tag: "canvas", W: 200, H: 100, Value: "C1 100 100\nE 10 20 30 40 0 112233"}
	h.mountTree(2, n, &h.mainRefs)
	ref := h.refs[1]
	if draws != 1 || ref.scene == nil || len(ref.scene.Ops) != 1 || ref.scene.Ops[0].Kind != 'E' {
		t.Fatal("missing drawing area or scene")
	}
	first := ref.scene
	next := *n
	next.W = 400
	h.patchGtkRef(ref, &next)
	if queued != 1 || ref.scene != first {
		t.Fatal("resize should reuse the decoded scene")
	}
	invalid := next
	invalid.Value += "\ninvalid"
	h.patchGtkRef(ref, &invalid)
	if queued != 2 || ref.scene != nil {
		t.Fatal("invalid patch retained stale drawing")
	}
	h.patchGtkRef(ref, n)
	if queued != 3 || draws != 1 || ref.scene == nil || ref.widget != 23 {
		t.Fatal("scene not restored on existing widget")
	}
}

func TestGTKTextareaStylesReachTextNode(t *testing.T) {
	prev := gtk
	t.Cleanup(func() { gtk = prev })
	var target uintptr
	var css string
	gtk = &gtkLib{
		widgetSetName:         func(w uintptr, _ string) { target = w },
		widgetGetStyleContext: func(w uintptr) uintptr { return w },
		cssProviderNew:        func() uintptr { return 1 },
		styleAddProvider:      func(uintptr, uintptr, uint32) {},
		objectUnref:           func(uintptr) {},
		cssLoadFromData:       func(_ uintptr, s string, _ int64, _ uintptr) int32 { css = s; return 1 },
	}
	ref := &gtkWidgetRef{rid: 5, widget: 8, focusable: 9, node: &Node{Tag: "textarea", Style: ParseStyle("p-3 font-mono bg-slate-900 text-white", false)}}
	h := &gtkHost{}
	h.configureWidget(ref)
	if target != ref.focusable || !strings.Contains(css, "#tn-w-5 text") || !strings.Contains(css, "padding:12px 12px 12px 12px") || !strings.Contains(css, "font-family:monospace") {
		t.Fatalf("target=%d CSS=%s", target, css)
	}
	h.patchGtkRef(ref, &Node{Tag: "textarea"})
	if css != "" {
		t.Fatalf("removed style retained %q", css)
	}
}

// Exercise the two native signal signatures. notify::active carries a
// GParamSpec between the switch and user data, while toggled does not.
func TestGTKNativeListWindow(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("requires a GTK display")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := gtk.ensureLoaded(); err != nil {
		t.Fatal(err)
	}
	var argc int32
	if gtk.initCheck(&argc, nil) == 0 {
		t.Fatal("no GTK display")
	}
	app := New("list", 340, 210)
	app.tpl = `<div key="list" class="overflow-y-auto">{{range .}}<button key="{{.}}" class="h-10">{{.}}</button>{{end}}</div>`
	var items []string
	for i := range 100 {
		items = append(items, strconv.Itoa(i))
	}
	app.data = items
	h := &gtkHost{host: app, width: 340, height: 210, nextRef: 1, refs: map[uintptr]*gtkWidgetRef{}, byNodeID: map[uint32]*gtkWidgetRef{}}
	old := activeGtkHost
	activeGtkHost = h
	defer func() { activeGtkHost = old }()
	h.initCallbacks()
	h.mainWin = gtk.windowNew(gtkWindowTopLevel)
	defer gtk.widgetDestroy(h.mainWin)
	h.vbox = gtk.boxNew(gtkOrientationVert, 0)
	gtk.containerAdd(h.mainWin, h.vbox)
	if err := h.rerender(); err != nil {
		t.Fatal(err)
	}
	gtk.widgetShowAll(h.mainWin)
	root := h.rec.Prev()
	ref := h.byNodeID[root.ID]
	first := h.byNodeID[root.Children[0].ID]
	if ref.scrollAdj == 0 || len(root.Children) > 16 {
		t.Fatal("unbounded or missing scroll adjustment")
	}
	gtk.adjustmentSet(ref.scrollAdj, 1007)
	h.deliverScroll(ref.rid)
	if first.node.Text == "0" || h.byNodeID[first.nodeID] != first {
		t.Fatalf("row not rebound: %q, top %v", first.node.Text, gtk.adjustmentValue(ref.scrollAdj))
	}
	app.data = append([]string{"-1"}, items...)
	if err := h.rerender(); err != nil {
		t.Fatal(err)
	}
	if got := gtk.adjustmentValue(ref.scrollAdj); got != 1047 {
		t.Fatalf("expected anchored top 1047, got %v", got)
	}
	// A jump beyond the previous adjustment range must not clamp the anchor
	// to the old document bottom while GTK waits for size allocation.
	gtk.adjustmentSet(ref.scrollAdj, 3700)
	h.deliverScroll(ref.rid)
	app.data = append([]string{"-5", "-4", "-3", "-2", "-1"}, items...)
	if err := h.rerender(); err != nil {
		t.Fatal(err)
	}
	if got := gtk.adjustmentValue(ref.scrollAdj); got != 3860 {
		t.Fatalf("bottom anchor: %v", got)
	}
}

func TestGTKNativeSwitchAndCheckbox(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("requires a GTK display")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := gtk.ensureLoaded(); err != nil {
		t.Fatal(err)
	}
	var argc int32
	if gtk.initCheck(&argc, nil) == 0 {
		t.Fatal("no GTK display")
	}
	var events []Event
	app := New("test", 340, 210)
	app.On("switch", func(e Event) { events = append(events, e) })
	app.On("box", func(e Event) { events = append(events, e) })
	app.tpl = `<div><toggle on:toggle="switch"/><checkbox on:change="box"/></div>`
	h := &gtkHost{host: app, width: 340, height: 210, nextRef: 1, refs: map[uintptr]*gtkWidgetRef{}, byNodeID: map[uint32]*gtkWidgetRef{}}
	old := activeGtkHost
	activeGtkHost = h
	defer func() { activeGtkHost = old }()
	h.initCallbacks()
	h.mainWin = gtk.windowNew(gtkWindowTopLevel)
	defer gtk.widgetDestroy(h.mainWin)
	h.vbox = gtk.boxNew(gtkOrientationVert, 0)
	gtk.containerAdd(h.mainWin, h.vbox)
	if err := h.rerender(); err != nil {
		t.Fatal(err)
	}
	first, second := h.refs[h.mainRefs[1]], h.refs[h.mainRefs[2]]
	gtk.switchSetActive(first.widget, 1)
	gtk.toggleSetActive(second.widget, 1)
	gtk.switchSetActive(first.widget, 0)
	if len(events) != 3 || events[0].Name != "switch" || !events[0].Checked || events[1].Name != "box" || !events[1].Checked || events[2].Name != "switch" || events[2].Checked {
		t.Fatalf("unexpected signals: %+v", events)
	}
}

func TestGTKDetachedWindowCollectible(t *testing.T) {
	sw := &gtkSubWindow{refs: []uintptr{2}}
	h := gtkHost{lifeJob: 1, subWins: []*gtkSubWindow{sw}, winRefs: map[uintptr]*gtkSubWindow{1: sw}, refs: map[uintptr]*gtkWidgetRef{2: {}}}
	h.detachSubWindow(1)
	if len(h.subWins) != 0 || len(h.winRefs) != 0 || len(h.refs) != 0 || h.subWins[:1][0] != nil {
		t.Fatal("detached window or callbacks still reachable")
	}
}

func TestGTKOwnedResults(t *testing.T) {
	original := gtk
	t.Cleanup(func() { gtk = original })
	var storage []byte
	var releases int
	alloc := func(uintptr) *byte {
		if storage != nil {
			t.Fatal("previous string leaked")
		}
		storage = append([]byte("Demo 文件"), 0)
		return &storage[0]
	}
	gtk = &gtkLib{
		free: func(p *byte) {
			if storage == nil || &storage[0] != p {
				t.Fatal("unexpected release")
			}
			clear(storage)
			storage = nil
			releases++
		},
		atomIntern:             func(string, int32) uintptr { return 1 },
		clipboardGet:           func(uintptr) uintptr { return 2 },
		clipboardWaitForText:   alloc,
		dialogRun:              func(uintptr) int32 { return gtkResponseAccept },
		signalConnectData:      func(uintptr, string, uintptr, uintptr, uintptr, uint32) uint64 { return 1 },
		widgetDestroy:          func(uintptr) {},
		fileChooserNew:         func(string, uintptr, int32, string, int32, string, int32, uintptr) uintptr { return 3 },
		fileChooserGetFilename: alloc,
	}
	h := gtkHost{lifeJob: 1}
	for _, s := range []string{h.pasteText(), h.pickFile("Open", false), h.saveFile("Save", "")} {
		if s != "Demo 文件" {
			t.Fatalf("got %q after freeing", s)
		}
	}
	if releases != 3 || gtkOwnedString(nil) != "" {
		t.Fatal("release count", releases)
	}
}

func TestGTKNativeTextScale(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("requires GTK display")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := gtk.ensureLoaded(); err != nil {
		t.Fatal(err)
	}
	var argc int32
	if gtk.initCheck(&argc, nil) == 0 {
		t.Fatal("no display")
	}
	app := New("metrics", 320, 200)
	app.tpl = `<div><span class="text-base">Text</span><input/></div>`
	h := &gtkHost{host: app, mainWin: gtk.windowNew(gtkWindowTopLevel), width: 320, height: 200, nextRef: 1, refs: map[uintptr]*gtkWidgetRef{}, byNodeID: map[uint32]*gtkWidgetRef{}, cfg: windowConfig{darkMode: "light"}}
	prev := activeGtkHost
	activeGtkHost = h
	defer func() { activeGtkHost = prev; SetTextMeasurer(nil) }()
	defer gtk.widgetDestroy(h.mainWin)
	h.initCallbacks()
	h.vbox = gtk.boxNew(gtkOrientationVert, 0)
	gtk.containerAdd(h.mainWin, h.vbox)
	// This GtkSettings instance belongs only to the test process.
	lib, err := purego.Dlopen("libgobject-2.0.so.0", purego.RTLD_LAZY)
	if err != nil {
		t.Fatal(err)
	}
	defer purego.Dlclose(lib)
	var set func(uintptr, string, int32, uintptr)
	purego.RegisterLibFunc(&set, lib, "g_object_set")
	settings := gtk.settingsGetDefault()
	var before int32
	gtk.objectGetDPI(settings, "gtk-xft-dpi", &before, 0)
	defer set(settings, "gtk-xft-dpi", before, 0)
	signal := gtk.signalConnectData(settings, "notify::gtk-xft-dpi", h.cbMetrics, 0, 0, 0)
	defer gtk.signalDisconnect(settings, signal)
	var widget uintptr
	for _, dpi := range []int32{144, 192, 96} {
		set(settings, "gtk-xft-dpi", dpi*1024, 0)
		if !h.metricsPending || h.lifeJob == 0 {
			t.Fatal("missing GTK settings notification")
		}
		gtk.sourceRemove(h.lifeJob)
		h.syncLifecycle()
		root := h.rec.Prev()
		label := h.byNodeID[root.Children[0].ID]
		if widget == 0 {
			widget = label.label
		}
		want := 14 * float64(max(96, dpi)) / 96
		if widget != label.label || label.node.Style.FontSize != want || root.Node.W != 320 || root.Node.H != 200 {
			t.Fatalf("DPI %d: size %v, frame %v × %v", dpi, label.node.Style.FontSize, root.Node.W, root.Node.H)
		}
	}
}
