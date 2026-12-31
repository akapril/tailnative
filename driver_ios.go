//go:build ios && arm64 && !tailnative_web

package tailnative

import (
	"fmt"
	"math"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego/objc"
)

type iosDriver struct{}

func newPlatformDriver() platformDriver { return iosDriver{} }

type iosID = objc.ID
type iosSEL = objc.SEL
type iosRect struct{ x, y, w, h float64 }
type iosSize struct{ w, h float64 }
type iosPoint struct{ x, y float64 }
type iosInsets struct{ top, left, bottom, right float64 }

var iosSel = objc.RegisterName

func iosClass(name string) iosID                     { return iosID(objc.GetClass(name)) }
func iosSend(obj iosID, m string, args ...any) iosID { return obj.Send(iosSel(m), args...) }
func iosNS(value string) iosID                       { return iosSend(iosClass("NSString"), "stringWithUTF8String:", value) }
func iosStr(obj iosID) string {
	if obj == 0 {
		return ""
	}
	return objc.Send[string](obj, iosSel("UTF8String"))
}

const (
	uiControlEventTouchUpInside     uintptr = 1 << 6
	uiControlEventValueChanged      uintptr = 1 << 12
	uiControlEventEditingChanged    uintptr = 1 << 17
	uiControlEventEditingDidEndExit uintptr = 1 << 19
	uiApplicationStateActive        int     = 0
	uiUserInterfaceStyleLight       int     = 1
	uiUserInterfaceStyleDark        int     = 2
	uiTextBorderStyleRoundedRect    uintptr = 3
	uiViewContentModeScaleAspectFit uintptr = 1
	uiAlertControllerStyleAlert     uintptr = 1
	uiAlertActionStyleDefault       uintptr = 0
	uiAlertActionStyleCancel        uintptr = 1
)

type iosBinding struct {
	nodeID     uint32
	pan        iosID
	drop       dropGesture
	panOrigin  float64
	panLast    string
	lastScroll int
	longPress  iosID // retained by the button
	view       iosID
	node       *Node
	events     map[string]string
}

type iosHost struct {
	wakeMu      sync.Mutex
	wakeQueued  bool
	wakePending bool

	host     hostController
	cfg      windowConfig
	win      iosID
	vc       iosID
	rootView iosID
	target   iosID
	dark     bool
	life     hostLifecycle
	width    float64
	height   float64
	viewport viewport
	inAction bool
	rec      Reconciler
	lists    scrollWindows
	rootID   uint32
	byNodeID map[uint32]*iosBinding
	byView   map[iosID]*iosBinding
	bindings []*iosBinding
	delegate iosID
	initOnce sync.Once
}

var activeIOSHost *iosHost

func (iosDriver) run(host hostController) error {
	runtime.LockOSThread()
	cfg := host.windowConfig()
	h := &iosHost{
		host:     host,
		cfg:      cfg,
		width:    cfg.width,
		height:   cfg.height,
		byNodeID: map[uint32]*iosBinding{},
		byView:   map[iosID]*iosBinding{},
	}
	activeIOSHost = h
	SetTextMeasurer(iosTextMeasurer{})
	if err := h.registerClasses(); err != nil {
		return err
	}

	host.attachCallbacks(hostCallbacks{
		wake:     h.wake,
		pick:     func(string, bool) string { return "" },
		save:     func(string, string) string { return "" },
		mbTitle:  func(string) {},
		winTitle: h.setTitle,
		resize:   func(float64, float64) {},
		copyText: h.copyText,
		paste:    h.pasteText,
		alert:    h.showAlert,
		confirm:  func(title, msg string) bool { h.showAlert(title, msg); return false },
		quit:     func() {},
	})

	// UIKit attaches via TailNativeAppDelegate -> application:didFinishLaunchingWithOptions:.
	// If already running inside an existing UIWindow (e.g. embedded Swift host), mount immediately.
	app := iosSend(iosClass("UIApplication"), "sharedApplication")
	if app != 0 {
		if win := iosSend(app, "keyWindow"); win != 0 {
			h.attachToWindow(win)
			return nil
		}
	}
	return fmt.Errorf("tailnative ios: call UIApplicationMain with TailNativeAppDelegate or embed into a key UIWindow")
}

