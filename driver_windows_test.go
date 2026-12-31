//go:build windows && !tailnative_web

package tailnative

import (
	"runtime"
	"strconv"
	"syscall"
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

// A dialog may disable a button while pending notifications are in flight.
func TestWinDisabledButtonDoesNotEmitQueuedCommand(t *testing.T) {
	app := New("test", 120, 80).On("edit", func(Event) { t.Error("disabled click escaped the dialog") })
	c := &winControl{id: 7, hwnd: 91, node: &Node{Tag: "button", Disabled: true}, events: map[string]string{"click": "edit"}}
	h := &winHost{host: app, byHwnd: map[uintptr]*winControl{c.hwnd: c}}
	h.handleCommand(uintptr(c.id), c.hwnd)
}

func TestWinContextMenuDialogAndEscape(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	state := struct{ Menu, Dialog bool }{}
	var calls []Event
	app := New("test", 320, 180).
		On("open", func(e Event) { calls = append(calls, e); state.Menu = true }).
		On("choose", func(e Event) { calls = append(calls, e); state.Menu, state.Dialog = false, true }).
		On("edit", func(e Event) { calls = append(calls, e) }).
		OnKeyWhen("escape", func() bool { return state.Menu || state.Dialog }, func(Event) {
			state.Menu, state.Dialog = false, false
		})
	app.data = &state
	app.tpl = `<div>
		<button key="row" value="item-7" on:click="edit" on:contextmenu="open">Record</button>
		{{if .Dialog}}<div key="dialog" overlay="dialog" class="w-48 h-28 bg-white"><button>OK</button></div>{{end}}
		<div key="toast" overlay="toast" class="w-72 h-12 bg-white">Saved</div>
		{{if .Menu}}<div key="menu" overlay="menu" class="w-48 h-28 bg-white">
			<button value="archive" on:click="choose">Archive</button>
		</div>{{end}}
	</div>`
	hInst, _, _ := procGetModuleHandleW.Call(0)
	h := &winHost{
		host: app, hInst: hInst, dpi: 96, width: 320, height: 180,
		wndProcCB: syscall.NewCallback(winWndProc),
		byID:      map[uint16]*winControl{}, byNodeID: map[uint32]*winControl{}, byHwnd: map[uintptr]*winControl{},
		fontCache: map[winFontKey]uintptr{}, brushCache: map[uint32]uintptr{},
	}
	prev := activeWinHost
	activeWinHost = h
	defer func() { activeWinHost = prev }()
	defer h.cleanupGDI()
	if err := h.registerClasses(); err != nil {
		t.Fatal(err)
	}
	// Use a hidden parent. Its destruction must not post WM_QUIT.
	parent, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), 0, 0, 0, 0, 320, 180, 0, 0, hInst, 0)
	if parent == 0 {
		t.Fatal(err)
	}
	defer procDestroyWindow.Call(parent)
	h.mainHwnd = parent
	if err := h.rerender(); err != nil {
		t.Fatal(err)
	}
	rn := h.rec.Prev()
	frame := h.byNodeID[rn.ID]
	row := h.byNodeID[rn.Children[0].ID]
	if frame == nil || row == nil || row.hwnd == 0 {
		t.Fatal("record not mounted")
	}

	getTop := modUser32.NewProc("GetTopWindow")
	checkTop := func(kind string) *ReconciledNode {
		t.Helper()
		children := h.rec.Prev().Children
		rn := children[len(children)-1]
		top, _, _ := getTop.Call(frame.hwnd)
		if panel := h.byNodeID[rn.ID]; rn.Node.Overlay != kind || panel == nil || panel.hwnd == 0 || top != panel.hwnd {
			t.Fatalf("expected %s above its siblings", kind)
		}
		return rn
	}
	checkTop("toast")
	// DefWindowProc forwards pointer and keyboard requests from BUTTON to the containing box.
	for _, coords := range []uintptr{0x00200020, ^uintptr(0)} {
		calls = nil
		procSendMessageW.Call(row.hwnd, 0x007B, row.hwnd, coords) // WM_CONTEXTMENU
		if len(calls) != 1 || calls[0].Name != "open" || calls[0].Value != "item-7" || row.node.Disabled {
			t.Fatalf("context did not open a non-modal menu: %+v", calls)
		}
		menu := checkTop("menu")
		item := h.byNodeID[menu.Children[0].ID]
		procSendMessageW.Call(h.byNodeID[menu.ID].hwnd, wmCommand, uintptr(item.id), item.hwnd)
		if len(calls) != 2 || calls[1].Name != "choose" || calls[1].Value != "archive" || !row.node.Disabled {
			t.Fatalf("menu did not open a modal dialog: %+v", calls)
		}
		checkTop("dialog")
		if h.byNodeID[item.nodeID] != nil {
			t.Fatal("stale menu action survived the transition")
		}
		procSendMessageW.Call(frame.hwnd, 0x007B, row.hwnd, coords)
		h.handleCommand(uintptr(row.id), row.hwnd)
		if len(calls) != 2 {
			t.Fatalf("disabled event delivered: %+v", calls)
		}
		esc := winMsg{message: wmKeyDown, wParam: 0x1B}
		if !h.handleKeyMsg(&esc) || state.Dialog || row.node.Disabled || h.handleKeyMsg(&esc) {
			t.Fatal("Escape did not dismiss exactly one open dialog")
		}
		checkTop("toast")
		h.handleCommand(uintptr(row.id), row.hwnd)
		if len(calls) != 3 || calls[2].Name != "edit" || calls[2].Value != "item-7" {
			t.Fatalf("primary action crossed or lost: %+v", calls)
		}
	}
}

