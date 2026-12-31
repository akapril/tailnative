//go:build darwin && !ios && arm64 && !tailnative_web

package tailnative

import (
	"bufio"
	"fmt"
	"math"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/ebitengine/purego/objc"
)

type id = objc.ID
type sel = objc.SEL
type rect struct{ x, y, w, h float64 }
type nsPoint struct{ x, y float64 }
type nsSize struct{ w, h float64 }

var selector = objc.RegisterName

func class(name string) id                  { return id(objc.GetClass(name)) }
func send(obj id, m string, args ...any) id { return obj.Send(selector(m), args...) }
func ns(value string) id                    { return send(class("NSString"), "stringWithUTF8String:", value) }
func str(obj id) string {
	if obj == 0 {
		return ""
	}
	return objc.Send[string](obj, selector("UTF8String"))
}
func release(obj id) {
	if obj != 0 {
		send(obj, "release")
	}
}

type widgetBinding struct {
	view          id
	frame         rect // Last native frame. Resize lays out node in place.
	extra         id   // progress fill layer, badge label, textarea NSTextView, or scroll NSScrollView
	doc           id   // document view for ScrollY containers
	virtual       bool
	vSync         bool
	vPool         []*widgetBinding
	lastScroll    int
	dark          bool
	vFirst, vLast int
	node          *Node
	events        map[string]string
	kids          []*widgetBinding
}

const virtualPoolLimit = 32

type subWindow struct {
	handle  *Window
	win     id
	content id
	width   float64
	height  float64
	tpl     string
	data    any
	root    *Node
	tree    *widgetBinding
}

type darwinHost struct {
	app                   id
	life                  hostLifecycle
	themePending          bool
	metricsPending        bool
	fontScale             float64
	win                   id
	content               id
	fxView                id
	statusItem            id
	popover               id
	target                id
	flippedClass          id
	dividerClass          id
	commandFocus          id
	drop                  dropGesture
	dragged               *widgetBinding
	dragStart, dragOrigin float64
	dragLast              string
	contextButton         id
	wakeEvent             id
	dark                  bool
	width, height         float64
	root                  *Node
	tree                  *widgetBinding
	byView                map[id]*widgetBinding
	byClip                map[id]*widgetBinding
	subWins               []*subWindow
	inAction              bool
	scrollPending         bool
	closed                bool
	menuActions           []func()
	host                  hostController
	cfg                   windowConfig
	mainThread            func() int32
}

type darwinDriver struct{}

func newPlatformDriver() platformDriver { return darwinDriver{} }

var activeHost *darwinHost

func (darwinDriver) run(host hostController) error {
	runtime.LockOSThread()

	cfg := host.windowConfig()
	pool := send(class("NSAutoreleasePool"), "new")
	h := &darwinHost{
		host:   host,
		cfg:    cfg,
		width:  cfg.width,
		height: cfg.height,
		byView: map[id]*widgetBinding{},
		byClip: map[id]*widgetBinding{},
	}
	activeHost = h
	defer func() { activeHost = nil }()
	SetTextMeasurer(macTextMeasurer{})
	defer SetTextMeasurer(nil)
	if err := h.initAppKit(); err != nil {
		send(pool, "drain")
		return err
	}

	host.attachCallbacks(hostCallbacks{
		wake:     h.wake,
		pick:     h.pickPath,
		save:     h.savePath,
		mbTitle:  h.setMenubarTitle,
		winTitle: h.setWindowTitle,
		resize:   h.resizeWindow,
		copyText: h.copyText,
		paste:    h.pasteText,
		alert:    h.showAlert,
		confirm:  h.showConfirm,
		openWin:  h.openSubWindow,
		closeWin: h.closeSubWindow,
		subTitle: h.setSubWindowTitle,
		quit:     func() { h.closed = true },
	})

	h.fontScale = macTextScale()
	h.installGlobalHotkeys()
	defer h.removeGlobalHotkeys()

	if wp := host.watchFilePath(); wp != "" && !cfg.bench && cfg.shotPath == "" {
		stop := make(chan struct{})
		defer close(stop)
		go watchFile(wp, defaultWatchInterval, stop, host.queueReload)
	}

	if cfg.menubar && cfg.shotPath == "" {
		h.createMenubar()
		h.syncTheme()
		if err := h.rerender(true); err != nil {
			send(pool, "drain")
			return err
		}
		h.observeActivation()
		defer h.stopObserving()
		send(pool, "drain")
		h.drainEvents(24)
		if cfg.bench {
			fmt.Printf("READY pid=%d\n", os.Getpid())
			os.Stdout.Sync()
			done := make(chan struct{})
			go func() {
				sc := bufio.NewScanner(os.Stdin)
				for sc.Scan() {
					if strings.TrimSpace(sc.Text()) == "quit" {
						break
					}
				}
				close(done)
			}()
			h.runLoopUntil(done)
			return nil
		}
		h.runLoopUntil(nil)
		return nil
	}

	h.createWindow()
	h.syncTheme()
	if err := h.rerender(true); err != nil {
		send(pool, "drain")
		return err
	}

	h.observeActivation()
	defer h.stopObserving()
	send(h.win, "center")
	send(h.win, "orderFrontRegardless")
	send(h.win, "displayIfNeeded")
	for _, spec := range host.takePendingWins() {
		h.openSubWindow(spec)
	}
	send(pool, "drain")

	h.drainEvents(24)

	if cfg.shotPath != "" {
		h.waitAndScreenshot(cfg.shotPath, time.Duration(cfg.shotDelay)*time.Millisecond)
		return nil
	}

	if cfg.bench {
		fmt.Printf("READY pid=%d\n", os.Getpid())
		os.Stdout.Sync()
		done := make(chan struct{})
		go func() {
			sc := bufio.NewScanner(os.Stdin)
			for sc.Scan() {
				if strings.TrimSpace(sc.Text()) == "quit" {
					break
				}
			}
			close(done)
		}()
		h.runLoopUntil(done)
		return nil
	}

	send(h.app, "activateIgnoringOtherApps:", true)
	h.runLoopUntil(nil)
	return nil
}

func (h *darwinHost) initAppKit() error {
	for _, name := range []string{"AppKit", "QuartzCore"} {
		if _, err := purego.Dlopen("/System/Library/Frameworks/"+name+".framework/"+name, purego.RTLD_NOW|purego.RTLD_GLOBAL); err != nil {
			return err
		}
	}
	purego.RegisterLibFunc(&h.mainThread, purego.RTLD_DEFAULT, "pthread_main_np")
	if h.mainThread() != 1 {
		return fmt.Errorf("tailnative must run on the main thread")
	}
	h.app = send(class("NSApplication"), "sharedApplication")
	if h.app == 0 {
		return fmt.Errorf("NSApplication unavailable")
	}
	policy := uintptr(0) // NSApplicationActivationPolicyRegular
	if h.cfg.bench || (h.cfg.menubar && h.cfg.shotPath == "") {
		policy = 1 // Accessory (menubar / bench: no dock icon)
	}
	send(h.app, "setActivationPolicy:", policy)
	send(h.app, "finishLaunching")

	const applicationDefined = 15
	ev := send(class("NSEvent"), "otherEventWithType:location:modifierFlags:timestamp:windowNumber:context:subtype:data1:data2:",
		uintptr(applicationDefined), struct{ x, y float64 }{}, uintptr(0), float64(0), uintptr(0), id(0), int16(0), uintptr(0), uintptr(0))
	h.wakeEvent = send(ev, "retain")

	fc, err := objc.RegisterClass("TailNativeFlippedView", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{
		{Cmd: selector("isFlipped"), Fn: func(self id, cmd sel) bool { return true }},
		{Cmd: selector("acceptsFirstMouse:"), Fn: func(self id, cmd sel, ev id) bool {
			return activeHost.acceptsDividerMouse(send(self, "superview"))
		}},
		{Cmd: selector("viewDidChangeEffectiveAppearance"), Fn: func(self id, cmd sel) {
			self.SendSuper(cmd)
			// AppKit is walking the view hierarchy. Defer any remount until
			// the event loop regains control, and only observe the root view.
			if h := activeHost; h != nil && self == h.content {
				h.themePending = true
			}
		}},
		{Cmd: selector("draggingEntered:"), Fn: func(self id, cmd sel, sender id) uintptr {
			if activeHost != nil && activeHost.host.hasDropHandler() {
				return 1 // NSDragOperationCopy
			}
			return 0
		}},
		{Cmd: selector("performDragOperation:"), Fn: func(self id, cmd sel, sender id) bool {
			if activeHost == nil || !activeHost.host.hasDropHandler() {
				return false
			}
			return activeHost.handleDrop(sender)
		}},
	})
	if err != nil {
		return err
	}
	h.flippedClass = id(fc)
	divider, err := objc.RegisterClass("TailNativeDivider", objc.GetClass("NSView"), nil, nil, []objc.MethodDef{
		{Cmd: selector("isFlipped"), Fn: func(self id, cmd sel) bool { return true }},
		{Cmd: selector("acceptsFirstMouse:"), Fn: func(self id, cmd sel, ev id) bool {
			return activeHost.acceptsDividerMouse(self)
		}},
		{Cmd: selector("resetCursorRects"), Fn: func(self id, cmd sel) {
			host := activeHost
			if host == nil {
				return
			}
			b := host.byView[self]
			if b == nil {
				return
			}
			cursor := ""
			switch splitAxis(b.node) {
			case "x":
				cursor = "resizeLeftRightCursor"
			case "y":
				cursor = "resizeUpDownCursor"
			default:
				if !dropEnabled(b.node) {
					return
				}
				cursor = "openHandCursor"
			}
			send(self, "addCursorRect:cursor:", objc.Send[rect](self, selector("bounds")), send(class("NSCursor"), cursor))
		}},
		{Cmd: selector("mouseDown:"), Fn: dividerMouse},
		{Cmd: selector("mouseDragged:"), Fn: dividerMouse},
		{Cmd: selector("mouseUp:"), Fn: dividerMouse},
	})
	if err != nil {
		return err
	}
	h.dividerClass = id(divider)

	// Use AppKit hit testing, including buttons in scroll views and secondary
	// windows. Ordinary buttons keep their original NSButton behavior.
	context, err := objc.RegisterClass("TailNativeContextButton", objc.GetClass("NSButton"), nil, nil, []objc.MethodDef{
		{Cmd: selector("rightMouseDown:"), Fn: func(self id, cmd sel, ev id) {
			if h := activeHost; h != nil {
				h.handleAction(self, "contextmenu")
			}
		}},
		{Cmd: selector("mouseDown:"), Fn: func(self id, cmd sel, ev id) {
			const control = 1 << 18
			if h := activeHost; h != nil && objc.Send[uintptr](ev, selector("modifierFlags"))&control != 0 {
				h.handleAction(self, "contextmenu")
				return
			}
			self.SendSuper(cmd, ev)
		}},
	})
	if err != nil {
		return err
	}
	h.contextButton = id(context)

	tc, err := objc.RegisterClass("TailNativeDelegate", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
		{Cmd: selector("onAction:"), Fn: func(self id, cmd sel, sender id) {
			if activeHost != nil {
				activeHost.handleAction(sender, "click")
			}
		}},
		{Cmd: selector("onMenuItem:"), Fn: func(self id, cmd sel, sender id) {
			if activeHost != nil {
				activeHost.handleMenuItem(sender)
			}
		}},
		{Cmd: selector("onScrollBounds:"), Fn: func(self id, cmd sel, notif id) {
			if activeHost != nil && notif != 0 {
				activeHost.handleScrollBounds(send(notif, "object"))
			}
		}},
		{Cmd: selector("togglePopover:"), Fn: func(self id, cmd sel, sender id) {
			if activeHost != nil {
				activeHost.togglePopover()
			}
		}},
		{Cmd: selector("controlTextDidChange:"), Fn: func(self id, cmd sel, notif id) {
			if activeHost != nil && notif != 0 {
				obj := send(notif, "object")
				activeHost.handleTextChange(obj)
			}
		}},
		{Cmd: selector("textDidChange:"), Fn: func(self id, cmd sel, notif id) {
			if activeHost != nil && notif != 0 {
				obj := send(notif, "object")
				activeHost.handleTextViewChange(obj)
			}
		}},
		{Cmd: selector("control:textView:doCommandBySelector:"), Fn: func(self id, cmd sel, control, tv id, command sel) bool {
			h := activeHost
			if h == nil {
				return false
			}
			b := h.byView[control]
			if b == nil {
				return false
			}
			if b.node.Tag == "textarea" && command == selector("insertNewline:") {
				send(tv, "insertNewlineIgnoringFieldEditor:", control)
				return true
			}
			// Let the text system interpret bindings and input methods first.
			flags := objc.Send[uintptr](send(h.app, "currentEvent"), selector("modifierFlags"))
			name := b.inputAction(command, objc.Send[bool](tv, selector("hasMarkedText")), flags)
			if name == "" || h.inAction {
				return false
			}
			h.inAction = true
			defer func() { h.inAction = false }()
			if !h.host.emitEvent(name, Event{Name: name, Value: str(send(tv, "string"))}) {
				return false
			}
			_ = h.rerender(false)
			return true
		}},
		{Cmd: selector("windowDidResize:"), Fn: func(self id, cmd sel, notif id) {
			if activeHost == nil {
				return
			}
			var obj id
			if notif != 0 {
				obj = send(notif, "object")
			}
			if sw := activeHost.findSubWindow(obj); sw != nil {
				activeHost.handleSubResize(sw)
				return
			}
			activeHost.handleResize()
		}},
		{Cmd: selector("onDisplayChange:"), Fn: func(self id, cmd sel, notif id) {
			if h := activeHost; h != nil && self == h.target && !h.closed {
				h.metricsPending = true
			}
		}},
		{Cmd: selector("onAppActive:"), Fn: func(self id, cmd sel, notif id) {
			if h := activeHost; h != nil && self == h.target && !h.closed {
				h.themePending = true
				h.metricsPending = true
				h.life.setActive(h.host, true)
			}
		}},
		{Cmd: selector("onAppInactive:"), Fn: func(self id, cmd sel, notif id) {
			if h := activeHost; h != nil && self == h.target && !h.closed {
				h.life.setActive(h.host, false)
			}
		}},
		{Cmd: selector("windowWillClose:"), Fn: func(self id, cmd sel, notif id) {
			if activeHost == nil {
				return
			}
			var obj id
			if notif != 0 {
				obj = send(notif, "object")
			}
			if sw := activeHost.findSubWindow(obj); sw != nil {
				activeHost.detachSubWindow(sw)
				return
			}
			activeHost.closed = true
		}},
	})
	if err != nil {
		return err
	}
	h.target = send(id(tc), "new")
	h.installMenu()
	return nil
}