func (h *iosHost) registerClasses() error {
	var regErr error
	h.initOnce.Do(func() {
		tc, err := objc.RegisterClass("TailNativeIOSTarget", objc.GetClass("NSObject"), nil, nil, []objc.MethodDef{
			{Cmd: iosSel("onWake:"), Fn: func(self iosID, cmd iosSEL, sender iosID) {
				if h := activeIOSHost; h != nil && h.target == self {
					h.handleWake()
				}
			}},
			{Cmd: iosSel("onDidBecomeActive:"), Fn: func(self iosID, cmd iosSEL, note iosID) {
				if h := activeIOSHost; h != nil && h.target == self {
					h.refreshAppearance(h.readViewport())
					h.life.setActive(h.host, true)
				}
			}},
			{Cmd: iosSel("onWillResignActive:"), Fn: func(self iosID, cmd iosSEL, note iosID) {
				if h := activeIOSHost; h != nil && h.target == self {
					h.life.setActive(h.host, false)
				}
			}},
			{Cmd: iosSel("onTraitsChanged:"), Fn: func(self iosID, cmd iosSEL, view iosID) {
				if h := activeIOSHost; h != nil && h.rootView == view {
					h.refreshAppearance(h.readViewport())
				}
			}},
			{Cmd: iosSel("onTap:"), Fn: func(self iosID, cmd iosSEL, sender iosID) {
				if activeIOSHost != nil {
					activeIOSHost.handleButton(sender, "click")
				}
			}},
			{Cmd: iosSel("onContextPress:"), Fn: func(self iosID, cmd iosSEL, recognizer iosID) {
				const began = 1
				if h := activeIOSHost; h != nil && objc.Send[int](recognizer, iosSel("state")) == began {
					h.handleButton(iosSend(recognizer, "view"), "contextmenu")
				}
			}},
			{Cmd: iosSel("onTextChanged:"), Fn: func(self iosID, cmd iosSEL, sender iosID) {
				if activeIOSHost != nil {
					activeIOSHost.handleTextChange(sender)
				}
			}},
			{Cmd: iosSel("onSubmit:"), Fn: func(self iosID, cmd iosSEL, sender iosID) {
				if activeIOSHost != nil {
					activeIOSHost.handleSubmit(sender)
				}
			}},
			{Cmd: iosSel("onValueChanged:"), Fn: func(self iosID, cmd iosSEL, sender iosID) {
				if activeIOSHost != nil {
					activeIOSHost.handleValueChange(sender)
				}
			}},
			{Cmd: iosSel("onDividerPan:"), Fn: func(self iosID, cmd iosSEL, sender iosID) {
				if h := activeIOSHost; h != nil {
					h.handleDividerPan(sender)
				}
			}},
			{Cmd: iosSel("scrollViewDidScroll:"), Fn: func(self iosID, cmd iosSEL, sender iosID) {
				if activeIOSHost != nil {
					activeIOSHost.handleScroll(sender)
				}
			}},
			{Cmd: iosSel("textViewDidChange:"), Fn: func(self iosID, cmd iosSEL, tv iosID) {
				if activeIOSHost != nil {
					activeIOSHost.handleTextViewChange(tv)
				}
			}},
		})
		if err != nil {
			regErr = err
			return
		}
		h.target = iosSend(iosID(tc), "new")

		// Watch the controller we own, including when embedded in a host
		// whose UIWindow or application delegate we do not control.
		onLayout := func(self iosID, cmd iosSEL) {
			self.SendSuper(cmd)
			if h := activeIOSHost; h != nil && h.vc == self && h.readViewport() {
				_ = h.rerender()
			}
		}
		methods := []objc.MethodDef{
			{Cmd: iosSel("viewDidLayoutSubviews"), Fn: onLayout},
			{Cmd: iosSel("viewSafeAreaInsetsDidChange"), Fn: onLayout},
		}
		if iosClass("UITraitUserInterfaceStyle") == 0 { // iOS 15–16
			methods = append(methods, objc.MethodDef{Cmd: iosSel("traitCollectionDidChange:"), Fn: func(self iosID, cmd iosSEL, previous iosID) {
				self.SendSuper(cmd, previous)
				if h := activeIOSHost; h != nil && h.vc == self {
					h.refreshAppearance(h.readViewport())
				}
			}})
		}
		_, err = objc.RegisterClass("TailNativeIOSController", objc.GetClass("UIViewController"), nil, nil, methods)
		if err != nil {
			regErr = err
			return
		}

		dc, err := objc.RegisterClass("TailNativeAppDelegate", objc.GetClass("UIResponder"), nil, nil, []objc.MethodDef{
			{Cmd: iosSel("application:didFinishLaunchingWithOptions:"), Fn: func(self iosID, cmd iosSEL, app iosID, opts iosID) bool {
				if activeIOSHost != nil {
					screen := iosSend(iosClass("UIScreen"), "mainScreen")
					bounds := objc.Send[iosRect](screen, iosSel("bounds"))
					win := iosSend(iosSend(iosClass("UIWindow"), "alloc"), "initWithFrame:", bounds)
					activeIOSHost.attachToWindow(win)
					iosSend(win, "makeKeyAndVisible")
				}
				return true
			}},
		})
		if err != nil {
			regErr = err
			return
		}
		h.delegate = iosSend(iosID(dc), "new")
	})
	return regErr
}

func (h *iosHost) attachToWindow(win iosID) {
	h.win = win
	bounds := objc.Send[iosRect](win, iosSel("bounds"))
	vc := iosSend(iosClass("TailNativeIOSController"), "new")
	switch h.cfg.darkMode {
	case "light":
		iosSend(vc, "setOverrideUserInterfaceStyle:", uiUserInterfaceStyleLight)
	case "dark":
		iosSend(vc, "setOverrideUserInterfaceStyle:", uiUserInterfaceStyleDark)
	}
	rootView := iosSend(vc, "view")
	iosSend(rootView, "setFrame:", bounds)
	iosSend(win, "setRootViewController:", vc)
	h.vc = vc
	h.rootView = rootView
	h.readViewport()
	h.dark = h.detectDark()
	h.life.setTheme(h.host, h.dark)
	// Dispatch before Run has no wake callback. Apply it to the first frame.
	h.host.drainQueue()
	_ = h.rerender()

	if trait := iosClass("UITraitUserInterfaceStyle"); trait != 0 {
		traits := iosSend(iosClass("NSArray"), "arrayWithObject:", trait)
		traits = iosSend(traits, "arrayByAddingObject:", iosClass("UITraitPreferredContentSizeCategory"))
		iosSend(rootView, "registerForTraitChanges:withTarget:action:", traits, h.target, iosSel("onTraitsChanged:"))
	}

	// Observe UIApplication itself so an embedded host can keep its own
	// delegate. It may already be active when the Go tree is first attached.
	app := iosSend(iosClass("UIApplication"), "sharedApplication")
	center := iosSend(iosClass("NSNotificationCenter"), "defaultCenter")
	iosSend(center, "addObserver:selector:name:object:", h.target, iosSel("onDidBecomeActive:"), iosNS("UIApplicationDidBecomeActiveNotification"), app)
	iosSend(center, "addObserver:selector:name:object:", h.target, iosSel("onWillResignActive:"), iosNS("UIApplicationWillResignActiveNotification"), app)
	h.life.setActive(h.host, objc.Send[int](app, iosSel("applicationState")) == uiApplicationStateActive)
}

