//go:build windows && !tailnative_web

package tailnative

import "testing"

func TestWinLifecycleAppActivation(t *testing.T) {
	prev := activeWinHost
	t.Cleanup(func() { activeWinHost = prev })
	var events string
	app := New("test", 100, 100).
		OnResume(func() { events += "R" }).
		OnPause(func() { events += "P" })
	activeWinHost = &winHost{host: app, mainHwnd: 1}
	for _, active := range []uintptr{0, 1, 1, 0, 1} {
		winWndProc(1, wmActivateApp, active, 0)
		winWndProc(2, wmActivateApp, active, 0)
	}
	activeWinHost.closed = true
	winWndProc(1, wmActivateApp, 0, 0)
	if events != "RPR" {
		t.Fatalf("activation events %q", events)
	}
}

func TestWinThemeRefreshInheritedColors(t *testing.T) {
	if !detectWinDark("dark") || detectWinDark("light") {
		t.Fatal("forced theme ignored")
	}
	bg := Color{0.1, 0.2, 0.3, 1, true}
	fg := Color{0.7, 0.8, 0.9, 1, true}
	h := &winHost{byNodeID: map[uint32]*winControl{1: {}, 2: {}, 3: {}}}
	root := &ReconciledNode{ID: 1, Node: &Node{Style: Style{Bg: bg}}, Children: []*ReconciledNode{
		{ID: 2, Node: &Node{}},
		{ID: 3, Node: &Node{Style: Style{TextColor: fg}}},
	}}
	h.refreshWinColors(root, h.defaultBg())
	light := h.byNodeID[2].textRGB
	h.dark = true
	h.refreshWinColors(root, h.defaultBg())
	if h.byNodeID[2].textRGB == light || h.byNodeID[3].textRGB != rgbRef(fg) || h.byNodeID[2].parentBg != bg {
		t.Fatal("theme refresh missed inherited colors or replaced explicit colors")
	}
}