func (h *darwinHost) observeActivation() {
	nc := send(class("NSNotificationCenter"), "defaultCenter")
	send(nc, "addObserver:selector:name:object:", h.target, selector("onAppActive:"), ns("NSApplicationDidBecomeActiveNotification"), h.app)
	send(nc, "addObserver:selector:name:object:", h.target, selector("onAppInactive:"), ns("NSApplicationDidResignActiveNotification"), h.app)
	for _, name := range []string{"NSWindowDidChangeBackingPropertiesNotification", "NSApplicationDidChangeScreenParametersNotification", "NSFontSetChangedNotification"} {
		send(nc, "addObserver:selector:name:object:", h.target, selector("onDisplayChange:"), ns(name), id(0))
	}
	// finishLaunching can activate the app before the first frame is ready.
	h.life.setActive(h.host, objc.Send[bool](h.app, selector("isActive")))
}

func (h *darwinHost) stopObserving() {
	pool := send(class("NSAutoreleasePool"), "new")
	send(send(class("NSNotificationCenter"), "defaultCenter"), "removeObserver:", h.target)
	send(pool, "drain")
}

func (h *darwinHost) installMenu() {
	menubar := send(class("NSMenu"), "new")
	appMenuItem := send(class("NSMenuItem"), "new")
	send(menubar, "addItem:", appMenuItem)
	appMenu := send(class("NSMenu"), "new")
	quitTitle := ns("Quit " + h.cfg.title)
	quitItem := send(send(class("NSMenuItem"), "alloc"), "initWithTitle:action:keyEquivalent:", quitTitle, selector("terminate:"), ns("q"))
	send(appMenu, "addItem:", quitItem)
	send(appMenuItem, "setSubmenu:", appMenu)

	h.menuActions = nil
	for _, m := range h.cfg.menus {
		topItem := send(class("NSMenuItem"), "new")
		send(menubar, "addItem:", topItem)
		sub := send(send(class("NSMenu"), "alloc"), "initWithTitle:", ns(m.Title))
		for _, entry := range m.Items {
			if entry.Title == "" {
				send(sub, "addItem:", send(class("NSMenuItem"), "separatorItem"))
				continue
			}
			item := send(send(class("NSMenuItem"), "alloc"), "initWithTitle:action:keyEquivalent:",
				ns(entry.Title), selector("onMenuItem:"), ns(strings.ToLower(entry.Shortcut)))
			send(item, "setTarget:", h.target)
			send(item, "setTag:", len(h.menuActions))
			h.menuActions = append(h.menuActions, entry.OnClick)
			send(sub, "addItem:", item)
		}
		send(topItem, "setSubmenu:", sub)
	}

	editMenuItem := send(class("NSMenuItem"), "new")
	send(menubar, "addItem:", editMenuItem)
	editMenu := send(send(class("NSMenu"), "alloc"), "initWithTitle:", ns("Edit"))
	for _, entry := range [][3]string{
		{"Cut", "cut:", "x"},
		{"Copy", "copy:", "c"},
		{"Paste", "paste:", "v"},
		{"Select All", "selectAll:", "a"},
	} {
		item := send(send(class("NSMenuItem"), "alloc"), "initWithTitle:action:keyEquivalent:", ns(entry[0]), selector(entry[1]), ns(entry[2]))
		send(editMenu, "addItem:", item)
	}
	send(editMenuItem, "setSubmenu:", editMenu)
	send(h.app, "setMainMenu:", menubar)
}

func (h *darwinHost) handleMenuItem(sender id) {
	if sender == 0 || h.inAction {
		return
	}
	idx := int(objc.Send[int](sender, selector("tag")))
	if idx < 0 || idx >= len(h.menuActions) || h.menuActions[idx] == nil {
		return
	}
	h.inAction = true
	h.menuActions[idx]()
	_ = h.rerender(false)
	h.inAction = false
}

func (h *darwinHost) registerDropTypes(view id) {
	if view == 0 || !h.host.hasDropHandler() {
		return
	}
	types := send(class("NSArray"), "arrayWithObject:", ns("public.file-url"))
	send(view, "registerForDraggedTypes:", types)
}

func (h *darwinHost) handleDrop(sender id) bool {
	if sender == 0 || h.inAction {
		return false
	}
	pb := send(sender, "draggingPasteboard")
	if pb == 0 {
		return false
	}
	classes := send(class("NSArray"), "arrayWithObject:", class("NSURL"))
	objs := send(pb, "readObjectsForClasses:options:", classes, id(0))
	if objs == 0 {
		return false
	}
	count := int(objc.Send[uintptr](objs, selector("count")))
	paths := make([]string, 0, count)
	for i := 0; i < count; i++ {
		u := send(objs, "objectAtIndex:", uintptr(i))
		if u == 0 || !objc.Send[bool](u, selector("isFileURL")) {
			continue
		}
		if p := str(send(u, "path")); p != "" {
			paths = append(paths, p)
		}
	}
	if len(paths) == 0 {
		return false
	}
	h.inAction = true
	ok := h.host.emitDrop(paths)
	if ok {
		_ = h.rerender(false)
	}
	h.inAction = false
	return ok
}

func (h *darwinHost) createWindow() {
	// Titled | Closable | Miniaturizable | Resizable = 15
	h.win = send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
		rect{0, 0, h.width, h.height}, uintptr(15), uintptr(2), false)
	send(h.win, "setTitle:", ns(h.cfg.title))
	send(h.win, "setDelegate:", h.target)
	send(h.win, "setReleasedWhenClosed:", false)
	if h.cfg.minWidth > 0 || h.cfg.minHeight > 0 {
		send(h.win, "setContentMinSize:", struct{ w, h float64 }{h.cfg.minWidth, h.cfg.minHeight})
	}

	switch h.cfg.darkMode {
	case "dark":
		app := send(class("NSAppearance"), "appearanceNamed:", ns("NSAppearanceNameDarkAqua"))
		send(h.win, "setAppearance:", app)
	case "light":
		app := send(class("NSAppearance"), "appearanceNamed:", ns("NSAppearanceNameAqua"))
		send(h.win, "setAppearance:", app)
	}

	h.content = send(send(h.flippedClass, "alloc"), "initWithFrame:", rect{0, 0, h.width, h.height})
	h.registerDropTypes(h.content)
	if h.cfg.vibrancy {
		fx := h.makeVibrancyView(h.width, h.height)
		send(h.content, "setAutoresizingMask:", uintptr(18)) // Width|Height sizable
		send(fx, "addSubview:", h.content)
		send(h.win, "setContentView:", fx)
		h.fxView = fx
		send(h.win, "setOpaque:", false)
		send(h.win, "setBackgroundColor:", send(class("NSColor"), "clearColor"))
		return
	}
	send(h.win, "setContentView:", h.content)
}

func (h *darwinHost) makeVibrancyView(w, ht float64) id {
	fx := send(send(class("NSVisualEffectView"), "alloc"), "initWithFrame:", rect{0, 0, w, ht})
	send(fx, "setMaterial:", uintptr(6))     // NSVisualEffectMaterialPopover
	send(fx, "setBlendingMode:", uintptr(0)) // NSVisualEffectBlendingModeBehindWindow
	send(fx, "setState:", uintptr(1))        // NSVisualEffectStateActive
	return fx
}