// UIKit already reports logical points. Use the same Dynamic Type ratio for
// measurement and native fonts, including per-view category overrides.
func (h *iosHost) readViewport() bool {
	bounds := objc.Send[iosRect](h.rootView, iosSel("bounds"))
	if bounds.w <= 0 || bounds.h <= 0 {
		return false
	}
	insets := objc.Send[iosInsets](h.rootView, iosSel("safeAreaInsets"))
	traits := iosSend(h.rootView, "traitCollection")
	metrics := iosSend(iosClass("UIFontMetrics"), "defaultMetrics")
	scale := objc.Send[float64](metrics, iosSel("scaledValueForValue:compatibleWithTraitCollection:"), 17.0, traits) / 17
	next := viewport{top: insets.top, left: insets.left, bottom: insets.bottom, right: insets.right, fontScale: scale}
	return h.setViewport(bounds, next)
}

func (h *iosHost) setViewport(bounds iosRect, next viewport) bool {
	if h.width == bounds.w && h.height == bounds.h && h.viewport == next {
		return false
	}
	if h.viewport.fontScale != 0 && h.viewport.fontScale != next.fontScale {
		SetTextMeasurer(iosTextMeasurer{})
	}
	h.width, h.height, h.viewport = bounds.w, bounds.h, next
	return true
}

func (h *iosHost) refreshAppearance(resized bool) {
	dark := h.detectDark()
	if dark == h.dark {
		if resized {
			_ = h.rerender()
		}
		return
	}
	h.dark = dark
	h.life.setTheme(h.host, dark)
	if err := h.rerender(); err != nil {
		return
	}
	// Unstyled text fields get a dark appearance even when their template
	// produced no patch. Keep the native field, selection and marked text.
	for _, b := range h.byNodeID {
		if b.node.Tag == "input" {
			applyIOSInputStyle(b.view, b.node, dark)
		}
	}
}

func (h *iosHost) detectDark() bool {
	switch h.cfg.darkMode {
	case "dark":
		return true
	case "light":
		return false
	}
	if h.rootView != 0 {
		tc := iosSend(h.rootView, "traitCollection")
		if tc != 0 {
			return objc.Send[int](tc, iosSel("userInterfaceStyle")) == uiUserInterfaceStyleDark
		}
	}
	return false
}

// wake can run on any goroutine. Only touch the immutable NSObject target
// here. All view access and Go callbacks belong on the UIKit main thread.
func (h *iosHost) wake() {
	h.wakeMu.Lock()
	queued := h.wakeQueued
	h.wakeQueued = true
	h.wakePending = true
	h.wakeMu.Unlock()
	if !queued {
		h.postWake()
	}
}

func (h *iosHost) postWake() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	pool := iosSend(iosClass("NSAutoreleasePool"), "new")
	defer iosSend(pool, "drain")
	iosSend(h.target, "performSelectorOnMainThread:withObject:waitUntilDone:", iosSel("onWake:"), iosID(0), false)
}

func (h *iosHost) handleWake() {
	// Keep wakeQueued set while invoking user code. Even if a callback runs
	// a nested event loop, a new Dispatch must wait for the next frame.
	h.wakeMu.Lock()
	h.wakePending = false
	h.wakeMu.Unlock()
	if h.rootView != 0 && h.host.drainQueue() {
		_ = h.rerender()
	}
	h.wakeMu.Lock()
	again := h.wakePending
	h.wakeQueued = again
	h.wakeMu.Unlock()
	if again {
		h.postWake()
	}
}

func (h *iosHost) setTitle(title string) {
	if h.vc != 0 {
		iosSend(h.vc, "setTitle:", iosNS(title))
	}
}

func (h *iosHost) copyText(text string) {
	pb := iosSend(iosClass("UIPasteboard"), "generalPasteboard")
	if pb != 0 {
		iosSend(pb, "setString:", iosNS(text))
	}
}

func (h *iosHost) pasteText() string {
	pb := iosSend(iosClass("UIPasteboard"), "generalPasteboard")
	if pb == 0 {
		return ""
	}
	return iosStr(iosSend(pb, "string"))
}

func (h *iosHost) showAlert(title, msg string) {
	if h.vc == 0 {
		return
	}
	ac := iosSend(iosClass("UIAlertController"), "alertControllerWithTitle:message:preferredStyle:",
		iosNS(title), iosNS(msg), uiAlertControllerStyleAlert)
	ok := iosSend(iosClass("UIAlertAction"), "actionWithTitle:style:handler:",
		iosNS("OK"), uiAlertActionStyleDefault, iosID(0))
	iosSend(ac, "addAction:", ok)
	iosSend(h.vc, "presentViewController:animated:completion:", ac, true, iosID(0))
}

// A recognizer belongs only to buttons that opt in. UIKit cancels the
// normal touch when a long press begins. Rebinding must not stack recognizers.
func (h *iosHost) bindContextPress(b *iosBinding) {
	if b.events["contextmenu"] == "" {
		if b.longPress != 0 {
			iosSend(b.view, "removeGestureRecognizer:", b.longPress)
			b.longPress = 0
		}
		return
	}
	if b.longPress == 0 {
		g := iosSend(iosSend(iosClass("UILongPressGestureRecognizer"), "alloc"), "initWithTarget:action:", h.target, iosSel("onContextPress:"))
		iosSend(b.view, "addGestureRecognizer:", g)
		b.longPress = g
		iosSend(g, "release")
	}
}

func (h *iosHost) handleButton(sender iosID, event string) {
	b, ok := h.byView[sender]
	if !ok || b.node.Disabled || h.inAction {
		return
	}
	if name := b.events[event]; name != "" {
		h.inAction = true
		if h.host.emitEvent(name, Event{Name: name, Value: b.node.Value}) {
			_ = h.rerender()
		}
		h.inAction = false
	}
}

func (h *iosHost) handleTextChange(sender iosID) {
	b, ok := h.byView[sender]
	if !ok || b.node.Disabled {
		return
	}
	if name := b.events["change"]; name != "" {
		h.host.emitEvent(name, Event{Name: name, Value: iosStr(iosSend(sender, "text"))})
	}
}

