//go:build windows && !tailnative_web

package tailnative

import (
	"runtime"
	"testing"
	"unsafe"
)

func TestWinIDWrapSkipsLiveControlsAndMenus(t *testing.T) {
	h := &winHost{
		nextID:      65534,
		byID:        map[uint16]*winControl{1: {}, 2: {subWin: &winSubWindow{}}},
		menuActions: map[uint16]func(){3: nil, 4: func() {}},
	}
	// Page replacements can create more than 65536 controls over a session.
	for range 70000 {
		id := h.allocID()
		_, menu := h.menuActions[id]
		if id == 0 || menu || h.byID[id] != nil {
			t.Fatalf("reused live or reserved ID %d", id)
		}
	}
}

func TestWinCommandUsesSendingWindow(t *testing.T) {
	var calls []string
	app := New("test", 100, 100).On("open", func(e Event) { calls = append(calls, e.Value) })
	row := &winControl{
		id: 42, hwnd: 98, subWin: &winSubWindow{},
		node: &Node{Tag: "button", Value: "row"}, events: map[string]string{"click": "open"},
	}
	h := &winHost{
		host:        app,
		menuActions: map[uint16]func(){42: func() { calls = append(calls, "menu") }},
		byHwnd:      map[uintptr]*winControl{row.hwnd: row},
	}
	h.handleCommand(42, 98)
	h.handleCommand(42, 99) // No live control for this handle.
	h.handleCommand(41, 98) // Handle reused for a different control.
	h.handleCommand(42, 0)
	if len(calls) != 2 || calls[0] != "row" || calls[1] != "menu" {
		t.Fatalf("event sources crossed: %v", calls)
	}
}

func TestWinTruncatedCellsStayTextControls(t *testing.T) {
	// SS_LEFT, SS_CENTER and SS_RIGHT are mutually exclusive control types.
	for align, cls := range []string{"text-left", "text-center", "text-right"} {
		cell := &Node{Style: ParseStyle(cls+" truncate", false), Events: map[string]string{"click": "open"}}
		style := winStaticStyle(cell)
		if style&0x1f != uintptr(align) || style&0xc000 != 0x4000 || style&0x80 == 0 || style&ssNotify == 0 {
			t.Errorf("%s: expected literal single-line text with end ellipsis and click support, got %#x", cls, style)
		}
	}
}

func TestWinRowPatchUpdatesCellBackground(t *testing.T) {
	// Use a hidden window so the real patch can invalidate its own handle.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), 0, 0, 0, 0, 80, 36, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer procDestroyWindow.Call(hwnd)
	h := &winHost{byNodeID: map[uint32]*winControl{}, brushCache: map[uint32]uintptr{}}
	defer h.cleanupGDI()
	row := func(cls string) *Node {
		return &Node{Tag: "div", Style: ParseStyle(cls, false), Children: []*Node{{Tag: "span", Text: "A & B"}}}
	}
	_, before := h.rec.Reconcile(row("bg-slate-50"))
	h.byNodeID[before.ID] = &winControl{hwnd: hwnd, node: before.Node, boxStyle: before.Node.Style}
	cell := &winControl{parentBg: before.Node.Style.Bg}
	h.byNodeID[before.Children[0].ID] = cell
	for _, cls := range []string{"bg-emerald-50", "bg-slate-50"} {
		ops, after := h.rec.Reconcile(row(cls))
		h.applyWinOps(ops, after)
		if cell.parentBg != after.Node.Style.Bg {
			t.Fatalf("unchanged cell lost %s when toggling row", cls)
		}
	}
}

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