func (h *darwinHost) createMenubar() {
	bar := send(class("NSStatusBar"), "systemStatusBar")
	item := send(bar, "statusItemWithLength:", float64(-1)) // NSVariableStatusItemLength
	h.statusItem = send(item, "retain")
	btn := send(h.statusItem, "button")
	if btn != 0 {
		if strings.HasPrefix(h.cfg.mbIcon, "sf:") {
			img := send(class("NSImage"), "imageWithSystemSymbolName:accessibilityDescription:", ns(h.cfg.mbIcon[3:]), ns(h.cfg.title))
			if img != 0 {
				send(img, "setTemplate:", true)
				send(btn, "setImage:", img)
			}
		}
		if h.cfg.mbTitle != "" {
			send(btn, "setTitle:", ns(" "+h.cfg.mbTitle))
		}
		send(btn, "setTarget:", h.target)
		send(btn, "setAction:", selector("togglePopover:"))
	}

	h.content = send(send(h.flippedClass, "alloc"), "initWithFrame:", rect{0, 0, h.width, h.height})
	rootView := h.content
	if h.cfg.vibrancy {
		fx := h.makeVibrancyView(h.width, h.height)
		send(fx, "addSubview:", h.content)
		h.fxView = fx
		rootView = fx
	}
	vc := send(class("NSViewController"), "new")
	send(vc, "setView:", rootView)
	switch h.cfg.darkMode {
	case "dark":
		send(rootView, "setAppearance:", send(class("NSAppearance"), "appearanceNamed:", ns("NSAppearanceNameDarkAqua")))
	case "light":
		send(rootView, "setAppearance:", send(class("NSAppearance"), "appearanceNamed:", ns("NSAppearanceNameAqua")))
	}

	pop := send(class("NSPopover"), "new")
	send(pop, "setBehavior:", uintptr(1)) // NSPopoverBehaviorTransient
	send(pop, "setContentSize:", struct{ w, h float64 }{h.width, h.height})
	send(pop, "setContentViewController:", vc)
	h.popover = pop
}

func (h *darwinHost) togglePopover() {
	if h.popover == 0 || h.statusItem == 0 {
		return
	}
	shown := objc.Send[bool](h.popover, selector("isShown"))
	if shown {
		send(h.popover, "performClose:", h.statusItem)
		return
	}
	btn := send(h.statusItem, "button")
	if btn == 0 {
		return
	}
	if h.syncTheme() {
		_ = h.rerender(false)
	}
	bounds := objc.Send[rect](btn, selector("bounds"))
	send(h.popover, "showRelativeToRect:ofView:preferredEdge:", bounds, btn, uintptr(1)) // NSRectEdgeMinY
	send(h.app, "activateIgnoringOtherApps:", true)
}

func (h *darwinHost) setWindowTitle(title string) {
	if h.win != 0 {
		send(h.win, "setTitle:", ns(title))
	}
}

func (h *darwinHost) resizeWindow(w, ht float64) {
	if h.win == 0 {
		return
	}
	send(h.win, "setContentSize:", struct{ w, h float64 }{w, ht})
	h.width, h.height = w, ht
	if h.root != nil {
		layoutViewport(h.root, h.width, h.height, h.macViewport(h.content))
		if h.tree != nil {
			h.patch(h.tree, h.root)
		}
	}
}

func (h *darwinHost) copyText(text string) {
	pb := send(class("NSPasteboard"), "generalPasteboard")
	if pb == 0 {
		return
	}
	send(pb, "clearContents")
	send(pb, "setString:forType:", ns(text), ns("public.utf8-plain-text"))
}

func (h *darwinHost) pasteText() string {
	pb := send(class("NSPasteboard"), "generalPasteboard")
	if pb == 0 {
		return ""
	}
	return str(send(pb, "stringForType:", ns("public.utf8-plain-text")))
}

func (h *darwinHost) showAlert(title, msg string) {
	alert := send(class("NSAlert"), "new")
	if alert == 0 {
		return
	}
	defer release(alert)
	send(alert, "setMessageText:", ns(title))
	if msg != "" {
		send(alert, "setInformativeText:", ns(msg))
	}
	send(alert, "addButtonWithTitle:", ns("OK"))
	send(alert, "runModal")
}

func (h *darwinHost) showConfirm(title, msg string) bool {
	alert := send(class("NSAlert"), "new")
	if alert == 0 {
		return false
	}
	defer release(alert)
	send(alert, "setMessageText:", ns(title))
	if msg != "" {
		send(alert, "setInformativeText:", ns(msg))
	}
	send(alert, "addButtonWithTitle:", ns("OK"))
	send(alert, "addButtonWithTitle:", ns("Cancel"))
	// NSAlertFirstButtonReturn == 1000
	return objc.Send[int](alert, selector("runModal")) == 1000
}

func (h *darwinHost) setMenubarTitle(title string) {
	if h.statusItem == 0 {
		return
	}
	btn := send(h.statusItem, "button")
	if btn == 0 {
		return
	}
	if title == "" {
		send(btn, "setTitle:", ns(""))
		return
	}
	send(btn, "setTitle:", ns(" "+title))
}

func (h *darwinHost) syncTheme() bool {
	h.themePending = false
	previous := h.dark
	h.dark = h.detectDark()
	h.life.setTheme(h.host, h.dark)
	return previous != h.dark
}

func (h *darwinHost) detectDark() bool {
	switch h.cfg.darkMode {
	case "dark":
		return true
	case "light":
		return false
	}
	var ap id
	if h.win != 0 {
		ap = send(h.win, "effectiveAppearance")
	} else {
		ap = send(h.app, "effectiveAppearance")
	}
	if ap == 0 {
		return false
	}
	name := str(send(ap, "name"))
	return strings.Contains(name, "Dark")
}

func (h *darwinHost) wake() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	p := send(class("NSAutoreleasePool"), "new")
	defer send(p, "drain")
	send(h.app, "postEvent:atStart:", h.wakeEvent, false)
}

func (h *darwinHost) pickPath(title string, dir bool) string {
	panel := send(class("NSOpenPanel"), "openPanel")
	if title != "" {
		send(panel, "setTitle:", ns(title))
	}
	send(panel, "setCanChooseFiles:", !dir)
	send(panel, "setCanChooseDirectories:", dir)
	send(panel, "setAllowsMultipleSelection:", false)
	res := objc.Send[int](panel, selector("runModal"))
	if res != 1 { // NSModalResponseOK
		return ""
	}
	url := send(panel, "URL")
	if url == 0 {
		return ""
	}
	return str(send(url, "path"))
}

func (h *darwinHost) savePath(title, defaultName string) string {
	panel := send(class("NSSavePanel"), "savePanel")
	if title != "" {
		send(panel, "setTitle:", ns(title))
	}
	if defaultName != "" {
		send(panel, "setNameFieldStringValue:", ns(defaultName))
	}
	res := objc.Send[int](panel, selector("runModal"))
	if res != 1 { // NSModalResponseOK
		return ""
	}
	url := send(panel, "URL")
	if url == 0 {
		return ""
	}
	return str(send(url, "path"))
}

const darwinEditModifiers = (1 << 17) | (1 << 18) | (1 << 19) | (1 << 20) // Shift, Ctrl, Option, Command

func (h *darwinHost) handleKeyEvent(ev id) bool {
	if ev == 0 || !h.host.hasKeyHandlers() {
		return false
	}
	if objc.Send[uintptr](ev, selector("type")) != 10 { // NSEventTypeKeyDown
		return false
	}
	flags := objc.Send[uintptr](ev, selector("modifierFlags"))
	// The key event may belong to a secondary window with its own editor.
	win := send(ev, "window")
	if win == 0 {
		win = h.win
	}
	if win != 0 {
		if fr := send(win, "firstResponder"); fr != 0 {
			if objc.Send[bool](fr, selector("isKindOfClass:"), class("NSTextView")) ||
				objc.Send[bool](fr, selector("isKindOfClass:"), class("NSTextField")) {
				return false
			}
		}
	}
	chars := str(send(ev, "charactersIgnoringModifiers"))
	if chars == "" || !h.emitModifiedShortcut(chars, flags) {
		return false
	}
	_ = h.rerender(false)
	return true
}

func (h *darwinHost) emitShortcut(chars string) bool {
	return h.emitModifiedShortcut(chars, 0)
}

func (h *darwinHost) emitModifiedShortcut(chars string, flags uintptr) bool {
	prefix := ""
	if flags&(1<<20) != 0 {
		prefix += "cmd+"
	}
	if flags&(1<<18) != 0 {
		prefix += "ctrl+"
	}
	if flags&(1<<19) != 0 {
		prefix += "alt+"
	}
	if flags&(1<<17) != 0 {
		prefix += "shift+"
	}
	var name string
	switch chars {
	case " ":
		return h.host.emitKey(prefix + "space")
	case "\x1b":
		name = "escape"
	case "\r", "\n", "\x03": // Return, newline, keypad Enter
		name = "enter"
	case "\uf700": // NSUpArrowFunctionKey
		name = "up"
	case "\uf701": // NSDownArrowFunctionKey
		name = "down"
	}
	// Keep raw AppKit shortcuts working when no named binding handles a key.
	return name != "" && h.host.emitKey(prefix+name) || h.host.emitKey(prefix+strings.ToLower(chars))
}

func (h *darwinHost) processPending() {
	dirty := false
	if h.metricsPending {
		h.metricsPending = false
		h.fontScale = macTextScale()
		SetTextMeasurer(macTextMeasurer{})
		dirty = true
	}
	if h.scrollPending {
		h.scrollPending = false
		for clip, b := range h.byClip {
			if b.virtual || b.node.Disabled || b.node.Style.Hidden {
				continue
			}
			bounds := objc.Send[rect](clip, selector("bounds"))
			top := int(max(0, bounds.y))
			if top == b.lastScroll {
				continue
			}
			b.lastScroll = top
			name := b.events["scroll"]
			if name != "" && h.host.emitEvent(name, Event{Name: name, Value: strconv.Itoa(top)}) {
				dirty = true
			}
		}
	}
	dirty = h.host.drainQueue() || dirty
	nextTpl, reload := h.host.takePendingTpl()
	if (dirty || reload || h.themePending) && h.syncTheme() {
		dirty = true
	}
	if reload {
		wp := h.host.watchFilePath()
		if root, err := h.host.tryReloadTemplate(nextTpl, h.dark); err != nil {
			fmt.Fprintf(os.Stderr, "[tailnative] reload error (%s): %v\n", wp, err)
			if dirty {
				_ = h.rerender(false)
			}
		} else {
			h.commitTree(root, true)
			for _, sw := range h.subWins {
				h.renderSubWindow(sw, false)
			}
			fmt.Fprintf(os.Stderr, "[tailnative] reloaded %s\n", wp)
		}
	} else if dirty {
		_ = h.rerender(false)
	}
}

func (h *darwinHost) drainEvents(max int) {
	p := send(class("NSAutoreleasePool"), "new")
	defer send(p, "drain")
	for i := 0; i < max; i++ {
		ev := send(h.app, "nextEventMatchingMask:untilDate:inMode:dequeue:",
			^uintptr(0), send(class("NSDate"), "distantPast"),
			ns("kCFRunLoopDefaultMode"), true)
		if ev == 0 {
			break
		}
		send(h.app, "sendEvent:", ev)
	}
}

func (h *darwinHost) runLoopUntil(done <-chan struct{}) {
	for !h.closed {
		if done != nil {
			select {
			case <-done:
				return
			default:
			}
		}
		p := send(class("NSAutoreleasePool"), "new")
		ev := send(h.app, "nextEventMatchingMask:untilDate:inMode:dequeue:",
			^uintptr(0), send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.05),
			ns("kCFRunLoopDefaultMode"), true)
		if ev != 0 {
			if !h.handleKeyEvent(ev) {
				send(h.app, "sendEvent:", ev)
			}
		}
		h.processPending()
		send(p, "drain")
	}
}

