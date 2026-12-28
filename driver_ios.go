//go:build ios && arm64 && !tailnative_web

package tailnative

import (
	"fmt"
	"runtime"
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
type iosInsets struct{ top, left, bottom, right float64 }

var iosSel = objc.RegisterName

func iosClass(name string) iosID                { return iosID(objc.GetClass(name)) }
func iosSend(obj iosID, m string, args ...any) iosID { return obj.Send(iosSel(m), args...) }
func iosNS(value string) iosID                  { return iosSend(iosClass("NSString"), "stringWithUTF8String:", value) }
func iosStr(obj iosID) string {
	if obj == 0 {
		return ""
	}
	return objc.Send[string](obj, iosSel("UTF8String"))
}

const (
	uiControlEventTouchUpInside      uintptr = 1 << 6
	uiControlEventValueChanged       uintptr = 1 << 12
	uiControlEventEditingChanged     uintptr = 1 << 17
	uiControlEventEditingDidEndExit  uintptr = 1 << 19
	uiUserInterfaceStyleDark         int     = 2
	uiTextBorderStyleRoundedRect     uintptr = 3
	uiViewContentModeScaleAspectFit  uintptr = 1
	uiAlertControllerStyleAlert      uintptr = 1
	uiAlertActionStyleDefault        uintptr = 0
	uiAlertActionStyleCancel         uintptr = 1
)

type iosBinding struct {
	view   iosID
	node   *Node
	events map[string]string
}

type iosHost struct {
	mu       sync.Mutex
	host     hostController
	cfg      windowConfig
	win      iosID
	vc       iosID
	rootView iosID
	target   iosID
	dark     bool
	width    float64
	height   float64
	topInset float64
	botInset float64
	inAction bool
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
		host:   host,
		cfg:    cfg,
		width:  cfg.width,
		height: cfg.height,
		byView: map[iosID]*iosBinding{},
	}
	activeIOSHost = h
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
			{Cmd: iosSel("onTap:"), Fn: func(self iosID, cmd iosSEL, sender iosID) {
				if activeIOSHost != nil {
					activeIOSHost.handleTap(sender)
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
	if bounds.w > 0 && bounds.h > 0 {
		h.width = bounds.w
		h.height = bounds.h
	}
	insets := objc.Send[iosInsets](win, iosSel("safeAreaInsets"))
	h.topInset = insets.top
	h.botInset = insets.bottom

	vc := iosSend(iosClass("UIViewController"), "new")
	rootView := iosSend(vc, "view")
	iosSend(rootView, "setFrame:", bounds)
	iosSend(win, "setRootViewController:", vc)
	h.vc = vc
	h.rootView = rootView
	h.dark = h.detectDark()
	_ = h.rerender()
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

func (h *iosHost) wake() {
	if h.rootView == 0 {
		return
	}
	_ = h.host.drainQueue()
	_ = h.rerender()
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

func (h *iosHost) handleTap(sender iosID) {
	b, ok := h.byView[sender]
	if !ok || h.inAction {
		return
	}
	if name := b.events["click"]; name != "" {
		h.inAction = true
		if h.host.emitEvent(name, Event{Name: name, Value: b.node.Value}) {
			_ = h.rerender()
		}
		h.inAction = false
	}
}

func (h *iosHost) handleTextChange(sender iosID) {
	b, ok := h.byView[sender]
	if !ok {
		return
	}
	if name := b.events["change"]; name != "" {
		h.host.emitEvent(name, Event{Name: name, Value: iosStr(iosSend(sender, "text"))})
	}
}

func (h *iosHost) handleSubmit(sender iosID) {
	b, ok := h.byView[sender]
	if !ok || h.inAction {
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
	if !ok || h.inAction {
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

func (h *iosHost) handleTextViewChange(tv iosID) {
	b, ok := h.byView[tv]
	if !ok {
		return
	}
	if name := b.events["change"]; name != "" {
		h.host.emitEvent(name, Event{Name: name, Value: iosStr(iosSend(tv, "text"))})
	}
}

func (h *iosHost) rerender() error {
	if h.rootView == 0 {
		return nil
	}
	root, err := h.host.renderTree(h.dark)
	if err != nil || root == nil {
		return err
	}
	availH := max(0, h.height-h.topInset-h.botInset)
	Layout(root, h.width, availH)
	for _, b := range h.bindings {
		iosSend(b.view, "removeFromSuperview")
	}
	h.bindings = nil
	h.byView = map[iosID]*iosBinding{}
	root.Y += h.topInset
	h.mount(h.rootView, root)
	if root.Style.Bg.Set {
		iosSend(h.rootView, "setBackgroundColor:", uiColor(root.Style.Bg))
	}
	return nil
}

func (h *iosHost) mount(parent iosID, n *Node) {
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
		if n.Style.Bg.Set || h.dark {
			iosSend(tf, "setBorderStyle:", uintptr(0))
			st := n.Style
			if !st.Bg.Set {
				st.Bg = Color{0.059, 0.090, 0.165, 1, true}
			}
			if st.BorderWidth <= 0 {
				st.BorderWidth = 1
				st.BorderColor = Color{0.278, 0.333, 0.412, 1, true}
			}
			if st.Radius <= 0 {
				st.Radius = 8
			}
			iosSend(tf, "setBackgroundColor:", uiColor(st.Bg))
			applyIOSLayer(tf, st, n.H)
			pad := iosSend(iosSend(iosClass("UIView"), "alloc"), "initWithFrame:", iosRect{0, 0, 12, n.H})
			iosSend(tf, "setLeftView:", pad)
			iosSend(tf, "setLeftViewMode:", uintptr(3)) // UITextFieldViewModeAlways
			if h.dark && !n.Style.TextColor.Set {
				iosSend(tf, "setTextColor:", uiColor(Color{0.945, 0.961, 0.976, 1, true}))
			}
		} else {
			iosSend(tf, "setBorderStyle:", uiTextBorderStyleRoundedRect)
		}
		if n.Style.TextColor.Set {
			iosSend(tf, "setTextColor:", uiColor(n.Style.TextColor))
		}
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
		iosSend(tv, "setDelegate:", h.target)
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
	case "img":
		iv := iosSend(iosSend(iosClass("UIImageView"), "alloc"), "initWithFrame:", frame)
		iosSend(iv, "setContentMode:", uiViewContentModeScaleAspectFit)
		if strings.HasPrefix(n.Src, "sf:") {
			img := iosSend(iosClass("UIImage"), "systemImageNamed:", iosNS(n.Src[3:]))
			if img != 0 {
				iosSend(iv, "setImage:", img)
			}
			if n.Style.TextColor.Set {
				iosSend(iv, "setTintColor:", uiColor(n.Style.TextColor))
			}
		} else if n.Src != "" {
			img := iosSend(iosClass("UIImage"), "imageWithContentsOfFile:", iosNS(n.Src))
			if img != 0 {
				iosSend(iv, "setImage:", img)
			}
		}
		v = iv
	default:
		if n.Style.ScrollY {
			sv := iosSend(iosSend(iosClass("UIScrollView"), "alloc"), "initWithFrame:", frame)
			applyIOSLayer(sv, n.Style, n.H)
			docH := 0.0
			for _, c := range n.Children {
				if end := c.Y + c.H; end > docH {
					docH = end
				}
				h.mount(sv, c)
			}
			iosSend(sv, "setContentSize:", iosSize{n.W, max(n.H, docH+n.Style.PadBottom)})
			v = sv
		} else {
			box := iosSend(iosSend(iosClass("UIView"), "alloc"), "initWithFrame:", frame)
			applyIOSLayer(box, n.Style, n.H)
			for _, c := range n.Children {
				h.mount(box, c)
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
		h.bindings = append(h.bindings, b)
		h.byView[v] = b
	}
}

func uiColor(c Color) iosID {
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

var _ = unsafe.Sizeof(uintptr(0))