func TestWinMenuKeys(t *testing.T) {
	for vk, want := range map[uintptr]string{
		0x26: "up", 0x28: "down", 0x1B: "escape", 0x0D: "enter",
		0x20: "space", 'A': "a", '9': "9", 0x10: "",
	} {
		if got := winKeyName(vk); got != want {
			t.Errorf("virtual key %#x: got %q, want %q", vk, got, want)
		}
	}
}

func TestWinInputKeyBindings(t *testing.T) {
	c := &winControl{node: &Node{Tag: "input"}, events: map[string]string{"up": "prev", "down": "next", "escape": "dismiss", "submit": "commit"}}
	for key, want := range map[uintptr]string{vkUp: "prev", vkDown: "next", vkEscape: "dismiss", vkReturn: "commit", vkSpace: "", 0xe5: "", 'Z': ""} {
		if got := c.inputAction(key, false); got != want {
			t.Errorf("key %#x: got %q, want %q", key, got, want)
		}
		if key != vkReturn && c.inputAction(key, true) != "" {
			t.Errorf("stole modified key %#x", key)
		}
	}
	delete(c.events, "down")
	if c.inputAction(vkDown, false) != "" {
		t.Fatal("unbound key consumed")
	}
	c.node.Disabled = true
	if c.inputAction(vkReturn, false) != "" {
		t.Fatal("disabled input submit")
	}
	c.node.Disabled = false
	c.node.Tag = "textarea"
	if c.inputAction(vkUp, false) != "" || c.inputAction(vkReturn, false) != "" {
		t.Fatal("textarea cursor or newline stolen")
	}
}

func TestWinScrollGeometryAndEvents(t *testing.T) {
	var values string
	app := New("test", 400, 360).On("list", func(e Event) {
		if e.Name != "list" {
			t.Fatal(e.Name)
		}
		values += e.Value + " "
	})
	list := &winControl{hwnd: 1, node: &Node{Style: Style{ScrollY: true}}, events: map[string]string{"scroll": "list"}, scrollY: 151}
	row := &winControl{hwnd: 2, parent: list, node: &Node{Tag: "div"}}
	button := &winControl{hwnd: 3, parent: row, node: &Node{Tag: "button"}}
	h := &winHost{host: app, dpi: 144, byHwnd: map[uintptr]*winControl{1: list, 2: row, 3: button}}
	if h.scrollAncestor(3) != list || h.scrollAncestor(4) != nil {
		t.Fatal("wheel over child did not find list")
	}
	if h.dpi.childY(list, 120) != 29 || h.dpi.childY(row, 8) != 12 || h.dpi.childY(nil, 6) != 9 {
		t.Fatal("apply the scroll offset once on mount and patch, in device pixels")
	}
	list.scrollPending = true
	h.deliverScroll(1)
	list.scrollPending = true
	h.deliverScroll(1)
	list.scrollY, list.scrollPending = 0, true
	h.deliverScroll(1)
	list.node.Disabled, list.scrollY, list.scrollPending = true, 180, true
	h.deliverScroll(1)
	list.node.Disabled, list.scrollPending = false, true
	delete(h.byHwnd, 1)
	h.deliverScroll(1)
	if values != "100 0 " {
		t.Fatalf("got %q", values)
	}
}