func (h *iosHost) handleSubmit(sender iosID) {
	b, ok := h.byView[sender]
	if !ok || b.node.Disabled || h.inAction {
		return
	}
	if name := b.events["submit"]; name != "" {
		h.inAction = true
		if h.host.emitEvent(name, Event{Name: name, Value: iosStr(iosSend(sender, "text"))}) {
			_ = h.rerender()
		}
		h.inAction = false
	}
}

func (h *iosHost) handleValueChange(sender iosID) {
	b, ok := h.byView[sender]
	if !ok || b.node.Disabled || h.inAction {
		return
	}
	checked := objc.Send[bool](sender, iosSel("isOn"))
	h.inAction = true
	changed := false
	for _, k := range []string{"toggle", "change"} {
		if name := b.events[k]; name != "" {
			if h.host.emitEvent(name, Event{Name: name, Checked: checked}) {
				changed = true
			}
		}
	}
	if changed {
		_ = h.rerender()
	}
	h.inAction = false
}

func (h *iosHost) handleDividerPan(sender iosID) {
	b := h.byView[iosSend(sender, "view")]
	if b == nil || h.inAction || b.pan != sender {
		return
	}
	if dragSource(b.node) {
		h.handleLocalPan(b, sender)
		return
	}
	axis := splitAxis(b.node)
	if axis == "" {
		return
	}
	switch objc.Send[int](sender, iosSel("state")) {
	case 1: // began
		b.panOrigin = b.node.X
		if axis == "y" {
			b.panOrigin = b.node.Y
		}
		b.panLast = dragValue(b.panOrigin, 0)
	case 2, 3: // changed or ended
	default:
		return
	}
	d := objc.Send[iosPoint](sender, iosSel("translationInView:"), h.rootView)
	delta := d.x
	if axis == "y" {
		delta = d.y
	}
	value := dragValue(b.panOrigin, delta)
	if b.panLast == value {
		return
	}
	b.panLast = value
	name := b.events["drag"]
	h.inAction = true
	defer func() { h.inAction = false }()
	if h.host.emitEvent(name, Event{Name: name, Value: value}) {
		_ = h.rerender()
	}
}

func (h *iosHost) handleLocalPan(b *iosBinding, sender iosID) {
	root := h.rec.Prev()
	if root == nil {
		return
	}
	state := objc.Send[int](sender, iosSel("state"))
	pt := objc.Send[iosPoint](sender, iosSel("locationInView:"), h.rootView)
	var ev Event
	switch state {
	case 1, 2, 3:
		if state == 1 {
			d := objc.Send[iosPoint](sender, iosSel("translationInView:"), h.rootView)
			b.drop.begin(b.node, pt.x-d.x, pt.y-d.y)
		}
		ev = b.drop.update(root.Node, b.node, pt.x, pt.y, state == 3)
	default:
		ev = b.drop.cancel()
	}
	if ev.Name != "" {
		h.inAction = true
		defer func() { h.inAction = false }()
		if h.host.emitEvent(ev.Name, ev) {
			_ = h.rerender()
		}
	}
}

func (h *iosHost) handleScroll(sender iosID) {
	b := h.byView[sender]
	// UITextView uses the same delegate and also sends scroll callbacks.
	if b == nil || h.inAction || b.node.Disabled || !b.node.Style.ScrollY || (b.events["scroll"] == "" && !h.lists.managed(b.node)) {
		return
	}
	offset := objc.Send[iosPoint](sender, iosSel("contentOffset"))
	if h.lists.managed(b.node) {
		if h.lists.scroll(b.node, offset.y) {
			h.inAction = true
			defer func() { h.inAction = false }()
			root := h.lists.reproject(h.rec.Prev().Node)
			ops, rn := h.rec.Reconcile(root)
			h.applyIOSOps(ops, rn)
			h.syncIOSWindows(rn)
		}
		return
	}
	top := int(max(0, offset.y))
	if top == b.lastScroll {
		return
	}
	b.lastScroll = top
	h.inAction = true
	defer func() { h.inAction = false }()
	name := b.events["scroll"]
	if h.host.emitEvent(name, Event{Name: name, Value: strconv.Itoa(top)}) {
		_ = h.rerender()
	}
}

func (h *iosHost) handleTextViewChange(tv iosID) {
	b, ok := h.byView[tv]
	if !ok || b.node.Disabled {
		return
	}
	if name := b.events["change"]; name != "" {
		h.host.emitEvent(name, Event{Name: name, Value: iosStr(iosSend(tv, "text"))})
	}
}

func findIOSReconciled(root *ReconciledNode, id uint32) *ReconciledNode {
	if root == nil {
		return nil
	}
	if root.ID == id {
		return root
	}
	for _, c := range root.Children {
		if got := findIOSReconciled(c, id); got != nil {
			return got
		}
	}
	return nil
}