func (h *darwinHost) waitAndScreenshot(path string, delay time.Duration) {
	deadline := time.Now().Add(delay)
	for time.Now().Before(deadline) {
		p := send(class("NSAutoreleasePool"), "new")
		ev := send(h.app, "nextEventMatchingMask:untilDate:inMode:dequeue:",
			^uintptr(0), send(class("NSDate"), "dateWithTimeIntervalSinceNow:", 0.02),
			ns("kCFRunLoopDefaultMode"), true)
		if ev != 0 {
			if !h.handleKeyEvent(ev) {
				send(h.app, "sendEvent:", ev)
			}
		}
		h.processPending()
		send(p, "drain")
	}
	send(h.win, "displayIfNeeded")
	captureWindow(h.win, path)
}

// AppKit frames and safe-area insets are already expressed in points.
// Multiplying either by backingScaleFactor would double Retina geometry.
func (h *darwinHost) macViewport(content id) viewport {
	v := viewport{fontScale: h.fontScale}
	if content != 0 && objc.Send[bool](content, selector("respondsToSelector:"), selector("safeAreaInsets")) {
		in := objc.Send[struct{ top, left, bottom, right float64 }](content, selector("safeAreaInsets"))
		v.top, v.left, v.bottom, v.right = in.top, in.left, in.bottom, in.right
	}
	return v
}

func macTextScale() float64 {
	font := class("NSFont")
	const method = "preferredFontForTextStyle:options:"
	if !objc.Send[bool](font, selector("respondsToSelector:"), selector(method)) {
		return 1
	}
	// NSFontTextStyleBody on macOS. The default body is 13 points.
	body := send(font, method, ns("UICTFontTextStyleBody"), send(class("NSDictionary"), "dictionary"))
	if body != 0 {
		if size := objc.Send[float64](body, selector("pointSize")); size > 0 {
			return size / 13
		}
	}
	return 1
}

func (h *darwinHost) handleResize() {
	if h.content == 0 || h.root == nil {
		return
	}
	b := objc.Send[rect](h.content, selector("bounds"))
	if b.w <= 0 || b.h <= 0 {
		return
	}
	h.width, h.height = b.w, b.h
	layoutViewport(h.root, h.width, h.height, h.macViewport(h.content))
	if h.tree != nil {
		h.patch(h.tree, h.root)
	}
}

// The grip is a flipped child view. AppKit asks the hit view whether the
// first click in an inactive window can start a drag, even on the grip.
func (h *darwinHost) acceptsDividerMouse(view id) bool {
	if h == nil {
		return false
	}
	b := h.byView[view]
	return b != nil && (splitAxis(b.node) != "" || dropEnabled(b.node))
}

// AppKit delivers a drag sequence to the original hit view. Use window
// coordinates throughout, since the divider itself moves on every patch.
func dividerMouse(self id, cmd sel, ev id) {
	h := activeHost
	if h == nil || ev == 0 {
		return
	}
	b := h.byView[self]
	if b == nil || h.inAction {
		return
	}
	if dragSource(b.node) {
		h.handleLocalDrag(b, cmd, ev)
		return
	}
	axis := splitAxis(b.node)
	if axis == "" {
		h.dragged = nil
		return
	}
	pt := objc.Send[nsPoint](ev, selector("locationInWindow"))
	coord, origin := pt.x, b.node.X
	if axis == "y" {
		coord, origin = -pt.y, b.node.Y
	}
	if cmd == selector("mouseDown:") {
		h.dragged, h.dragStart, h.dragOrigin = b, coord, origin
		h.dragLast = dragValue(origin, 0)
		return
	}
	if h.dragged != b {
		return
	}
	if cmd == selector("mouseUp:") {
		h.dragged = nil
	}
	val := dragValue(h.dragOrigin, coord-h.dragStart)
	if val == h.dragLast {
		return
	}
	h.dragLast = val
	h.inAction = true
	defer func() { h.inAction = false }()
	name := b.events["drag"]
	if h.host.emitEvent(name, Event{Name: name, Value: val}) {
		_ = h.rerender(false)
	}
}

func (h *darwinHost) handleLocalDrag(b *widgetBinding, cmd sel, ev id) {
	if send(b.view, "window") != h.win {
		return
	}
	pt := objc.Send[nsPoint](ev, selector("locationInWindow"))
	pos := objc.Send[nsPoint](h.content, selector("convertPoint:fromView:"), pt, id(0))
	if cmd == selector("mouseDown:") {
		h.dragged = b
		h.drop.begin(b.node, pos.x, pos.y)
		return
	}
	if h.dragged != b {
		return
	}
	release := cmd == selector("mouseUp:")
	if release {
		h.dragged = nil
	}
	e := h.drop.update(h.root, b.node, pos.x, pos.y, release)
	if e.Name == "" {
		return
	}
	h.inAction = true
	defer func() { h.inAction = false }()
	if h.host.emitEvent(e.Name, e) {
		_ = h.rerender(false)
	}
}

func (h *darwinHost) handleAction(sender id, buttonEvent string) {
	b, ok := h.byView[sender]
	if !ok || h.inAction || b.node.Disabled || b.node.Style.Hidden {
		return
	}
	h.inAction = true
	defer func() { h.inAction = false }()

	var ev Event
	triggered := false
	switch b.node.Tag {
	case "button":
		if name := b.events[buttonEvent]; name != "" {
			ev = Event{Name: name, Value: b.node.Value}
			if h.host.emitEvent(name, ev) {
				triggered = true
			}
		}
	case "checkbox", "toggle":
		state := objc.Send[int](sender, selector("state"))
		checked := state != 0
		for _, k := range []string{"toggle", "change"} {
			if name, ok := b.events[k]; ok {
				ev = Event{Name: name, Checked: checked}
				if h.host.emitEvent(name, ev) {
					triggered = true
				}
			}
		}
	case "select":
		title := str(send(sender, "titleOfSelectedItem"))
		if name, ok := b.events["change"]; ok {
			ev = Event{Name: name, Value: title}
			if h.host.emitEvent(name, ev) {
				triggered = true
			}
		}
	}
	if triggered {
		_ = h.rerender(false)
	}
}

func (h *darwinHost) handleTextChange(sender id) {
	b, ok := h.byView[sender]
	if !ok || b.node.Disabled {
		return
	}
	val := str(send(sender, "stringValue"))
	if name, ok := b.events["change"]; ok {
		h.host.emitEvent(name, Event{Name: name, Value: val})
	}
}

func (h *darwinHost) handleTextViewChange(sender id) {
	b, ok := h.byView[sender]
	if !ok || b.node.Disabled {
		return
	}
	val := str(send(sender, "string"))
	if name, ok := b.events["change"]; ok {
		h.host.emitEvent(name, Event{Name: name, Value: val})
	}
}

func (b *widgetBinding) inputAction(command sel, marked bool, flags uintptr) string {
	if b.node.Tag != "input" || b.node.Disabled || marked {
		return ""
	}
	if command == selector("insertNewline:") {
		return b.events["submit"]
	}
	if flags&darwinEditModifiers != 0 {
		return ""
	}
	switch command {
	case selector("moveUp:"):
		return b.events["up"]
	case selector("moveDown:"):
		return b.events["down"]
	case selector("cancelOperation:"):
		return b.events["escape"]
	}
	return ""
}

func (h *darwinHost) rerender(force bool) error {
	root, err := h.host.renderTree(h.dark)
	if err != nil {
		return err
	}
	h.commitTree(root, force)
	for _, sw := range h.subWins {
		h.renderSubWindow(sw, force)
	}
	return nil
}

func (h *darwinHost) findSubWindow(win id) *subWindow {
	if win == 0 {
		return nil
	}
	for _, sw := range h.subWins {
		if sw.win == win {
			return sw
		}
	}
	return nil
}

func (h *darwinHost) openSubWindow(spec *subWindowSpec) {
	if spec == nil || spec.width <= 0 || spec.height <= 0 {
		return
	}
	win := send(send(class("NSWindow"), "alloc"), "initWithContentRect:styleMask:backing:defer:",
		rect{0, 0, spec.width, spec.height}, uintptr(15), uintptr(2), false)
	send(win, "setTitle:", ns(spec.title))
	send(win, "setDelegate:", h.target)
	send(win, "setReleasedWhenClosed:", false)
	switch h.cfg.darkMode {
	case "dark":
		send(win, "setAppearance:", send(class("NSAppearance"), "appearanceNamed:", ns("NSAppearanceNameDarkAqua")))
	case "light":
		send(win, "setAppearance:", send(class("NSAppearance"), "appearanceNamed:", ns("NSAppearanceNameAqua")))
	}
	content := send(send(h.flippedClass, "alloc"), "initWithFrame:", rect{0, 0, spec.width, spec.height})
	send(win, "setContentView:", content)
	release(content) // The window now owns the content view.
	send(win, "center")
	sw := &subWindow{
		handle:  spec.handle,
		win:     win,
		content: content,
		width:   spec.width,
		height:  spec.height,
		tpl:     spec.tpl,
		data:    spec.data,
	}
	h.subWins = append(h.subWins, sw)
	h.renderSubWindow(sw, true)
	send(win, "makeKeyAndOrderFront:", id(0))
}

func (h *darwinHost) renderSubWindow(sw *subWindow, force bool) {
	rendered, err := renderTemplate(sw.tpl, sw.data)
	if err != nil {
		fmt.Fprintf(os.Stderr, "[tailnative] subwindow render error: %v\n", err)
		return
	}
	root, err := ParseHTML(rendered, h.dark)
	if err != nil || root == nil {
		if err != nil {
			fmt.Fprintf(os.Stderr, "[tailnative] subwindow parse error: %v\n", err)
		}
		return
	}
	layoutViewport(root, sw.width, sw.height, h.macViewport(sw.content))
	sw.root = root
	setWindowBackground(sw.win, sw.tree, root)
	if !force && sw.tree != nil && canPatch(sw.tree, root) {
		h.patch(sw.tree, root)
		return
	}
	if sw.tree != nil {
		h.unmountBinding(sw.tree)
	}
	h.clearSubviews(sw.content)
	sw.tree = h.mount(sw.content, root)
}

func (h *darwinHost) handleSubResize(sw *subWindow) {
	if sw.content == 0 || sw.root == nil {
		return
	}
	b := objc.Send[rect](sw.content, selector("bounds"))
	if b.w <= 0 || b.h <= 0 {
		return
	}
	sw.width, sw.height = b.w, b.h
	layoutViewport(sw.root, sw.width, sw.height, h.macViewport(sw.content))
	if sw.tree != nil {
		h.patch(sw.tree, sw.root)
	}
}

func (h *darwinHost) closeSubWindow(handle *Window) {
	for _, sw := range h.subWins {
		if sw.handle == handle {
			send(sw.win, "close")
			return
		}
	}
}

func (h *darwinHost) setSubWindowTitle(handle *Window, title string) {
	for _, sw := range h.subWins {
		if sw.handle == handle && sw.win != 0 {
			send(sw.win, "setTitle:", ns(title))
			return
		}
	}
}

func (h *darwinHost) detachSubWindow(sw *subWindow) {
	if sw.tree != nil {
		h.unmountBinding(sw.tree)
		sw.tree = nil
	}
	for i, cur := range h.subWins {
		if cur == sw {
			h.subWins = slices.Delete(h.subWins, i, i+1)
			break
		}
	}
	if sw.win != 0 {
		send(sw.win, "setDelegate:", id(0))
		// windowWillClose: runs before AppKit finishes closing the window.
		send(sw.win, "autorelease")
		sw.win = 0
	}
}

