//go:build linux && !tailnative_web

package tailnative

import "testing"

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