func TestWinScrollRangeAfterChildOnlyPatch(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), 0, wsVScroll, 0, 0, 320, 360, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer procDestroyWindow.Call(hwnd)
	h := &winHost{dpi: 96, byNodeID: map[uint32]*winControl{}}
	page := func(total float64) *Node {
		return &Node{Tag: "div", H: 360, Style: Style{ScrollY: true}, Children: []*Node{{Tag: "div", H: total}}}
	}
	_, initial := h.rec.Reconcile(page(20000))
	c := &winControl{hwnd: hwnd, node: initial.Node}
	h.byNodeID[initial.ID] = c
	h.setScrollRange(c, initial.Node)
	h.handleVScroll(c, 0, -120)
	if c.scrollY != 60 {
		t.Fatalf("wheel offset %d", c.scrollY)
	}
	h.handleVScroll(c, sbBottom, 0)
	if c.scrollY != 19640 {
		t.Fatalf("bottom offset %d", c.scrollY)
	}
	// The container has no update op when only the last spacer shrinks.
	ops, next := h.rec.Reconcile(page(440))
	h.applyWinOps(ops, next)
	si := scrollInfo{cbSize: uint32(unsafe.Sizeof(scrollInfo{})), fMask: sifAll}
	procGetScrollInfo.Call(hwnd, sbVert, uintptr(unsafe.Pointer(&si)))
	if si.nMax != 439 || si.nPage != 360 || si.nPos != 80 || c.scrollY != si.nPos || c.scrollPending {
		t.Fatalf("offset or range mismatch after shrink: %+v", si)
	}
}

