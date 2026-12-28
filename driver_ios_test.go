//go:build ios && arm64 && !tailnative_web

package tailnative

import (
	"slices"
	"testing"

	"github.com/ebitengine/purego/objc"
)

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
				h.refreshAppearance()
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
	h := iosHost{width: 390, height: 844, topInset: 47, botInset: 34}
	const tpl = `<div class="bg-white dark:bg-slate-900"><p>Hello</p></div>`
	for i, dark := range []bool{false, false, true, true, false, true, false, false} {
		if i == 7 {
			h.topInset = 0
		}
		root, err := ParseHTML(tpl, dark)
		if err != nil {
			t.Fatal(err)
		}
		ops, rn := h.reconcileRoot(root)
		if rn.Node.Y != h.topInset || rn.Node.H != 844-h.topInset-34 || rn.Children[0].Node.Y != 0 {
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
			if len(ops) != 1 || ops[0].Op != PatchUpdate || ops[0].Node.Y != h.topInset {
				t.Fatalf("frame %d: want one root patch at y=%v, got %v", i, h.topInset, ops)
			}
		}
	}
}
