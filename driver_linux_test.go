//go:build linux && !tailnative_web

package tailnative

import "testing"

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