func TestWinRecycledScrollWindow(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	rows := make([]string, 100)
	for i := range rows {
		rows[i] = strconv.Itoa(i)
	}
	var picked string
	app := New("test", 320, 160).On("pick", func(e Event) { picked = e.Value })
	app.data = rows
	app.tpl = `<div class="overflow-y-auto">{{range .}}<button class="h-[40px]" key="{{.}}" value="{{.}}" on:click="pick">Row {{.}}</button>{{end}}</div>`
	inst, _, _ := procGetModuleHandleW.Call(0)
	h := &winHost{
		host: app, hInst: inst, dpi: 144, width: 320, height: 160,
		wndProcCB: syscall.NewCallback(winWndProc),
		byID:      map[uint16]*winControl{}, byNodeID: map[uint32]*winControl{}, byHwnd: map[uintptr]*winControl{},
		fontCache: map[winFontKey]uintptr{}, brushCache: map[uint32]uintptr{},
	}
	prev := activeWinHost
	activeWinHost = h
	defer func() { activeWinHost = prev }()
	defer h.cleanupGDI()
	if err := h.registerClasses(); err != nil {
		t.Fatal(err)
	}
	parent, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), 0, 0, 0, 0, 480, 240, 0, 0, inst, 0)
	if parent == 0 {
		t.Fatal(err)
	}
	defer procDestroyWindow.Call(parent)
	h.mainHwnd = parent
	render := func() {
		t.Helper()
		if err := h.rerender(); err != nil {
			t.Fatal(err)
		}
	}
	render()
	list := h.byNodeID[h.rec.Prev().ID]
	if list == nil || list.docH != 6000 || list.pageH != 240 || len(h.ctrls) > 20 {
		t.Fatalf("unexpected native viewport: %d controls, list %+v", len(h.ctrls), list)
	}
	initial := make(map[*winControl]bool)
	for _, c := range h.ctrls {
		if c.node.Tag == "button" {
			initial[c] = true
		}
	}
	render() // Rebind even when Reconcile returns no patches.
	if list.node != h.root || !h.lists.managed(list.node) {
		t.Fatal("no-op render lost list binding")
	}
	h.handleVScroll(list, sbBottom, 0)
	h.handleVScroll(list, 0, 120)
	if top, ok := h.lists.offset(list.node); !ok || top != 3800 || !list.scrollPending {
		t.Fatalf("latest offset %v, pending %v", top, list.scrollPending)
	}
	peek := modUser32.NewProc("PeekMessageW")
	var msg winMsg
	pop := func() bool {
		ok, _, _ := peek.Call(uintptr(unsafe.Pointer(&msg)), list.hwnd, wmScrollEvent, wmScrollEvent, 1 /* PM_REMOVE */)
		return ok != 0
	}
	if !pop() || msg.message != wmScrollEvent {
		t.Fatal("missing deferred scroll")
	}
	procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	if pop() || list.scrollPending || list.scrollY != 5700 || len(h.ctrls) > 20 {
		t.Fatal("wheel events did not coalesce at the final offset")
	}
	var recycled *winControl
	for _, c := range h.ctrls {
		if initial[c] && c.node.Y >= 3800 && c.node.Y < 3960 {
			recycled = c
			break
		}
	}
	if recycled == nil || readHwndText(recycled.hwnd) != "Row "+recycled.node.Value {
		t.Fatal("visible button did not reuse and update an existing HWND")
	}
	want := strconv.Itoa(int(recycled.node.Y / 40))
	h.handleCommand(uintptr(recycled.id), recycled.hwnd)
	if picked != want {
		t.Fatalf("recycled button sent %q, want %q", picked, want)
	}
	// Move one record above the viewport without changing the native range.
	copy(rows[1:], rows[:len(rows)-1])
	rows[0] = "99"
	render()
	if list.scrollY != 5760 || list.docH != 6000 || list.scrollPending {
		t.Fatalf("anchor not restored at unchanged document height: %d", list.scrollY)
	}
}

func TestWinCommandFocusMountOnly(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	parent, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), 0, 0, 0, 0, 320, 160, 0, 0, 0, 0)
	if parent == 0 {
		t.Fatal(err)
	}
	defer procDestroyWindow.Call(parent)
	h := &winHost{dpi: 96, mainHwnd: parent, byHwnd: map[uintptr]*winControl{}, byID: map[uint16]*winControl{}, fontCache: map[winFontKey]uintptr{}}
	defer h.cleanupGDI()
	mount := func(typ string, disabled bool) *winControl {
		t.Helper()
		n := &Node{Tag: "input", Type: typ, Disabled: disabled, W: 200, H: 32}
		before := len(h.ctrls)
		h.mountTree(parent, nil, n, Color{}, &h.ctrls)
		if len(h.ctrls) != before+1 {
			t.Fatal("EDIT was not mounted")
		}
		return h.ctrls[before]
	}
	mount("text", false)
	mount("search-command", true)
	if h.cmdFocus != 0 {
		t.Fatal("ordinary or disabled input requested focus")
	}
	c := mount("search-command", false)
	if h.cmdFocus != c.hwnd {
		t.Fatal("new command input did not request focus")
	}
	h.cmdFocus = 0
	next := *c.node
	next.Value = "demo"
	h.patchWinControl(c, &next)
	if h.cmdFocus != 0 {
		t.Fatal("editing requested focus a second time")
	}
}

func TestWinDropRebind(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	hwnd, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), 0, 0, 0, 0, 40, 32, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer procDestroyWindow.Call(hwnd)
	n := &Node{Tag: "div", Type: "drag-source", Value: "a", W: 40, H: 32, Events: map[string]string{"drop": "move", "dragover": "over"}}
	target := &Node{Tag: "div", Type: "drop-target", Value: "b", W: 40, H: 32, Events: n.Events}
	c := &winControl{hwnd: hwnd, node: n, events: n.Events}
	h := &winHost{dpi: 96}
	h.startPointer(c, winPoint{})
	h.drag.drop.update(target, n, 24, 24, false)
	changed := *n
	changed.Disabled = true
	h.patchWinControl(c, &changed)
	h.patchWinControl(c, n)
	if ev := h.drag.drop.update(target, n, 24, 24, true); ev.Name != "over" || ev.Value != "a\n" {
		t.Fatalf("restored source delivered stale drop: %+v", ev)
	}
}

