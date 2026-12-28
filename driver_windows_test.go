//go:build windows && !tailnative_web

package tailnative

import "testing"

func TestWinRemoveSubtreeDropsDescendantHandles(t *testing.T) {
	h := &winHost{byNodeID: map[uint32]*winControl{}, byID: map[uint16]*winControl{}, byHwnd: map[uintptr]*winControl{}}
	add := func(id uint32) *winControl {
		c := &winControl{nodeID: id, id: uint16(id + 100), hwnd: uintptr(id + 200)}
		h.byNodeID[id], h.byID[c.id], h.byHwnd[c.hwnd] = c, c, c
		h.ctrls = append(h.ctrls, c)
		return c
	}
	sibling := add(1)
	root := &ReconciledNode{ID: 1000, Children: []*ReconciledNode{{ID: sibling.nodeID}}}
	other := &winControl{hwnd: 500, id: 600, subWin: &winSubWindow{}}
	h.byID[other.id], h.byHwnd[other.hwnd] = other, other
	for id := uint32(2); id < 100; id += 2 {
		editor, field := add(id), add(id+1)
		ops := []PatchOp{{Op: PatchRemove, ID: editor.nodeID}}
		handles := h.detachRemoved(ops, root)
		if len(handles) != 1 || handles[0] != editor.hwnd {
			t.Fatalf("expected to destroy only the editor, got %v", handles)
		}
		if len(h.ctrls) != 1 || h.ctrls[0] != sibling || len(h.byNodeID) != 1 || h.byNodeID[1] != sibling ||
			len(h.byID) != 2 || len(h.byHwnd) != 2 || h.byHwnd[field.hwnd] != nil || h.byID[field.id] != nil ||
			h.byID[sibling.id] != sibling || h.byHwnd[sibling.hwnd] != sibling ||
			h.byID[other.id] != other || h.byHwnd[other.hwnd] != other {
			t.Fatalf("incorrect control indexes after removing editor %d", id)
		}
	}
}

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
