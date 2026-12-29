//go:build windows && !tailnative_web

package tailnative

import (
	"fmt"
	"os"
	"testing"
	"unsafe"
)

// Run explicitly on a Windows desktop. All interactions target HWNDs on
// the driver's locked UI thread, without sending system-wide input.
func TestWindowsNativeUI(t *testing.T) {
	if os.Getenv("TN_WINDOWS_NATIVE") != "1" {
		t.Skip("set TN_WINDOWS_NATIVE=1 to open the Win32 test windows")
	}
	p := &winNativeProbe{App: New("TailNative UI test", 360, 180)}
	p.tpl = `<div class="p-3 gap-2">{{range .}}<input key="{{.ID}}" id="{{.ID}}" type="{{.Kind}}" value="{{.Value}}" class="h-9 {{.Width}}"/>{{end}}</div>`
	p.fields = []winNativeField{{"draft", "text", "", "w-48"}, {"mode", "text", "initial", "w-48"}}
	p.data = p.fields
	if err := (winDriver{}).run(p); err != nil {
		t.Fatal(err)
	}
	if p.err != nil {
		t.Fatal(p.err)
	}
	if p.host == nil || !p.host.closed || activeWinHost != nil {
		t.Fatal("UI probe did not run or main window did not shut down")
	}
}

type winNativeField struct{ ID, Kind, Value, Width string }

type winNativeProbe struct {
	*App
	fields []winNativeField
	host   *winHost
	err    error
}

// Queue the check before the initial render. WM_APP wakes the real message
// loop after ShowWindow. Report failures only after unwinding the WndProc.
func (p *winNativeProbe) attachCallbacks(cb hostCallbacks) {
	p.App.attachCallbacks(cb)
	p.Dispatch(func() {
		defer p.Quit()
		p.host = activeWinHost
		if p.host == nil || p.host.mainHwnd == 0 {
			p.err = fmt.Errorf("missing Win32 host")
			return
		}
		if p.err = p.checkEdits(); p.err == nil {
			p.err = p.checkWindows()
		}
	})
}

func (p *winNativeProbe) field(id string) *winControl {
	for _, c := range p.host.ctrls {
		if c.node.ID == id && c.hwnd != 0 {
			return c
		}
	}
	return nil
}

func (p *winNativeProbe) checkEdits() error {
	h := p.host
	draft, mode := p.field("draft"), p.field("mode")
	if draft == nil || mode == nil {
		return fmt.Errorf("failed to mount both EDIT controls")
	}
	procSetFocus.Call(draft.hwnd)
	const text = "native draft"
	if ok, _, err := procSetWindowTextW.Call(draft.hwnd, uintptr(unsafe.Pointer(u16(text)))); ok == 0 {
		return fmt.Errorf("set EDIT text: %w", err)
	}
	procSendMessageW.Call(draft.hwnd, emSetSel, 1, 5)

	// Reorder keyed siblings and patch an unbound draft's geometry. Only
	// switching between secure and ordinary fields requires a new HWND.
	p.fields[0].Width = "w-56"
	p.fields[0], p.fields[1] = p.fields[1], p.fields[0]
	styleOf := modUser32.NewProc("GetWindowLongW")
	const gwlStyle = ^uintptr(15) // GWL_STYLE = -16
	for _, step := range []struct {
		kind, value     string
		secure, remount bool
	}{
		{"text", "plain", false, false},
		{"password", "masked", true, true},
		{"password", "updated", true, false},
		{"text", "restored", false, true},
	} {
		p.fields[0].Kind, p.fields[0].Value = step.kind, step.value
		if err := h.rerender(); err != nil {
			return err
		}
		prev := mode
		mode = p.field("mode")
		if mode == nil || (mode != prev) != step.remount || (mode.nodeID != prev.nodeID) != step.remount {
			return fmt.Errorf("%s: incorrect EDIT identity", step.value)
		}
		if step.remount && (h.byHwnd[prev.hwnd] == prev || h.byID[prev.id] != nil || h.byNodeID[prev.nodeID] != nil) {
			return fmt.Errorf("%s: stale EDIT registration", step.value)
		}
		style, _, _ := styleOf.Call(mode.hwnd, gwlStyle)
		if style&wsChild == 0 || (style&esPassword != 0) != step.secure || readHwndText(mode.hwnd) != step.value {
			return fmt.Errorf("%s: unexpected EDIT style %#x or value", step.value, style)
		}
		focus, _, _ := procGetFocus.Call()
		sel, _, _ := procSendMessageW.Call(draft.hwnd, emGetSel, 0, 0)
		if p.field("draft") != draft || focus != draft.hwnd || uint32(sel) != 5<<16|1 || readHwndText(draft.hwnd) != text {
			return fmt.Errorf("%s: draft lost identity, focus, selection or text (focus=%#x, selection=%#x)", step.value, focus, sel)
		}
	}
	return nil
}

func (p *winNativeProbe) checkWindows() error {
	h := p.host
	isWindow := modUser32.NewProc("IsWindow")
	const tpl = `<div><div><input value="secondary"/><button>OK</button></div></div>`
	for i := range 4 {
		w := p.OpenWindow("TailNative secondary test", 260, 160, tpl, nil)
		p.drainQueue()
		if w == nil || len(h.subWins) != 1 || h.subWins[0].handle != w || len(h.subWins[0].ctrls) != 4 {
			return fmt.Errorf("cycle %d: failed to mount secondary window", i)
		}
		sw := h.subWins[0]
		children := sw.ctrls
		for _, c := range children {
			if c.hwnd == 0 || h.byHwnd[c.hwnd] != c || h.byID[c.id] != c {
				return fmt.Errorf("cycle %d: missing secondary control %d", i, c.id)
			}
		}
		if i%2 == 1 {
			procSendMessageW.Call(sw.hwnd, wmClose, 0, 0)
		}
		w.Close()
		w.Close()
		p.drainQueue()
		// Check immediately on the creating thread before creating more HWNDs.
		if alive, _, _ := isWindow.Call(sw.hwnd); alive != 0 || len(h.subWins) != 0 || len(sw.ctrls) != 0 {
			return fmt.Errorf("cycle %d: secondary window survived close", i)
		}
		for _, c := range children {
			if alive, _, _ := isWindow.Call(c.hwnd); alive != 0 || h.byHwnd[c.hwnd] != nil || h.byID[c.id] != nil {
				return fmt.Errorf("cycle %d: stale secondary control %d", i, c.id)
			}
		}
		if h.closed || len(h.ctrls) != 3 || len(h.byID) != 3 || len(h.byHwnd) != 3 || len(h.byNodeID) != 3 {
			return fmt.Errorf("cycle %d: host indexes did not return to the main tree", i)
		}
		for _, c := range h.ctrls {
			if alive, _, _ := isWindow.Call(c.hwnd); alive == 0 || h.byHwnd[c.hwnd] != c || h.byID[c.id] != c || h.byNodeID[c.nodeID] != c {
				return fmt.Errorf("cycle %d: lost main control %d", i, c.id)
			}
		}
	}
	return nil
}