func TestWinDividerDrag(t *testing.T) {
	var got string
	h := &winHost{dpi: 144, host: New("test", 400, 310).On("resize", func(e Event) { got += e.Value + " " }), byHwnd: map[uintptr]*winControl{}}
	n := &Node{Tag: "div", Type: "split-x", X: 144, Y: 50, Events: map[string]string{"drag": "resize"}}
	c := &winControl{node: n, hwnd: 1, events: n.Events}
	h.byHwnd[1] = c
	h.byHwnd[2] = &winControl{node: &Node{Tag: "div"}, parent: c, hwnd: 2}
	if h.pointerTarget(2) != c || h.pointerTarget(3) != nil {
		t.Fatal("decoration should reach its containing splitter")
	}
	h.startPointer(c, winPoint{x: -500, y: 24})
	h.movePointer(winPoint{x: -350, y: 40}, false)
	n.X = 222 // application clamped the position
	h.movePointer(winPoint{x: -335, y: 50}, false)
	h.movePointer(winPoint{x: -335, y: 60}, false)
	if got != "244 254 " {
		t.Fatalf("horizontal values %q", got)
	}
	n.Disabled = true
	if h.pointerTarget(1) != nil {
		t.Fatal("disabled splitter")
	}
	h.movePointer(winPoint{x: 40}, false)
	n.Disabled = false
	n.Type = "split-y"
	h.startPointer(c, winPoint{x: 10, y: 30})
	h.movePointer(winPoint{x: 80, y: 105}, false)
	h.movePointer(winPoint{x: 40, y: -90}, false)
	delete(h.byHwnd, 1)
	h.movePointer(winPoint{y: 240}, false)
	if got != "244 254 100 0 " {
		t.Fatalf("vertical and stale drag %q", got)
	}
}

func TestWinDropGesture(t *testing.T) {
	source := &Node{Tag: "div", Type: "drag-source", Value: "a", W: 32, H: 32, Events: map[string]string{"drop": "move", "dragover": "over"}}
	target := &Node{Tag: "div", Type: "drop-target", Value: "b", X: 210, Y: 70, W: 60, H: 40, Events: map[string]string{"drop": "move"}}
	root := &Node{Tag: "div", W: 300, H: 200, Children: []*Node{source, target}}
	var got string
	observe := func(e Event) { got += e.Name + "=" + e.Value + ";" }
	c := &winControl{node: source, hwnd: 1, events: source.Events}
	h := &winHost{dpi: 144, root: root, host: New("test", 300, 200).On("move", observe).On("over", observe),
		byHwnd: map[uintptr]*winControl{1: c, 2: {node: &Node{Tag: "div"}, parent: c, hwnd: 2}}}
	if h.pointerTarget(2) != c {
		t.Fatal("decoration blocked drag")
	}
	h.startPointer(c, winPoint{x: 12, y: 22})
	h.movePointer(winPoint{x: 320, y: 109}, false)
	h.movePointer(winPoint{x: 330, y: 120}, false)
	h.movePointer(winPoint{x: 330, y: 120}, true)
	if got != "over=a\nb;move=a\nb;" {
		t.Fatalf("150%% DPI drop result %q", got)
	}
	got = ""
	h.startPointer(c, winPoint{x: 8, y: 8})
	h.movePointer(winPoint{x: 324, y: 120}, false)
	source.Disabled = true
	h.movePointer(winPoint{x: 324, y: 120}, true)
	if h.pointerTarget(2) != nil || got != "over=a\nb;over=a\n;" {
		t.Fatalf("disabled result %q", got)
	}
}

