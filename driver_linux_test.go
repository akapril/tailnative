//go:build linux && !tailnative_web

package tailnative

import (
	"strings"
	"testing"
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