func setWindowBackground(win id, old *widgetBinding, root *Node) {
	if root.Style.Bg.Set {
		send(win, "setBackgroundColor:", nsColor(root.Style.Bg))
	} else if old != nil && old.node.Style.Bg.Set {
		send(win, "setBackgroundColor:", send(class("NSColor"), "windowBackgroundColor"))
	}
}

func (h *darwinHost) commitTree(root *Node, force bool) {
	// Wait for all ancestors to be attached. Only a new command field
	// requests focus, so typing and ordinary patches retain the editor.
	h.commandFocus = 0
	defer func() {
		if tf := h.commandFocus; tf != 0 && h.win != 0 && send(tf, "window") == h.win {
			send(h.win, "makeFirstResponder:", tf)
		}
		h.commandFocus = 0
	}()
	layoutViewport(root, h.width, h.height, h.macViewport(h.content))
	h.root = root

	if h.win != 0 && !h.cfg.vibrancy && !root.Style.BackdropBlur {
		setWindowBackground(h.win, h.tree, root)
	}

	if !force && h.tree != nil && canPatch(h.tree, root) {
		h.patch(h.tree, root)
		return
	}

	// The clip and view maps also contain secondary windows.
	h.unmountBinding(h.tree)
	h.clearSubviews(h.content)
	h.tree = h.mount(h.content, root)
}

func (h *darwinHost) clearSubviews(parent id) {
	arr := send(parent, "subviews")
	count := objc.Send[int](arr, selector("count"))
	for i := count - 1; i >= 0; i-- {
		v := send(arr, "objectAtIndex:", uintptr(i))
		send(v, "removeFromSuperview")
	}
}

func canPatch(b *widgetBinding, n *Node) bool {
	if b == nil {
		return false
	}
	if b.node.Tag != n.Tag || b.node.ID != n.ID || b.node.Key != n.Key || b.node.Overlay != n.Overlay || b.node.Style.ScrollY != n.Style.ScrollY || !sameMountKind(b.node, n) {
		return false
	}
	// These styles change the native control or its wrapper.
	switch n.Tag {
	case "h1", "h2", "h3", "p", "span", "label":
		if isBadgeStyle(b.node.Style) != isBadgeStyle(n.Style) {
			return false
		}
	case "button":
		if b.node.Style.Bg.Set != n.Style.Bg.Set || (b.node.Events["contextmenu"] != "") != (n.Events["contextmenu"] != "") {
			return false
		}
	}
	if n.Style.ScrollY {
		prevStyled := hasLayerStyle(b.node.Style)
		nextStyled := hasLayerStyle(n.Style)
		if prevStyled != nextStyled {
			return false
		}
		managed := n.Events["scroll"] != ""
		if managed != (b.events["scroll"] != "") || b.virtual != (!managed && len(n.Children) > virtualScrollThreshold) {
			return false
		}
	}
	// Children reconcile independently. A changing list must not remount a
	// search field or an editor elsewhere in the window.
	return true
}

func isBadgeStyle(s Style) bool {
	return s.Bg.Set || s.Radius > 0 || s.BorderWidth > 0
}

func hasLayerStyle(s Style) bool {
	return s.Bg.Set || s.BorderWidth > 0 || s.Radius > 0 || s.Shadow > 0
}

// Mount and patch must agree when a modal disables, then restores, a button.
func darwinAlpha(n *Node) float64 {
	if n.Style.HasOpacity {
		return n.Style.Opacity
	}
	if n.Disabled && n.Tag == "button" {
		return 0.5
	}
	return 1
}