func TestWinCanvasPaintFitAndPatches(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	screen, _, _ := procGetDC.Call(0)
	if screen == 0 {
		t.Fatal("screen DC unavailable")
	}
	defer procReleaseDC.Call(0, screen)
	dc, _, _ := procCreateCompatibleDC.Call(screen)
	if dc == 0 {
		t.Fatal("memory DC unavailable")
	}
	defer procDeleteDC.Call(dc)
	bitmap, _, _ := modGdi32.NewProc("CreateCompatibleBitmap").Call(screen, 200, 100)
	if bitmap == 0 {
		t.Fatal("bitmap unavailable")
	}
	defer procDeleteObject.Call(bitmap)
	old, _, _ := procSelectObject.Call(dc, bitmap)
	defer procSelectObject.Call(dc, old)
	rect := winRect{right: 200, bottom: 100}
	bg, _, _ := procCreateSolidBrush.Call(0xffffff)
	defer procDeleteObject.Call(bg)
	procFillRect.Call(dc, uintptr(unsafe.Pointer(&rect)), bg)
	pixel := modGdi32.NewProc("GetPixel")
	check := func(x, y, want uintptr) {
		t.Helper()
		if got, _, _ := pixel.Call(dc, x, y); got != want {
			t.Fatalf("pixel %d,%d=%06x want %06x", x, y, got, want)
		}
	}
	n := &Node{Tag: "canvas", W: 200, H: 100, Value: "C1 50 50\nR 2 2 40 40 0 112233\nE 10 10 30 20 0 ff6600\nL 5 20 45 20 2 0000ff"}
	scene := winCanvas(n.Value)
	if scene == nil {
		t.Fatal("invalid scene")
	}
	drawWinCanvas(dc, scene, 200, 100)
	check(30, 40, 0xffffff)
	check(60, 20, 0x332211)
	check(100, 30, 0x0066ff)
	check(100, 40, 0xff0000)
	hwnd, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), 0, 0, 0, 0, 200, 100, 0, 0, 0, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	defer procDestroyWindow.Call(hwnd)
	h := &winHost{dpi: 96}
	c := &winControl{hwnd: hwnd, node: n, scene: scene}
	next := *n
	next.W = 180
	h.patchWinControl(c, &next)
	if c.scene != scene {
		t.Fatal("resize decoded scene again")
	}
	invalid := next
	invalid.Value += "\ninvalid"
	h.patchWinControl(c, &invalid)
	if c.scene != nil {
		t.Fatal("stale drawing after invalid patch")
	}
}

func TestWinStageCanvasStaysBehindReplacedControl(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	state := struct {
		Key    string
		X      int
		Dialog bool
	}{Key: "first", X: 50}
	app := New("test", 320, 180)
	app.data = &state
	app.tpl = `<div><div type="stage" class="w-[300px] h-[160px]">
  <canvas key="back" value="C1 300 160"/>
  <button key="{{.Key}}" x="{{.X}}" y="40" class="w-24 h-10">Open</button>
 </div>{{if .Dialog}}<div key="dialog" overlay="dialog" class="w-48 h-28 bg-white">Busy</div>{{end}}</div>`
	inst, _, _ := procGetModuleHandleW.Call(0)
	h := &winHost{
		host: app, hInst: inst, dpi: 96, width: 320, height: 180,
		wndProcCB: syscall.NewCallback(winWndProc),
		byID:      map[uint16]*winControl{}, byNodeID: map[uint32]*winControl{}, byHwnd: map[uintptr]*winControl{},
		fontCache: map[winFontKey]uintptr{}, brushCache: map[uint32]uintptr{},
	}
	prev := activeWinHost
	activeWinHost = h
	defer func() { activeWinHost = prev }()
	defer h.cleanupGDI()
	if err := h.registerClasses(); err != nil {
		t.Fatal(err)
	}
	parent, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), 0, 0, 0, 0, 320, 180, 0, 0, inst, 0)
	if parent == 0 {
		t.Fatal(err)
	}
	defer procDestroyWindow.Call(parent)
	h.mainHwnd = parent
	getTop := modUser32.NewProc("GetTopWindow")
	var retained *winControl
	check := func() {
		t.Helper()
		if err := h.rerender(); err != nil {
			t.Fatal(err)
		}
		root := h.rec.Prev()
		stage := root.Children[0]
		layer := h.byNodeID[stage.Children[0].ID]
		if layer == nil || layer.scene == nil || retained != nil && layer != retained {
			t.Fatal("lost backdrop")
		}
		retained = layer
		if top, _, _ := getTop.Call(h.byNodeID[stage.ID].hwnd); top != h.byNodeID[stage.Children[1].ID].hwnd {
			t.Fatalf("canvas over %s", state.Key)
		}
		if top, _, _ := getTop.Call(h.byNodeID[root.ID].hwnd); top != h.byNodeID[root.Children[len(root.Children)-1].ID].hwnd {
			t.Fatal("stage disturbed an outer overlay")
		}
	}
	check()
	state.X = 85
	check()
	state.Dialog = true
	check()
	state.Key = "second"
	check()
	state.Dialog = false
	check()
}