func (h *iosHost) patchIOSBinding(b *iosBinding, n *Node) {
	old := b.node
	b.node = n
	b.events = n.Events

	if old.X != n.X || old.Y != n.Y || old.W != n.W || old.H != n.H {
		frame := iosRect{n.X, n.Y, max(0, n.W), max(0, n.H)}
		if n.Tag == "toggle" || n.Tag == "checkbox" {
			frame = iosRect{n.X + n.W - 51, n.Y + (n.H-31)/2, 51, 31}
		}
		iosSend(b.view, "setFrame:", frame)
	}

	if old.Style.FontSize != n.Style.FontSize || old.Style.FontWeight != n.Style.FontWeight || old.Style.Mono != n.Style.Mono {
		switch n.Tag {
		case "h1", "h2", "h3", "p", "span", "label", "input", "textarea":
			iosSend(b.view, "setFont:", uiFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		case "button":
			iosSend(iosSend(b.view, "titleLabel"), "setFont:", uiFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		}
	}

	switch n.Tag {
	case "h1", "h2", "h3", "p", "span", "label":
		if old.Text != n.Text {
			iosSend(b.view, "setText:", iosNS(n.Text))
		}
		if old.Style.TextColor != n.Style.TextColor {
			iosSend(b.view, "setTextColor:", iosLabelColor(n.Style.TextColor))
		}
		patchIOSLayer(b.view, old.Style, n.Style, n.H)
	case "button":
		h.bindContextPress(b)
		if old.Text != n.Text {
			iosSend(b.view, "setTitle:forState:", iosNS(n.Text), uintptr(0))
		}
		if old.Disabled != n.Disabled {
			iosSend(b.view, "setEnabled:", !n.Disabled)
		}
		patchIOSLayer(b.view, old.Style, n.Style, n.H)
		if old.Style.TextColor != n.Style.TextColor {
			iosSend(b.view, "setTitleColor:forState:", uiColor(n.Style.TextColor), uintptr(0))
		}
	case "input", "textarea":
		// An appearance-only patch must not overwrite uncommitted edits.
		if old.Value != n.Value && iosStr(iosSend(b.view, "text")) != n.Value {
			iosSend(b.view, "setText:", iosNS(n.Value))
		}
		if n.Tag == "textarea" {
			patchIOSLayer(b.view, old.Style, n.Style, n.H)
			if old.Style.TextColor != n.Style.TextColor {
				iosSend(b.view, "setTextColor:", iosLabelColor(n.Style.TextColor))
			}
		}
		if old.Disabled != n.Disabled {
			if n.Disabled {
				iosSend(b.view, "resignFirstResponder")
			}
			if n.Tag == "input" {
				iosSend(b.view, "setEnabled:", !n.Disabled)
			} else {
				iosSend(b.view, "setEditable:", !n.Disabled)
			}
		}
	case "toggle", "checkbox":
		cur := objc.Send[bool](b.view, iosSel("isOn"))
		if cur != n.Checked {
			iosSend(b.view, "setOn:animated:", n.Checked, true)
		}
		if old.Disabled != n.Disabled {
			iosSend(b.view, "setEnabled:", !n.Disabled)
		}
	case "progress":
		if old.Progress != n.Progress {
			iosSend(b.view, "setProgress:animated:", float32(max(0, min(1, n.Progress/100))), true)
		}
		if old.Style.TextColor != n.Style.TextColor {
			iosSend(b.view, "setProgressTintColor:", uiColor(n.Style.TextColor))
		}
		if old.Style.Bg != n.Style.Bg {
			iosSend(b.view, "setTrackTintColor:", uiColor(n.Style.Bg))
		}
	case "canvas":
		patchIOSLayer(b.view, old.Style, n.Style, n.H)
		if old.Value != n.Value || old.W != n.W || old.H != n.H {
			drawAppleCanvas(b.view, n, "UIColor")
		}
	case "img":
		if old.Src != n.Src {
			setIOSImage(b.view, n.Src)
		}
		if old.Src != n.Src || old.Style.TextColor != n.Style.TextColor {
			tintIOSImage(b.view, n)
		}
	default:
		if b.pan != 0 {
			b.drop.rebind(n)
			if splitAxis(n) != splitAxis(old) || dropEnabled(n) != dropEnabled(old) {
				iosSend(b.pan, "setEnabled:", false)
				if splitAxis(n) != "" || dropEnabled(n) {
					iosSend(b.pan, "setEnabled:", true)
				}
			}
		}
		if n.Style.ScrollY && (n.Events["scroll"] != "") != (old.Events["scroll"] != "") {
			var delegate iosID
			if n.Events["scroll"] != "" {
				delegate = h.target
			}
			iosSend(b.view, "setDelegate:", delegate)
		}
		patchIOSLayer(b.view, old.Style, n.Style, n.H)
	}

	if n.Style.HasOpacity || old.Style.HasOpacity {
		iosSend(b.view, "setAlpha:", n.Style.Opacity)
	}
	if b.nodeID == h.rootID && old.Style.Bg != n.Style.Bg {
		iosSend(h.rootView, "setBackgroundColor:", uiColor(n.Style.Bg))
	}
}

// Forget all descendants before UIKit can call back during removal. Only the
// roots need removeFromSuperview; sending messages to their children after
// detaching the parent can access views that no longer exist.
func (h *iosHost) detachRemoved(ops []PatchOp, root *ReconciledNode) {
	keep := retainedNodeIDs(ops, root)
	if keep == nil {
		return
	}
	var removed []iosID
	for _, op := range ops {
		if op.Op == PatchRemove {
			if b := h.byNodeID[op.ID]; b != nil {
				removed = append(removed, b.view)
			}
		}
	}
	live := h.bindings[:0]
	for _, b := range h.bindings {
		if keep[b.nodeID] {
			live = append(live, b)
			continue
		}
		delete(h.byNodeID, b.nodeID)
		delete(h.byView, b.view)
	}
	clear(h.bindings[len(live):])
	h.bindings = live
	for _, v := range removed {
		iosSend(v, "removeFromSuperview")
	}
}

func (h *iosHost) applyIOSOps(ops []PatchOp, rn *ReconciledNode) {
	prev := h.inAction
	h.inAction = true
	defer func() { h.inAction = prev }()

	h.detachRemoved(ops, rn)
	reorder := false
	for _, op := range ops {
		if op.ParentID == h.rootID && (op.Op == PatchCreate || op.Op == PatchMove) {
			reorder = true
		}
		switch op.Op {
		case PatchUpdate:
			if b, ok := h.byNodeID[op.ID]; ok && op.Node != nil {
				h.patchIOSBinding(b, op.Node)
			}
		case PatchCreate:
			parent := h.byNodeID[op.ParentID]
			if parent == nil {
				continue
			}
			sub := findIOSReconciled(rn, op.ID)
			if sub == nil {
				continue
			}
			h.mountReconciled(parent.view, sub)
		}
	}
	if reorder && rn != nil {
		if root := h.byNodeID[h.rootID]; root != nil {
			for _, child := range rn.Children {
				if child.Node != nil && child.Node.Overlay != "" {
					if panel := h.byNodeID[child.ID]; panel != nil {
						iosSend(root.view, "bringSubviewToFront:", panel.view)
					}
				}
			}
		}
	}
}

// Apply the safe area exactly once, before snapshotting. Child coordinates
// stay local to the root view on both the initial mount and later patches.
func (h *iosHost) reconcileRoot(root *Node) ([]PatchOp, *ReconciledNode) {
	layoutViewport(root, h.width, h.height, h.viewport)
	h.lists.project(root)
	return h.rec.Reconcile(root)
}

func (h *iosHost) rerender() error {
	if h.rootView == 0 {
		return nil
	}
	root, err := h.host.renderTree(h.dark)
	if err != nil || root == nil {
		return err
	}
	ops, rn := h.reconcileRoot(root)
	prev := h.inAction
	h.inAction = true
	defer func() { h.syncIOSWindows(rn); h.inAction = prev }()
	if len(ops) == 0 {
		return nil
	}
	if len(ops) == 1 && ops[0].Op == PatchReplace {
		old := h.byNodeID[h.rootID]
		h.bindings = nil
		h.byView = map[iosID]*iosBinding{}
		h.byNodeID = map[uint32]*iosBinding{}
		h.rootID = rn.ID
		if old != nil {
			iosSend(old.view, "removeFromSuperview")
		}
		h.mountReconciled(h.rootView, rn)
		if root.Style.Bg.Set {
			iosSend(h.rootView, "setBackgroundColor:", uiColor(root.Style.Bg))
		}
		return nil
	}
	h.applyIOSOps(ops, rn)
	return nil
}

func (h *iosHost) mountReconciled(parent iosID, rn *ReconciledNode) {
	if rn == nil || rn.Node == nil || rn.Node.Style.Hidden {
		return
	}
	h.mountNode(parent, rn.Node, rn)
}

func (h *iosHost) mountNode(parent iosID, n *Node, rn *ReconciledNode) {
	if n == nil || n.Style.Hidden {
		return
	}
	frame := iosRect{n.X, n.Y, max(0, n.W), max(0, n.H)}
	var v iosID

	switch n.Tag {
	case "h1", "h2", "h3", "p", "span", "label":
		lbl := iosSend(iosSend(iosClass("UILabel"), "alloc"), "initWithFrame:", frame)
		iosSend(lbl, "setText:", iosNS(n.Text))
		iosSend(lbl, "setFont:", uiFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		isBadge := n.Style.Bg.Set || n.Style.Radius > 0 || n.Style.BorderWidth > 0
		if isBadge {
			iosSend(lbl, "setTextAlignment:", uintptr(1)) // NSTextAlignmentCenter
			iosSend(lbl, "setClipsToBounds:", true)
		} else {
			iosSend(lbl, "setTextAlignment:", uintptr(n.Style.Align))
		}
		if n.Style.TextColor.Set {
			iosSend(lbl, "setTextColor:", uiColor(n.Style.TextColor))
		}
		if n.Style.WrapText {
			iosSend(lbl, "setNumberOfLines:", uintptr(0))
		} else {
			iosSend(lbl, "setNumberOfLines:", uintptr(1))
		}
		applyIOSLayer(lbl, n.Style, n.H)
		v = lbl
	case "button":
		btn := iosSend(iosClass("UIButton"), "buttonWithType:", uintptr(0))
		iosSend(btn, "setFrame:", frame)
		iosSend(btn, "setTitle:forState:", iosNS(n.Text), uintptr(0))
		if n.Style.TextColor.Set {
			iosSend(btn, "setTitleColor:forState:", uiColor(n.Style.TextColor), uintptr(0))
		}
		if n.Style.Bg.Set {
			iosSend(btn, "setBackgroundColor:", uiColor(n.Style.Bg))
		}
		if lbl := iosSend(btn, "titleLabel"); lbl != 0 {
			iosSend(lbl, "setFont:", uiFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		}
		applyIOSLayer(btn, n.Style, n.H)
		iosSend(btn, "setEnabled:", !n.Disabled)
		iosSend(btn, "addTarget:action:forControlEvents:", h.target, iosSel("onTap:"), uiControlEventTouchUpInside)
		v = btn
	case "input":
		tf := iosSend(iosSend(iosClass("UITextField"), "alloc"), "initWithFrame:", frame)
		iosSend(tf, "setFont:", uiFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		applyIOSInputStyle(tf, n, h.dark)
		iosSend(tf, "setEnabled:", !n.Disabled)
		if n.Value != "" {
			iosSend(tf, "setText:", iosNS(n.Value))
		}
		if n.Placeholder != "" {
			iosSend(tf, "setPlaceholder:", iosNS(n.Placeholder))
		}
		if n.Type == "password" {
			iosSend(tf, "setSecureTextEntry:", true)
		}
		iosSend(tf, "addTarget:action:forControlEvents:", h.target, iosSel("onTextChanged:"), uiControlEventEditingChanged)
		iosSend(tf, "addTarget:action:forControlEvents:", h.target, iosSel("onSubmit:"), uiControlEventEditingDidEndExit)
		v = tf
	case "textarea":
		tv := iosSend(iosSend(iosClass("UITextView"), "alloc"), "initWithFrame:", frame)
		iosSend(tv, "setFont:", uiFont(n.Style.FontSize, n.Style.FontWeight, n.Style.Mono))
		if n.Value != "" {
			iosSend(tv, "setText:", iosNS(n.Value))
		}
		iosSend(tv, "setEditable:", !n.Disabled)
		iosSend(tv, "setDelegate:", h.target)
		if n.Style.TextColor.Set {
			iosSend(tv, "setTextColor:", uiColor(n.Style.TextColor))
		}
		applyIOSLayer(tv, n.Style, n.H)
		v = tv
	case "toggle", "checkbox":
		// UISwitch has a fixed 51x31pt intrinsic size on iOS; align its right edge cleanly.
		swFrame := iosRect{n.X + n.W - 51, n.Y + (n.H-31)/2, 51, 31}
		sw := iosSend(iosSend(iosClass("UISwitch"), "alloc"), "initWithFrame:", swFrame)
		iosSend(sw, "setOn:", n.Checked)
		iosSend(sw, "setEnabled:", !n.Disabled)
		iosSend(sw, "addTarget:action:forControlEvents:", h.target, iosSel("onValueChanged:"), uiControlEventValueChanged)
		v = sw
	case "progress":
		pv := iosSend(iosSend(iosClass("UIProgressView"), "alloc"), "initWithFrame:", frame)
		if n.Style.TextColor.Set {
			iosSend(pv, "setProgressTintColor:", uiColor(n.Style.TextColor))
		}
		if n.Style.Bg.Set {
			iosSend(pv, "setTrackTintColor:", uiColor(n.Style.Bg))
		}
		iosSend(pv, "setProgress:animated:", float32(max(0, min(1, n.Progress/100))), false)
		v = pv
	case "canvas":
		v = iosSend(iosSend(iosClass("UIView"), "alloc"), "initWithFrame:", frame)
		applyIOSLayer(v, n.Style, n.H)
		drawAppleCanvas(v, n, "UIColor")
	case "img":
		iv := iosSend(iosSend(iosClass("UIImageView"), "alloc"), "initWithFrame:", frame)
		iosSend(iv, "setContentMode:", uiViewContentModeScaleAspectFit)
		setIOSImage(iv, n.Src)
		tintIOSImage(iv, n)
		v = iv
	default:
		if n.Style.ScrollY {
			sv := iosSend(iosSend(iosClass("UIScrollView"), "alloc"), "initWithFrame:", frame)
			applyIOSLayer(sv, n.Style, n.H)
			docH := 0.0
			if rn != nil {
				for _, rc := range rn.Children {
					if rc != nil && rc.Node != nil {
						if end := rc.Node.Y + rc.Node.H; end > docH {
							docH = end
						}
						h.mountReconciled(sv, rc)
					}
				}
			} else {
				for _, c := range n.Children {
					if end := c.Y + c.H; end > docH {
						docH = end
					}
					h.mountNode(sv, c, nil)
				}
			}
			if n.Events["scroll"] != "" {
				iosSend(sv, "setDelegate:", h.target)
			}
			iosSend(sv, "setContentSize:", iosSize{n.W, max(n.H, docH+n.Style.PadBottom)})
			v = sv
		} else {
			box := iosSend(iosSend(iosClass("UIView"), "alloc"), "initWithFrame:", frame)
			applyIOSLayer(box, n.Style, n.H)
			if rn != nil {
				for _, rc := range rn.Children {
					h.mountReconciled(box, rc)
				}
			} else {
				for _, c := range n.Children {
					h.mountNode(box, c, nil)
				}
			}
			v = box
		}
	}

	if v != 0 {
		if n.Style.HasOpacity {
			iosSend(v, "setAlpha:", n.Style.Opacity)
		}
		iosSend(parent, "addSubview:", v)
		b := &iosBinding{view: v, node: n, events: n.Events}
		if splitHandle(n) || dragSource(n) {
			g := iosSend(iosSend(iosClass("UIPanGestureRecognizer"), "alloc"), "initWithTarget:action:", h.target, iosSel("onDividerPan:"))
			iosSend(g, "setEnabled:", splitAxis(n) != "" || dropEnabled(n))
			iosSend(v, "addGestureRecognizer:", g)
			b.pan = g
			iosSend(g, "release")
		}
		if n.Tag == "button" {
			h.bindContextPress(b)
		} else {
			// addSubview retains each alloc/init view. UIButton is the only
			// convenience constructor here and has no ownership to transfer.
			iosSend(v, "release")
		}
		if rn != nil {
			b.nodeID = rn.ID
			h.byNodeID[rn.ID] = b
		}
		h.bindings = append(h.bindings, b)
		h.byView[v] = b
	}
}

func applyIOSInputStyle(tf iosID, n *Node, dark bool) {
	st := n.Style
	if st.Bg.Set || dark {
		iosSend(tf, "setBorderStyle:", uintptr(0))
		if !st.Bg.Set {
			st.Bg = tailwindColors["slate-900"]
		}
		if st.BorderWidth <= 0 {
			st.BorderWidth = 1
			st.BorderColor = tailwindColors["slate-600"]
		}
		if st.Radius <= 0 {
			st.Radius = 8
		}
		applyIOSLayer(tf, st, n.H)
		if iosSend(tf, "leftView") == 0 {
			pad := iosSend(iosSend(iosClass("UIView"), "alloc"), "initWithFrame:", iosRect{0, 0, 12, n.H})
			iosSend(tf, "setLeftView:", pad)
			iosSend(pad, "release")
		}
		iosSend(tf, "setLeftViewMode:", uintptr(3)) // UITextFieldViewModeAlways
		if dark && !st.TextColor.Set {
			st.TextColor = tailwindColors["slate-100"]
		}
	} else {
		iosSend(tf, "setLeftViewMode:", uintptr(0))
		iosSend(tf, "setBackgroundColor:", iosID(0))
		layer := iosSend(tf, "layer")
		iosSend(layer, "setBorderWidth:", 0.0)
		iosSend(layer, "setCornerRadius:", 0.0)
		iosSend(layer, "setMasksToBounds:", false)
		iosSend(tf, "setBorderStyle:", uiTextBorderStyleRoundedRect)
	}
	iosSend(tf, "setTextColor:", iosLabelColor(st.TextColor))
}

func setIOSImage(view iosID, src string) {
	var img iosID
	if strings.HasPrefix(src, "sf:") {
		img = iosSend(iosClass("UIImage"), "systemImageNamed:", iosNS(src[3:]))
	} else if src != "" {
		// Require the exact local path before asking UIKit to resolve
		// image resources. A missing file must clear the reused view.
		path := iosNS(src)
		manager := iosSend(iosClass("NSFileManager"), "defaultManager")
		if objc.Send[bool](manager, iosSel("fileExistsAtPath:"), path) {
			img = iosSend(iosClass("UIImage"), "imageWithContentsOfFile:", path)
		}
	}
	// Assign nil on an invalid or empty source to clear reused cells.
	iosSend(view, "setImage:", img)
}

func tintIOSImage(view iosID, n *Node) {
	var tint iosID
	if strings.HasPrefix(n.Src, "sf:") {
		tint = uiColor(n.Style.TextColor)
	}
	iosSend(view, "setTintColor:", tint)
}

func iosLabelColor(c Color) iosID {
	if !c.Set {
		return iosSend(iosClass("UIColor"), "labelColor")
	}
	return uiColor(c)
}

func uiColor(c Color) iosID {
	if !c.Set {
		return 0
	}
	return iosSend(iosClass("UIColor"), "colorWithRed:green:blue:alpha:", c.R, c.G, c.B, c.A)
}

func uiFont(size float64, weight int, mono bool) iosID {
	// UIFontWeight values: regular 0.0, medium 0.23, semibold 0.30, bold 0.40
	w := 0.0
	switch {
	case weight >= 700:
		w = 0.40
	case weight >= 600:
		w = 0.30
	case weight >= 500:
		w = 0.23
	}
	if mono {
		return iosSend(iosClass("UIFont"), "monospacedSystemFontOfSize:weight:", size, w)
	}
	return iosSend(iosClass("UIFont"), "systemFontOfSize:weight:", size, w)
}

// A dark-only class can disappear entirely when switching back to light.
func patchIOSLayer(v iosID, old, next Style, viewH float64) {
	if old.Bg == next.Bg && old.BorderColor == next.BorderColor && old.BorderWidth == next.BorderWidth && old.Radius == next.Radius {
		return
	}
	if old.Bg.Set && !next.Bg.Set {
		iosSend(v, "setBackgroundColor:", iosID(0))
	}
	if old.BorderWidth > 0 && next.BorderWidth == 0 {
		iosSend(iosSend(v, "layer"), "setBorderWidth:", 0.0)
	}
	if old.Radius > 0 && next.Radius == 0 {
		layer := iosSend(v, "layer")
		iosSend(layer, "setCornerRadius:", 0.0)
		iosSend(layer, "setMasksToBounds:", false)
	}
	applyIOSLayer(v, next, viewH)
}

func applyIOSLayer(v iosID, s Style, viewH float64) {
	if s.Bg.Set {
		iosSend(v, "setBackgroundColor:", uiColor(s.Bg))
	}
	layer := iosSend(v, "layer")
	if layer == 0 {
		return
	}
	if s.Radius > 0 {
		r := s.Radius
		if r > 100 && viewH > 0 {
			r = viewH / 2
		} else if r > 100 {
			r = 10
		}
		iosSend(layer, "setCornerRadius:", r)
		iosSend(layer, "setMasksToBounds:", s.Shadow == 0)
	}
	if s.BorderWidth > 0 {
		iosSend(layer, "setBorderWidth:", s.BorderWidth)
		bc := s.BorderColor
		if !bc.Set {
			bc = Color{0.886, 0.910, 0.941, 1, true}
		}
		iosSend(layer, "setBorderColor:", iosSend(uiColor(bc), "CGColor"))
	}
}

type iosTextMeasurer struct{}

func (iosTextMeasurer) MeasureText(text string, fontSize float64, weight int, mono bool, maxWidth float64) TextMetrics {
	if text == "" {
		return TextMetrics{Height: fontSize * 1.42}
	}
	font := uiFont(fontSize, weight, mono)
	if font == 0 {
		return heuristicMeasureText(text, fontSize, weight, mono, maxWidth)
	}
	dict := iosSend(iosClass("NSDictionary"), "dictionaryWithObject:forKey:", font, iosNS("NSFont"))
	limit := iosSize{w: 1e6, h: 1e6}
	opts := uintptr(0)
	if maxWidth > 0 {
		limit.w = maxWidth
		opts = 1 // NSStringDrawingUsesLineFragmentOrigin
	}
	r := objc.Send[iosRect](iosNS(text), iosSel("boundingRectWithSize:options:attributes:context:"), limit, opts, dict, iosID(0))
	h := math.Ceil(r.h)
	if h < fontSize*1.2 {
		h = fontSize * 1.42
	}
	return TextMetrics{Width: math.Ceil(r.w), Height: h}
}

var _ = unsafe.Sizeof(uintptr(0))

// The reconciler can update rows without emitting a parent operation.
func (h *iosHost) syncIOSWindows(rn *ReconciledNode) {
	n := rn.Node
	if n.Style.ScrollY {
		if b := h.byNodeID[rn.ID]; b != nil {
			b.node = n
			top, managed := h.lists.offset(n)
			var delegate iosID
			if managed || n.Events["scroll"] != "" {
				delegate = h.target
			}
			iosSend(b.view, "setDelegate:", delegate)
			end := 0.0
			for _, c := range rn.Children {
				end = max(end, c.Node.Y+c.Node.H)
			}
			size := iosSize{n.W, max(n.H, end+n.Style.PadBottom)}
			if objc.Send[iosSize](b.view, iosSel("contentSize")) != size {
				iosSend(b.view, "setContentSize:", size)
			}
			if managed {
				pos := objc.Send[iosPoint](b.view, iosSel("contentOffset"))
				if pos.y != top && max(0, min(pos.y, size.h-n.H)) != top {
					iosSend(b.view, "setContentOffset:", iosPoint{pos.x, top})
				}
			}
		}
	}
	for _, c := range rn.Children {
		h.syncIOSWindows(c)
	}
}