func (h *darwinHost) patch(b *widgetBinding, n *Node) {
	prev := b.node
	var anchor float64
	if b.virtual {
		// Changing either frame can synchronously post a bounds notification.
		// Finish the patch against the original window before accepting it.
		b.vSync = true
		defer func() { b.vSync = false }()
		clip := send(b.scrollView(), "contentView")
		anchor = b.anchoredTop(objc.Send[rect](clip, selector("bounds")), n.Children)
	}
	themeChanged := b.dark != h.dark
	b.dark = h.dark
	b.node = n
	b.events = n.Events
	if h.dragged == b && dragSource(n) {
		h.drop.rebind(n)
	}
	if (splitHandle(n) && (splitAxis(prev) != splitAxis(n) || prev.Events["drag"] != n.Events["drag"])) ||
		(dragSource(n) && dropEnabled(prev) != dropEnabled(n)) {
		if h.dragged == b && splitHandle(n) {
			h.dragged = nil
		}
		send(send(b.view, "window"), "invalidateCursorRectsForView:", b.view)
	}
	old := b.frame
	b.frame = rect{n.X, n.Y, n.W, n.H}
	if old != b.frame {
		send(b.view, "setFrame:", b.frame)
	}
	widthChanged, heightChanged := old.w != n.W, old.h != n.H
	if prev.Style.Hidden != n.Style.Hidden {
		send(b.view, "setHidden:", n.Style.Hidden)
	}
	if alpha := darwinAlpha(n); alpha != darwinAlpha(prev) {
		send(b.view, "setAlphaValue:", alpha)
	}

	switch n.Tag {
	case "h1", "h2", "h3", "p", "span", "label":
		tf := b.view
		isBadge := b.extra != 0
		if isBadge {
			tf = b.extra
			if widthChanged || heightChanged || prev.Style.PadLeft != n.Style.PadLeft || prev.Style.PadRight != n.Style.PadRight || prev.Style.FontSize != n.Style.FontSize {
				textH := min(n.H, n.Style.FontSize*1.45)
				ty := max(0, (n.H-textH)/2)
				send(tf, "setFrame:", rect{n.Style.PadLeft, ty, max(0, n.W-n.Style.PadLeft-n.Style.PadRight), textH})
			}
			if prev.Style.Bg != n.Style.Bg || prev.Style.Radius != n.Style.Radius || prev.Style.BorderColor != n.Style.BorderColor || prev.Style.BorderWidth != n.Style.BorderWidth || prev.Style.Shadow != n.Style.Shadow || heightChanged {
				patchLayer(b.view, prev.Style, n.Style, n.H)
			}
		} else {
			if prev.Style.Align != n.Style.Align {
				send(tf, "setAlignment:", uintptr(n.Style.Align))
			}
			if prev.Style.Truncate != n.Style.Truncate || prev.Style.WrapText != n.Style.WrapText {
				if n.Style.Truncate {
					send(tf, "setUsesSingleLineMode:", true)
					send(tf, "setLineBreakMode:", uintptr(4))
				} else if n.Style.WrapText {
					send(tf, "setUsesSingleLineMode:", false)
					send(tf, "setLineBreakMode:", uintptr(0))
				}
			}
		}
		if prev.Text != n.Text {
			send(tf, "setStringValue:", ns(n.Text))
		}
		if prev.Style.FontSize != n.Style.FontSize || prev.Style.FontWeight != n.Style.FontWeight || prev.Style.Mono != n.Style.Mono {
			send(tf, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		}
		if prev.Style.TextColor != n.Style.TextColor {
			setFieldColor(tf, n.Style.TextColor)
		}
	case "input":
		if prev.Disabled != n.Disabled {
			send(b.view, "setEnabled:", !n.Disabled)
		}
		// A focused field has a shared NSTextView editor. Preserve selection
		// and marked text for echoed input, but honor an explicit model reset.
		if prev.Value != n.Value {
			if editor := send(b.view, "currentEditor"); editor != 0 {
				if str(send(editor, "string")) != n.Value {
					send(editor, "setString:", ns(n.Value))
				}
			} else {
				send(b.view, "setStringValue:", ns(n.Value))
			}
		}
		if prev.Placeholder != n.Placeholder {
			send(b.view, "setPlaceholderString:", ns(n.Placeholder))
		}
		if prev.Style.FontSize != n.Style.FontSize || prev.Style.FontWeight != n.Style.FontWeight || prev.Style.Mono != n.Style.Mono {
			send(b.view, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		}
		if prev.Style.TextColor != n.Style.TextColor {
			setFieldColor(b.view, n.Style.TextColor)
		}
	case "textarea":
		outer := b.view
		tv := b.extra
		ls := h.textareaLayerStyle(n.Style)
		if themeChanged || prev.Style.Bg != n.Style.Bg || prev.Style.BorderColor != n.Style.BorderColor || prev.Style.Radius != n.Style.Radius || prev.Style.BorderWidth != n.Style.BorderWidth || prev.Style.Shadow != n.Style.Shadow {
			patchLayer(outer, prev.Style, ls, n.H)
		}
		bw := ls.BorderWidth
		innerW := max(0, n.W-2*bw)
		innerH := max(0, n.H-2*bw)
		if tv != 0 {
			if sv := send(tv, "enclosingScrollView"); sv != 0 {
				if widthChanged || heightChanged || prev.Style.BorderWidth != n.Style.BorderWidth {
					send(sv, "setFrame:", rect{bw, bw, innerW, innerH})
				}
				if prev.Style.Radius != n.Style.Radius || prev.Style.BorderWidth != n.Style.BorderWidth || heightChanged {
					clipScrollLayer(sv, ls, n.H)
				}
			}
			if widthChanged || heightChanged || prev.Style.BorderWidth != n.Style.BorderWidth {
				send(tv, "setMinSize:", struct{ w, h float64 }{innerW, innerH})
				if widthChanged || prev.Style.BorderWidth != n.Style.BorderWidth {
					cur := objc.Send[rect](tv, selector("frame"))
					send(tv, "setFrameSize:", struct{ w, h float64 }{innerW, max(cur.h, innerH)})
				}
			}
			window := send(tv, "window")
			first := send(window, "firstResponder")
			if first != tv && prev.Value != n.Value {
				send(tv, "setString:", ns(n.Value))
			}
			if prev.Disabled != n.Disabled {
				if n.Disabled && first == tv {
					// A disabled NSTextView can still intercept the dialog's Escape.
					send(window, "makeFirstResponder:", id(0))
				}
				send(tv, "setEditable:", !n.Disabled)
				send(tv, "setSelectable:", !n.Disabled)
			}
			if prev.Style.FontSize != n.Style.FontSize || prev.Style.FontWeight != n.Style.FontWeight || prev.Style.Mono != n.Style.Mono {
				send(tv, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
			}
			if themeChanged || prev.Style.TextColor != n.Style.TextColor || prev.Style.Bg != n.Style.Bg {
				fg, bg := h.textareaColors(n.Style)
				send(tv, "setTextColor:", nsColor(fg))
				send(tv, "setBackgroundColor:", nsColor(bg))
				send(tv, "setInsertionPointColor:", nsColor(fg))
			}
		}
	case "button":
		if n.Style.Bg.Set {
			if prev.Text != n.Text || prev.Style.TextColor != n.Style.TextColor || prev.Style.FontSize != n.Style.FontSize || prev.Style.FontWeight != n.Style.FontWeight || prev.Style.Mono != n.Style.Mono {
				applyButtonTitle(b.view, n.Text, n.Style)
			}
			if prev.Style.Bg != n.Style.Bg || prev.Style.BorderColor != n.Style.BorderColor || prev.Style.BorderWidth != n.Style.BorderWidth || prev.Style.Radius != n.Style.Radius || prev.Style.Shadow != n.Style.Shadow {
				s := n.Style
				if s.Radius == 0 {
					s.Radius = 6
				}
				patchLayer(b.view, prev.Style, s, n.H)
			}
		} else {
			if prev.Text != n.Text {
				send(b.view, "setTitle:", ns(n.Text))
			}
			if prev.Style.FontSize != n.Style.FontSize || prev.Style.FontWeight != n.Style.FontWeight || prev.Style.Mono != n.Style.Mono {
				send(b.view, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
			}
		}
		if prev.Disabled != n.Disabled {
			send(b.view, "setEnabled:", !n.Disabled)
		}
	case "checkbox", "toggle":
		if prev.Checked != n.Checked {
			state := 0
			if n.Checked {
				state = 1
			}
			send(b.view, "setState:", uintptr(state))
		}
		if prev.Disabled != n.Disabled {
			send(b.view, "setEnabled:", !n.Disabled)
		}
	case "select":
		if prev.Disabled != n.Disabled {
			send(b.view, "setEnabled:", !n.Disabled)
		}
		if prev.Options != n.Options {
			send(b.view, "removeAllItems")
			for _, opt := range splitSelectOptions(n.Options) {
				send(b.view, "addItemWithTitle:", ns(opt))
			}
		}
		if prev.Style.FontSize != n.Style.FontSize || prev.Style.FontWeight != n.Style.FontWeight || prev.Style.Mono != n.Style.Mono {
			send(b.view, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		}
		if n.Value != "" && (prev.Value != n.Value || prev.Options != n.Options) {
			send(b.view, "selectItemWithTitle:", ns(n.Value))
		}
	case "canvas":
		if prev.Style != n.Style || heightChanged {
			patchLayer(b.view, prev.Style, n.Style, n.H)
		}
		if prev.Value != n.Value || widthChanged || heightChanged {
			drawAppleCanvas(b.view, n, "NSColor")
		}
	case "img":
		if prev.Src != n.Src {
			setDarwinImage(b.view, n.Src)
		}
		if prev.Src != n.Src || prev.Style.TextColor != n.Style.TextColor {
			tintDarwinImage(b.view, n)
		}
		if prev.Style != n.Style {
			patchLayer(b.view, prev.Style, n.Style, n.H)
		}
	case "progress":
		if b.extra != 0 {
			if prev.Progress != n.Progress || widthChanged || heightChanged {
				pct := max(0, min(1, n.Progress/100))
				send(b.extra, "setFrame:", rect{0, 0, n.W * pct, n.H})
			}
			if prev.Style.TextColor != n.Style.TextColor || prev.Style.Bg != n.Style.Bg {
				setProgressColors(send(b.view, "layer"), b.extra, n.Style)
			}
		}
	default:
		if prev.Style.Bg != n.Style.Bg || prev.Style.BorderColor != n.Style.BorderColor || prev.Style.BorderWidth != n.Style.BorderWidth || prev.Style.Radius != n.Style.Radius || prev.Style.Shadow != n.Style.Shadow || heightChanged {
			patchLayer(b.view, prev.Style, n.Style, n.H)
		}
		if n.Style.ScrollY {
			if prev.Disabled && !n.Disabled && b.events["scroll"] != "" {
				h.scrollPending = true
			}
			sv := b.scrollView()
			if b.extra != 0 {
				if widthChanged || heightChanged {
					send(sv, "setFrame:", rect{0, 0, n.W, n.H})
				}
				if prev.Style.Radius != n.Style.Radius || prev.Style.BorderWidth != n.Style.BorderWidth || heightChanged {
					clipScrollLayer(sv, n.Style, n.H)
				}
			}
			doc := send(sv, "documentView")
			docH := 0.0
			if doc != 0 {
				for _, c := range n.Children {
					if end := c.Y + c.H; end > docH {
						docH = end
					}
				}
				docH = max(n.H, docH+n.Style.PadBottom)
				cur := objc.Send[rect](doc, selector("frame"))
				if cur.w != n.W || cur.h != docH {
					send(doc, "setFrame:", rect{0, 0, n.W, docH})
				}
			}
			if b.virtual {
				clip := send(sv, "contentView")
				bounds := objc.Send[rect](clip, selector("bounds"))
				top := max(0, min(anchor, docH-bounds.h))
				if top != bounds.y {
					send(clip, "scrollToPoint:", nsPoint{bounds.x, top})
					send(sv, "reflectScrolledClipView:", clip)
				}
				h.syncVirtualRows(b, n, sv, true)
				return
			}
		}
		h.patchChildren(b, n.Children)
	}
}

func (h *darwinHost) patchChildren(b *widgetBinding, children []*Node) {
	// Most updates only change text, styles or frames.
	same := len(b.kids) == len(children)
	if same {
		for i, k := range b.kids {
			if !canPatch(k, children[i]) {
				same = false
				break
			}
		}
	}
	if same {
		for i, k := range b.kids {
			h.patch(k, children[i])
		}
		return
	}
	matched, used := matchChildren(len(b.kids), func(i int) *Node { return b.kids[i].node }, children)
	for i, j := range matched {
		if j >= 0 && !canPatch(b.kids[j], children[i]) {
			matched[i], used[j] = -1, false
		}
	}
	for j, k := range b.kids {
		if !used[j] {
			h.unmountBinding(k)
		}
	}
	parent := b.view
	if b.doc != 0 {
		parent = b.doc
	}
	next := make([]*widgetBinding, len(children))
	for i, j := range matched {
		if j < 0 {
			next[i] = h.mount(parent, children[i])
			continue
		}
		next[i] = b.kids[j]
		h.patch(next[i], children[i])
		if children[i].Overlay != "" {
			// New siblings were appended above this retained panel. Reestablish
			// layout order without replacing the panel or its text editor.
			send(parent, "addSubview:positioned:relativeTo:", next[i].view, uintptr(1), id(0))
		}
	}
	b.kids = next
}

func (h *darwinHost) unmountBinding(b *widgetBinding) {
	if b == nil {
		return
	}
	if h.dragged == b {
		h.drop = dropGesture{}
		h.dragged = nil
	}
	for _, k := range b.kids {
		h.unmountBinding(k)
	}
	for _, k := range b.vPool {
		h.unmountBinding(k)
	}
	b.vPool = nil
	if b.doc != 0 && (b.virtual || b.events["scroll"] != "") {
		if clip := send(b.scrollView(), "contentView"); clip != 0 {
			nc := send(class("NSNotificationCenter"), "defaultCenter")
			send(nc, "removeObserver:name:object:", h.target, ns("NSViewBoundsDidChangeNotification"), clip)
			delete(h.byClip, clip)
		}
	}
	if b.extra != 0 {
		delete(h.byView, b.extra)
	}
	if b.view != 0 {
		delete(h.byView, b.view)
		send(b.view, "removeFromSuperview")
		// Balance mount's alloc. A button may close its own menu while
		// AppKit is still dispatching its action, so defer the final release.
		send(b.view, "autorelease")
	}
}

func (b *widgetBinding) scrollView() id {
	if b.extra != 0 {
		return b.extra
	}
	return b.view
}

// Prefer the first surviving visible row, excluding overscan. Use the mounted
// frames because resize lays out the same Node pointers in place. Ambiguous
// keys and missing anchors fall back to the absolute offset.
func (b *widgetBinding) anchoredTop(bounds rect, next []*Node) float64 {
	if bounds.y <= 0 {
		return 0
	}
	type candidate struct {
		count int
		next  *Node
	}
	candidates := make(map[string]candidate)
	for _, row := range b.kids {
		f := row.frame
		if key := row.node.Key; key != "" && !row.node.Style.Hidden && f.h > 0 && f.y+f.h > bounds.y && f.y < bounds.y+bounds.h {
			candidates[key] = candidate{}
		}
	}
	if len(candidates) == 0 {
		return bounds.y
	}
	for _, n := range b.node.Children {
		if c, ok := candidates[n.Key]; ok {
			c.count++
			candidates[n.Key] = c
		}
	}
	for _, n := range next {
		if c, ok := candidates[n.Key]; ok {
			if c.next != nil {
				delete(candidates, n.Key)
			} else {
				c.next = n
				candidates[n.Key] = c
			}
		}
	}
	for _, row := range b.kids {
		c := candidates[row.node.Key]
		if n := c.next; c.count == 1 && n != nil && !n.Style.Hidden && n.H > 0 {
			return bounds.y + n.Y - row.frame.y
		}
	}
	return bounds.y
}

func (h *darwinHost) registerRow(row *widgetBinding, mounted bool) {
	if mounted {
		h.byView[row.view] = row
	} else {
		delete(h.byView, row.view)
	}
	for _, k := range row.kids {
		h.registerRow(k, mounted)
	}
}

func (h *darwinHost) recycleRow(b, row *widgetBinding) {
	if !reusableRow(row.node) {
		h.unmountBinding(row)
		return
	}
	if len(b.vPool) >= virtualPoolLimit {
		h.unmountBinding(b.vPool[0])
		b.vPool = slices.Delete(b.vPool, 0, 1)
	}
	// Keep mount's alloc reference until reuse or teardown, but detached
	// senders must never be able to dispatch an action.
	h.registerRow(row, false)
	send(row.view, "removeFromSuperview")
	b.vPool = append(b.vPool, row)
}

func (h *darwinHost) takeRow(b *widgetBinding, n *Node) *widgetBinding {
	index := -1
	if len(b.vPool) != 0 && reusableRow(n) {
		for i, row := range b.vPool {
			if compatibleRow(row.node, n) {
				index = i
				if n.Key != "" && row.node.Key == n.Key {
					break
				}
			}
		}
	}
	if index < 0 {
		return h.mount(b.doc, n)
	}
	row := b.vPool[index]
	b.vPool = slices.Delete(b.vPool, index, index+1)
	h.patch(row, n)
	h.registerRow(row, true)
	send(b.doc, "addSubview:", row.view)
	return row
}

func (h *darwinHost) syncVirtualRows(b *widgetBinding, n *Node, sv id, patchExisting bool) {
	bounds := objc.Send[rect](send(sv, "contentView"), selector("bounds"))
	first, last := visibleRange(n.Children, bounds.y, bounds.y+bounds.h, virtualScrollOverscan)
	if !patchExisting && first == b.vFirst && last == b.vLast {
		return
	}
	// Store just [first,last), and match unkeyed rows by their absolute
	// index. During a pure scroll the underlying indices cannot change.
	old := b.kids
	next := make([]*widgetBinding, last-first)
	var keyed map[string]int
	if patchExisting {
		keyed = make(map[string]int, len(old))
		for i, row := range old {
			if row.node.Key != "" {
				keyed[row.node.Key] = i
			}
		}
	}
	for i, child := range n.Children[first:last] {
		j := first + i - b.vFirst
		if patchExisting && child.Key != "" {
			var found bool
			if j, found = keyed[child.Key]; !found {
				continue
			}
		}
		if j >= 0 && j < len(old) && canPatch(old[j], child) {
			next[i], old[j] = old[j], nil
		}
	}
	for _, row := range old {
		if row != nil {
			h.recycleRow(b, row)
		}
	}
	for i, row := range next {
		if row == nil {
			next[i] = h.takeRow(b, n.Children[first+i])
		} else if patchExisting {
			h.patch(row, n.Children[first+i])
		}
	}
	b.kids, b.vFirst, b.vLast = next, first, last
}

func (h *darwinHost) handleScrollBounds(clip id) {
	b, ok := h.byClip[clip]
	if !ok || b == nil || b.node == nil {
		return
	}
	if !b.virtual {
		// Bounds notifications also arrive during patches. Coalesce them and
		// read only surviving clips after the current AppKit event returns.
		h.scrollPending = true
		return
	}
	if !b.vSync {
		b.vSync = true
		h.syncVirtualRows(b, b.node, b.scrollView(), false)
		b.vSync = false
	}
}

func (h *darwinHost) mount(parent id, n *Node) *widgetBinding {
	frame := rect{n.X, n.Y, n.W, n.H}
	b := &widgetBinding{node: n, events: n.Events, dark: h.dark, frame: frame}

	switch n.Tag {
	case "h1", "h2", "h3", "p", "span", "label":
		// If styled as a pill/badge (bg/border/radius), wrap in a flipped container
		// so padding, border radius, and vertical text centering look crisp in AppKit.
		if isBadgeStyle(n.Style) {
			box := send(send(h.flippedClass, "alloc"), "initWithFrame:", frame)
			applyLayer(box, n.Style, n.H)
			textH := min(n.H, n.Style.FontSize*1.45)
			ty := max(0, (n.H-textH)/2)
			tf := send(send(class("NSTextField"), "alloc"), "initWithFrame:", rect{n.Style.PadLeft, ty, max(0, n.W-n.Style.PadLeft-n.Style.PadRight), textH})
			send(tf, "setEditable:", false)
			send(tf, "setSelectable:", false)
			send(tf, "setBezeled:", false)
			send(tf, "setDrawsBackground:", false)
			send(tf, "setStringValue:", ns(n.Text))
			send(tf, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
			send(tf, "setAlignment:", uintptr(1)) // NSTextAlignmentCenter inside pill
			if n.Style.TextColor.Set {
				send(tf, "setTextColor:", nsColor(n.Style.TextColor))
			}
			send(box, "addSubview:", tf)
			release(tf)
			send(parent, "addSubview:", box)
			b.view = box
			b.extra = tf
			break
		}
		tf := send(send(class("NSTextField"), "alloc"), "initWithFrame:", frame)
		send(tf, "setEditable:", false)
		send(tf, "setSelectable:", false)
		send(tf, "setBezeled:", false)
		send(tf, "setDrawsBackground:", false)
		send(tf, "setStringValue:", ns(n.Text))
		send(tf, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		if n.Style.TextColor.Set {
			send(tf, "setTextColor:", nsColor(n.Style.TextColor))
		}
		if n.Style.Truncate {
			send(tf, "setLineBreakMode:", uintptr(4)) // NSLineBreakByTruncatingTail
		} else if n.Style.WrapText {
			send(tf, "setUsesSingleLineMode:", false)
			send(tf, "setLineBreakMode:", uintptr(0)) // NSLineBreakByWordWrapping
		}
		if n.Style.Align > 0 {
			send(tf, "setAlignment:", uintptr(n.Style.Align))
		}
		send(parent, "addSubview:", tf)
		b.view = tf

	case "input":
		cls := "NSTextField"
		if n.Type == "password" {
			cls = "NSSecureTextField"
		}
		tf := send(send(class(cls), "alloc"), "initWithFrame:", frame)
		send(tf, "setEditable:", true)
		send(tf, "setEnabled:", !n.Disabled)
		send(tf, "setBezeled:", true)
		send(tf, "setBezelStyle:", uintptr(1)) // NSTextFieldRoundedBezel
		send(tf, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		send(tf, "setDelegate:", h.target)
		if n.Style.TextColor.Set {
			setFieldColor(tf, n.Style.TextColor)
		}
		if n.Placeholder != "" {
			send(tf, "setPlaceholderString:", ns(n.Placeholder))
		}
		if n.Value != "" {
			send(tf, "setStringValue:", ns(n.Value))
		}
		send(parent, "addSubview:", tf)
		b.view = tf
		if n.Type == "search-command" && !n.Disabled && !n.Style.Hidden {
			h.commandFocus = tf
		}

	case "textarea":
		ls := h.textareaLayerStyle(n.Style)
		bw := ls.BorderWidth
		innerW := max(0, n.W-2*bw)
		innerH := max(0, n.H-2*bw)

		outer := send(send(h.flippedClass, "alloc"), "initWithFrame:", frame)
		applyLayer(outer, ls, n.H)

		sv := send(send(class("NSScrollView"), "alloc"), "initWithFrame:", rect{bw, bw, innerW, innerH})
		send(sv, "setHasVerticalScroller:", true)
		send(sv, "setAutohidesScrollers:", true)
		send(sv, "setDrawsBackground:", false)
		clipScrollLayer(sv, ls, n.H)

		tv := send(send(class("NSTextView"), "alloc"), "initWithFrame:", rect{0, 0, innerW, innerH})
		send(tv, "setEditable:", !n.Disabled)
		send(tv, "setSelectable:", !n.Disabled)
		send(tv, "setRichText:", false)
		send(tv, "setAllowsUndo:", true)
		send(tv, "setDrawsBackground:", true)
		send(tv, "setMinSize:", struct{ w, h float64 }{innerW, innerH})
		send(tv, "setVerticallyResizable:", true)
		send(tv, "setHorizontallyResizable:", false)
		send(tv, "setAutoresizingMask:", uintptr(2)) // NSViewWidthSizable
		send(tv, "setTextContainerInset:", struct{ w, h float64 }{6, 6})
		send(tv, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		fg, bg := h.textareaColors(n.Style)
		send(tv, "setTextColor:", nsColor(fg))
		send(tv, "setBackgroundColor:", nsColor(bg))
		send(tv, "setInsertionPointColor:", nsColor(fg))
		if tc := send(tv, "textContainer"); tc != 0 {
			send(tc, "setWidthTracksTextView:", true)
		}
		if n.Value != "" {
			send(tv, "setString:", ns(n.Value))
		}
		send(tv, "setDelegate:", h.target)
		send(sv, "setDocumentView:", tv)
		release(tv)
		send(outer, "addSubview:", sv)
		release(sv)
		send(parent, "addSubview:", outer)
		b.view = outer
		b.extra = tv
		h.byView[tv] = b

	case "button":
		cls := class("NSButton")
		if n.Events["contextmenu"] != "" {
			cls = h.contextButton
		}
		btn := send(send(cls, "alloc"), "initWithFrame:", frame)
		send(btn, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		send(btn, "setTarget:", h.target)
		send(btn, "setAction:", selector("onAction:"))
		send(btn, "setEnabled:", !n.Disabled)
		if n.Style.Bg.Set {
			// Render styled Tailwind buttons with CALayer so colors stay vivid
			// even when the window is unfocused (unlike AppKit bezelColor).
			send(btn, "setBordered:", false)
			if n.Style.Radius == 0 {
				s := n.Style
				s.Radius = 6
				applyLayer(btn, s, n.H)
			} else {
				applyLayer(btn, n.Style, n.H)
			}
			applyButtonTitle(btn, n.Text, n.Style)
		} else {
			send(btn, "setTitle:", ns(n.Text))
			send(btn, "setBezelStyle:", uintptr(1)) // NSBezelStyleRounded
		}
		send(parent, "addSubview:", btn)
		b.view = btn

	case "checkbox":
		cb := send(send(class("NSButton"), "alloc"), "initWithFrame:", frame)
		send(cb, "setButtonType:", uintptr(3)) // NSButtonTypeSwitch
		send(cb, "setTitle:", ns(n.Text))
		send(cb, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		send(cb, "setTarget:", h.target)
		send(cb, "setAction:", selector("onAction:"))
		state := 0
		if n.Checked {
			state = 1
		}
		send(cb, "setState:", uintptr(state))
		send(cb, "setEnabled:", !n.Disabled)
		send(parent, "addSubview:", cb)
		b.view = cb

	case "toggle":
		sw := send(send(class("NSSwitch"), "alloc"), "initWithFrame:", frame)
		send(sw, "setTarget:", h.target)
		send(sw, "setAction:", selector("onAction:"))
		state := 0
		if n.Checked {
			state = 1
		}
		send(sw, "setState:", uintptr(state))
		send(sw, "setEnabled:", !n.Disabled)
		send(parent, "addSubview:", sw)
		b.view = sw

	case "select":
		pop := send(send(class("NSPopUpButton"), "alloc"), "initWithFrame:pullsDown:", frame, false)
		send(pop, "setEnabled:", !n.Disabled)
		send(pop, "setFont:", makeFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		for _, opt := range splitSelectOptions(n.Options) {
			send(pop, "addItemWithTitle:", ns(opt))
		}
		if n.Value != "" {
			send(pop, "selectItemWithTitle:", ns(n.Value))
		}
		send(pop, "setTarget:", h.target)
		send(pop, "setAction:", selector("onAction:"))
		send(parent, "addSubview:", pop)
		b.view = pop

	case "progress":
		track := send(send(h.flippedClass, "alloc"), "initWithFrame:", frame)
		send(track, "setWantsLayer:", true)
		tl := send(track, "layer")
		r := n.H / 2
		send(tl, "setCornerRadius:", r)
		send(tl, "setMasksToBounds:", true)

		fill := send(class("CALayer"), "layer")
		pct := max(0, min(1, n.Progress/100))
		send(fill, "setFrame:", rect{0, 0, n.W * pct, n.H})
		setProgressColors(tl, fill, n.Style)
		send(fill, "setCornerRadius:", r)
		send(tl, "addSublayer:", fill)

		send(parent, "addSubview:", track)
		b.view = track
		b.extra = fill

	case "canvas":
		v := send(send(h.flippedClass, "alloc"), "initWithFrame:", frame)
		send(v, "setWantsLayer:", true)
		applyLayer(v, n.Style, n.H)
		send(parent, "addSubview:", v)
		drawAppleCanvas(v, n, "NSColor")
		b.view = v

	case "img":
		iv := send(send(class("NSImageView"), "alloc"), "initWithFrame:", frame)
		send(iv, "setImageScaling:", uintptr(0)) // NSImageScaleProportionallyDown
		setDarwinImage(iv, n.Src)
		tintDarwinImage(iv, n)
		if n.Style.Radius > 0 || n.Style.Bg.Set || n.Style.BorderWidth > 0 {
			applyLayer(iv, n.Style, n.H)
		}
		send(parent, "addSubview:", iv)
		b.view = iv

	default:
		if n.Style.ScrollY {
			svFrame := frame
			var outer id
			styled := hasLayerStyle(n.Style)
			if styled {
				outer = send(send(h.flippedClass, "alloc"), "initWithFrame:", frame)
				applyLayer(outer, n.Style, n.H)
				svFrame = rect{0, 0, n.W, n.H}
			}
			sv := send(send(class("NSScrollView"), "alloc"), "initWithFrame:", svFrame)
			send(sv, "setHasVerticalScroller:", true)
			send(sv, "setDrawsBackground:", false)
			send(sv, "setAutohidesScrollers:", true)
			if styled {
				clipScrollLayer(sv, n.Style, n.H)
			}
			docH := 0.0
			for _, c := range n.Children {
				if end := c.Y + c.H; end > docH {
					docH = end
				}
			}
			docH = max(n.H, docH+n.Style.PadBottom)
			doc := send(send(h.flippedClass, "alloc"), "initWithFrame:", rect{0, 0, n.W, docH})
			send(sv, "setDocumentView:", doc)
			release(doc)
			b.doc = doc
			// A list managed by the app already contains just its visible window.
			// Reconcile those children by key even if their count crosses 24.
			if n.Events["scroll"] == "" && len(n.Children) > virtualScrollThreshold {
				b.virtual = true
				h.syncVirtualRows(b, n, sv, false)
			} else {
				for _, c := range n.Children {
					b.kids = append(b.kids, h.mount(doc, c))
				}
			}
			if b.virtual || n.Events["scroll"] != "" {
				if clip := send(sv, "contentView"); clip != 0 {
					send(clip, "setPostsBoundsChangedNotifications:", true)
					nc := send(class("NSNotificationCenter"), "defaultCenter")
					send(nc, "addObserver:selector:name:object:", h.target, selector("onScrollBounds:"), ns("NSViewBoundsDidChangeNotification"), clip)
					h.byClip[clip] = b
				}
			}
			if styled {
				send(outer, "addSubview:", sv)
				release(sv)
				send(parent, "addSubview:", outer)
				b.view = outer
				b.extra = sv
			} else {
				send(parent, "addSubview:", sv)
				b.view = sv
			}
			break
		}
		viewClass := h.flippedClass
		if splitHandle(n) || dragSource(n) {
			viewClass = h.dividerClass
		}
		v := send(send(viewClass, "alloc"), "initWithFrame:", frame)
		applyLayer(v, n.Style, n.H)
		for _, c := range n.Children {
			b.kids = append(b.kids, h.mount(v, c))
		}
		send(parent, "addSubview:", v)
		b.view = v
	}

	if n.Style.Hidden {
		send(b.view, "setHidden:", true)
	}
	if alpha := darwinAlpha(n); alpha != 1 {
		send(b.view, "setAlphaValue:", alpha)
	}
	h.byView[b.view] = b
	return b
}

// Always assign the new image, including nil on a missing file or a cleared
// source. A reused cell must not display a previous record's image.
func setDarwinImage(view id, src string) {
	var img id
	if strings.HasPrefix(src, "sf:") {
		img = send(class("NSImage"), "imageWithSystemSymbolName:accessibilityDescription:", ns(src[3:]), id(0))
	} else if src != "" {
		img = send(send(class("NSImage"), "alloc"), "initWithContentsOfFile:", ns(src))
		defer release(img)
	}
	send(view, "setImage:", img)
}

func tintDarwinImage(view id, n *Node) {
	var tint id
	if strings.HasPrefix(n.Src, "sf:") && n.Style.TextColor.Set {
		tint = nsColor(n.Style.TextColor)
	}
	send(view, "setContentTintColor:", tint)
}

type fontKey struct {
	size   float64
	weight int
	mono   bool
}

// Keep frequently reused styles. Additional dynamic values use AppKit's
// autoreleased objects without taking an extra process-lifetime retain.
const (
	darwinColorLimit = 512
	darwinFontLimit  = 128
)

var (
	colorCache       = map[Color]id{}
	fontCache        = map[fontKey]id{}
	attrKeyColor     id
	fontMu           sync.Mutex
	attrKeyFont      = sync.OnceValue(func() id { return send(ns("NSFont"), "retain") })
	attrKeyPara      id
	buttonCenterPara id
)

func setFieldColor(field id, c Color) {
	if c.Set {
		send(field, "setTextColor:", nsColor(c))
	} else {
		send(field, "setTextColor:", send(class("NSColor"), "controlTextColor"))
	}
}

func setProgressColors(track, fill id, s Style) {
	bg, fg := s.Bg, s.TextColor
	if !bg.Set {
		bg = Color{0.886, 0.910, 0.941, 1, true}
	}
	if !fg.Set {
		fg = Color{0.145, 0.388, 0.922, 1, true}
	}
	send(track, "setBackgroundColor:", cgColor(bg))
	send(fill, "setBackgroundColor:", cgColor(fg))
}

func nsColor(c Color) id {
	if cached, ok := colorCache[c]; ok {
		return cached
	}
	v := send(class("NSColor"), "colorWithSRGBRed:green:blue:alpha:", c.R, c.G, c.B, c.A)
	if v != 0 && len(colorCache) < darwinColorLimit {
		v = send(v, "retain")
		colorCache[c] = v
	}
	return v
}

func (h *darwinHost) textareaColors(s Style) (fg, bg Color) {
	fg = s.TextColor
	if !fg.Set {
		if h.dark {
			fg = Color{0.945, 0.961, 0.976, 1, true}
		} else {
			fg = Color{0.059, 0.090, 0.165, 1, true}
		}
	}
	bg = s.Bg
	if !bg.Set {
		if h.dark {
			bg = Color{0.118, 0.161, 0.231, 1, true}
		} else {
			bg = Color{1, 1, 1, 1, true}
		}
	}
	return fg, bg
}

func (h *darwinHost) textareaLayerStyle(s Style) Style {
	out := s
	if out.BorderWidth == 0 {
		out.BorderWidth = 1
	}
	if !out.BorderColor.Set {
		if h.dark {
			out.BorderColor = Color{0.278, 0.333, 0.412, 1, true}
		} else {
			out.BorderColor = Color{0.796, 0.835, 0.882, 1, true}
		}
	}
	if out.Radius == 0 {
		out.Radius = 6
	}
	if !out.Bg.Set {
		_, out.Bg = h.textareaColors(s)
	}
	return out
}

func clipScrollLayer(sv id, s Style, viewH float64) {
	if s.Radius <= 0 {
		return
	}
	r := s.Radius
	if r > 100 && viewH > 0 {
		r = viewH / 2
	} else if r > 100 {
		r = 10
	}
	r = max(0, r-s.BorderWidth)
	send(sv, "setWantsLayer:", true)
	if layer := send(sv, "layer"); layer != 0 {
		send(layer, "setCornerRadius:", r)
		send(layer, "setMasksToBounds:", true)
	}
}

func cgColor(c Color) id {
	// Only the NSColor is owned by our cache. A borrowed CGColor can become
	// invalid as soon as the last layer using it is unmounted.
	return send(nsColor(c), "CGColor")
}

// Clear only overrides that disappeared, such as a dark-only background.
func patchLayer(v id, old, next Style, viewH float64) {
	if hasLayerStyle(old) {
		layer := send(v, "layer")
		if old.Bg.Set && !next.Bg.Set {
			send(layer, "setBackgroundColor:", id(0))
		}
		if old.BorderWidth > 0 && next.BorderWidth == 0 {
			send(layer, "setBorderWidth:", 0.0)
		}
		if old.Shadow > 0 && next.Shadow == 0 {
			send(layer, "setShadowOpacity:", float32(0))
		}
		if old.Radius > 0 && next.Radius == 0 {
			send(layer, "setCornerRadius:", 0.0)
			send(layer, "setMasksToBounds:", false)
		}
	}
	applyLayer(v, next, viewH)
}

func applyLayer(v id, s Style, viewH float64) {
	if !hasLayerStyle(s) {
		return
	}
	send(v, "setWantsLayer:", true)
	layer := send(v, "layer")
	if layer == 0 {
		return
	}
	if s.Bg.Set {
		send(layer, "setBackgroundColor:", cgColor(s.Bg))
	}
	if s.Radius > 0 {
		r := s.Radius
		if r > 100 && viewH > 0 {
			r = viewH / 2
		} else if r > 100 {
			r = 10
		}
		send(layer, "setCornerRadius:", r)
		send(layer, "setMasksToBounds:", s.Shadow == 0)
	}
	if s.BorderWidth > 0 {
		send(layer, "setBorderWidth:", s.BorderWidth)
		bc := s.BorderColor
		if !bc.Set {
			bc = Color{0.886, 0.910, 0.941, 1, true}
		}
		send(layer, "setBorderColor:", cgColor(bc))
	}
	if s.Shadow > 0 {
		send(layer, "setShadowColor:", cgColor(Color{0, 0, 0, 1, true}))
		send(layer, "setShadowOffset:", struct{ w, h float64 }{0, -1.5})
		if s.Shadow == 1 {
			send(layer, "setShadowOpacity:", float32(0.06))
			send(layer, "setShadowRadius:", float64(4))
		} else {
			send(layer, "setShadowOpacity:", float32(0.12))
			send(layer, "setShadowRadius:", float64(10))
		}
	}
}

func applyButtonTitle(btn id, title string, s Style) {
	if attrKeyColor == 0 {
		attrKeyColor = send(ns("NSColor"), "retain")
		attrKeyPara = send(ns("NSParagraphStyle"), "retain")
		buttonCenterPara = send(class("NSMutableParagraphStyle"), "new")
		send(buttonCenterPara, "setAlignment:", uintptr(1)) // NSTextAlignmentCenter
	}
	fg := s.TextColor
	if !fg.Set {
		fg = Color{1, 1, 1, 1, true}
	}
	dict := send(class("NSMutableDictionary"), "dictionaryWithCapacity:", uintptr(3))
	send(dict, "setObject:forKey:", nsColor(fg), attrKeyColor)
	send(dict, "setObject:forKey:", makeFont(s.FontSize, s.FontWeight, s.Mono), attrKeyFont())
	send(dict, "setObject:forKey:", buttonCenterPara, attrKeyPara)
	attr := send(send(class("NSAttributedString"), "alloc"), "initWithString:attributes:", ns(title), dict)
	send(btn, "setAttributedTitle:", attr)
	send(attr, "release")
}

func makeFont(size float64, weight int, mono bool) id {
	// Text measurement can be requested concurrently with a UI render.
	fontMu.Lock()
	defer fontMu.Unlock()
	key := fontKey{size: size, weight: weight, mono: mono}
	if cached, ok := fontCache[key]; ok {
		return cached
	}
	// NSFontWeight values: regular 0.0, medium 0.23, semibold 0.30, bold 0.40
	w := 0.0
	switch {
	case weight >= 700:
		w = 0.40
	case weight >= 600:
		w = 0.30
	case weight >= 500:
		w = 0.23
	}
	var f id
	if mono {
		f = send(class("NSFont"), "monospacedSystemFontOfSize:weight:", size, w)
	} else {
		f = send(class("NSFont"), "systemFontOfSize:weight:", size, w)
	}
	if f != 0 && len(fontCache) < darwinFontLimit {
		f = send(f, "retain")
		fontCache[key] = f
	}
	return f
}

type macTextMeasurer struct{}

func (macTextMeasurer) MeasureText(text string, fontSize float64, weight int, mono bool, maxWidth float64) TextMetrics {
	if text == "" {
		return TextMetrics{Height: fontSize * 1.42}
	}
	font := makeFont(fontSize, weight, mono)
	if font == 0 {
		return heuristicMeasureText(text, fontSize, weight, mono, maxWidth)
	}
	dict := send(class("NSDictionary"), "dictionaryWithObject:forKey:", font, attrKeyFont())
	limit := nsSize{w: 1e6, h: 1e6}
	opts := uintptr(0)
	if maxWidth > 0 {
		limit.w = maxWidth
		opts = 1 // NSStringDrawingUsesLineFragmentOrigin
	}
	r := objc.Send[rect](ns(text), selector("boundingRectWithSize:options:attributes:context:"), limit, opts, dict, id(0))
	h := math.Ceil(r.h)
	if h < fontSize*1.2 {
		h = fontSize * 1.42
	}
	return TextMetrics{Width: math.Ceil(r.w), Height: h}
}

var _ = unsafe.Sizeof(uintptr(0))