// Window.Close uses DestroyWindow directly while the title-bar close button
// enters through WM_CLOSE. Neither path may leave stale HWNDs for a later update.
func TestWinSubWindowClosePaths(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	inst, _, _ := procGetModuleHandleW.Call(0)
	h := &winHost{host: New("main", 360, 220), hInst: inst, dpi: 96, wndProcCB: syscall.NewCallback(winWndProc),
		byID: map[uint16]*winControl{}, byHwnd: map[uintptr]*winControl{}, fontCache: map[winFontKey]uintptr{}, brushCache: map[uint32]uintptr{}}
	prev := activeWinHost
	activeWinHost = h
	defer func() { activeWinHost = prev }()
	defer h.cleanupGDI()
	if err := h.registerClasses(); err != nil {
		t.Fatal(err)
	}
	for _, direct := range []bool{true, false} {
		hwnd, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(winClassName))), 0, wsOverlappedWindow, 0, 0, 300, 180, 0, 0, inst, 0)
		if hwnd == 0 {
			t.Fatal(err)
		}
		sw := &winSubWindow{handle: &Window{}, hwnd: hwnd, width: 300, height: 180, tpl: `<div><button>Close</button></div>`}
		h.subWins = append(h.subWins, sw)
		h.renderSubWindow(sw)
		if len(h.byID) != 2 || len(h.byHwnd) != 2 {
			t.Fatal("failed to mount secondary window")
		}
		if direct {
			h.closeSubWindow(sw.handle)
		} else {
			procSendMessageW.Call(hwnd, wmClose, 0, 0)
		}
		if len(h.subWins) != 0 || len(h.byID) != 0 || len(h.byHwnd) != 0 || h.subWins[:1][0] != nil {
			t.Fatalf("direct=%v: stale secondary window or native event bindings", direct)
		}
	}
}

func TestWinDisplayChangesPreserveMountedControls(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	app := New("main", 320, 160)
	app.tpl = `<div class="overflow-y-auto"><input class="w-40 h-12 text-base"/><div class="h-[600px]"></div></div>`
	inst, _, _ := procGetModuleHandleW.Call(0)
	h := &winHost{
		host: app, hInst: inst, dpi: 96, fontScale: 1, width: 320, height: 160,
		wndProcCB: syscall.NewCallback(winWndProc),
		byID:      map[uint16]*winControl{}, byNodeID: map[uint32]*winControl{}, byHwnd: map[uintptr]*winControl{},
		fontCache: map[winFontKey]uintptr{}, brushCache: map[uint32]uintptr{},
	}
	h.cfg.darkMode = "light"
	prev := activeWinHost
	activeWinHost = h
	defer func() { activeWinHost = prev }()
	defer h.cleanupGDI()
	SetTextMeasurer(winTextMeasurer{h, h.dpi})
	defer SetTextMeasurer(nil)
	if err := h.registerClasses(); err != nil {
		t.Fatal(err)
	}
	// Hidden borderless windows let us use exact client dimensions without
	// changing the desktop's monitor or accessibility settings.
	makeWindow := func() uintptr {
		t.Helper()
		const wsPopup = 0x80000000
		hwnd, _, err := procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(winClassName))), 0, wsPopup, 0, 0, 320, 160, 0, 0, inst, 0)
		if hwnd == 0 {
			t.Fatal(err)
		}
		return hwnd
	}
	h.mainHwnd = makeWindow()
	defer procDestroyWindow.Call(h.mainHwnd)
	defer func() { h.mainHwnd = 0 }()
	sw := &winSubWindow{hwnd: makeWindow(), dpi: 96, width: 320, height: 160, tpl: app.tpl}
	defer procDestroyWindow.Call(sw.hwnd)
	h.subWins = []*winSubWindow{sw}
	if err := h.rerender(); err != nil {
		t.Fatal(err)
	}
	if len(h.ctrls) != 3 || len(sw.ctrls) != 3 {
		t.Fatal("missing native controls")
	}
	mainEdit, subEdit := h.ctrls[1], sw.ctrls[1]
	base, original := mainEdit.node.Style.FontSize, mainEdit.font
	if original == 0 || subEdit.font != original {
		t.Fatal("expected a shared initial HFONT")
	}
	for _, c := range []*winControl{mainEdit, subEdit} {
		procSetWindowTextW.Call(c.hwnd, uintptr(unsafe.Pointer(u16("draft"))))
		procSendMessageW.Call(c.hwnd, emSetSel, 1, 4)
		h.handleVScroll(c.parent, 0, -120)
	}
	change := func(hwnd uintptr, dpi winDPI) {
		rect := winRect{right: int32(dpi.scale(320)), bottom: int32(dpi.scale(160))}
		procSendMessageW.Call(hwnd, wmDPIChanged, uintptr(dpi)*0x10001, uintptr(unsafe.Pointer(&rect)))
	}
	change(sw.hwnd, 144)
	if sw.dpi != 144 || h.dpi != 96 || sw.width != 320 || sw.height != 160 || subEdit.font == original || mainEdit.font != original ||
		subEdit.parent.scrollY != 90 || subEdit.parent.pageH != 240 || mainEdit.parent.scrollY != 60 {
		t.Fatalf("secondary DPI affected main window or lost logical offset: %d/%d, %d/%d", sw.dpi, h.dpi, subEdit.parent.scrollY, mainEdit.parent.scrollY)
	}
	change(h.mainHwnd, 192)
	if h.dpi != 192 || h.width != 320 || h.height != 160 || mainEdit.font == original || mainEdit.parent.scrollY != 120 || mainEdit.parent.pageH != 320 ||
		sw.dpi != 144 || subEdit.parent.scrollY != 90 {
		t.Fatal("main DPI did not refresh unchanged logical geometry independently")
	}
	// A forced color scheme must still accept accessibility broadcasts.
	// Seed a different value to exercise both increasing and decreasing scale.
	scale := winTextScale()
	if scale == 1 {
		h.fontScale = 1.75
		if err := h.renderMain(); err != nil {
			t.Fatal(err)
		}
		h.reflowSubWindow(sw)
	}
	procSendMessageW.Call(h.mainHwnd, wmSettingChange, 0, 0)
	if !h.settingsDue {
		t.Fatal("settings broadcast was ignored in light mode")
	}
	app.Dispatch(func() {}) // queued work may share the same wake
	h.processPending()
	if h.fontScale != scale || h.ctrls[1] != mainEdit || sw.ctrls[1] != subEdit {
		t.Fatal("text setting remounted controls or was ignored")
	}
	for _, c := range []*winControl{mainEdit, subEdit} {
		dpi := h.windowDPI(c.subWin)
		font, _, _ := procSendMessageW.Call(c.hwnd, 0x31 /* WM_GETFONT */, 0, 0)
		sel, _, _ := procSendMessageW.Call(c.hwnd, emGetSel, 0, 0)
		if c.node.Style.FontSize != base*scale || font != h.getFont(dpi, base*scale, c.node.Style.FontWeight, false) ||
			readHwndText(c.hwnd) != "draft" || uint32(sel) != 4<<16|1 {
			t.Fatalf("DPI %d: wrong scaled font, draft or selection", dpi)
		}
	}
}
