//go:build linux && !tailnative_web

package tailnative

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
)

type gtkDriver struct{}

func newPlatformDriver() platformDriver { return gtkDriver{} }

const (
	gtkWindowTopLevel     int32 = 0
	gtkAlignStart         int32 = 1
	gtkAlignEnd           int32 = 2
	gtkAlignCenter        int32 = 3
	gtkJustifyLeft        int32 = 0
	gtkJustifyRight       int32 = 1
	gtkJustifyCenter      int32 = 2
	gtkEllipsizeEnd       int32 = 3
	gtkWrapWordChar       int32 = 3
	gtkPolicyNever        int32 = 2
	gtkPolicyAuto         int32 = 1
	gtkMessageInfo        int32 = 0
	gtkMessageQuestion    int32 = 2
	gtkButtonsOK          int32 = 1
	gtkButtonsOKCancel    int32 = 3
	gtkResponseOK         int32 = -5
	gtkResponseAccept     int32 = -3
	gtkFileActionOpen     int32 = 0
	gtkFileActionSave     int32 = 1
	gtkFileActionFolder   int32 = 2
	gtkOrientationVert    int32 = 1
	gtkStylePrioApp       uint32 = 600
	gdkSelectionClipboard uintptr = 69 // GDK_ATOM_INTERN fallback via gdk_atom_intern
)

type gtkLib struct {
	initOnce sync.Once
	loadErr  error

	// GLib
	idleAdd func(fn uintptr, data uintptr) uint32

	// GObject
	signalConnectData func(inst uintptr, signal string, handler, data, destroy uintptr, flags uint32) uint64

	// GDK
	atomIntern func(name string, onlyIfExists int32) uintptr

	// GTK
	initCheck              func(argc *int32, argv ***byte) int32
	main                   func()
	mainQuit               func()
	windowNew              func(typ int32) uintptr
	windowSetTitle         func(win uintptr, title string)
	windowSetDefaultSize   func(win uintptr, w, h int32)
	windowResize           func(win uintptr, w, h int32)
	widgetSetSizeRequest   func(w uintptr, width, height int32)
	widgetSetSensitive     func(w uintptr, sens int32)
	widgetSetOpacity       func(w uintptr, opacity float64)
	widgetSetName          func(w uintptr, name string)
	widgetShowAll          func(w uintptr)
	widgetDestroy          func(w uintptr)
	widgetGetStyleContext  func(w uintptr) uintptr
	containerAdd           func(c, w uintptr)
	containerRemove        func(c, w uintptr)
	boxNew                 func(orient int32, spacing int32) uintptr
	boxPackStart           func(box, child uintptr, expand, fill int32, pad uint32)
	fixedNew               func() uintptr
	fixedPut               func(fixed, widget uintptr, x, y int32)
	scrolledWindowNew      func(hadj, vadj uintptr) uintptr
	scrolledSetPolicy      func(sw uintptr, hpol, vpol int32)
	labelNew               func(text string) uintptr
	labelSetXAlign         func(lbl uintptr, xalign float32)
	labelSetJustify        func(lbl uintptr, j int32)
	labelSetLineWrap       func(lbl uintptr, wrap int32)
	labelSetEllipsize      func(lbl uintptr, mode int32)
	buttonNewWithLabel     func(label string) uintptr
	checkButtonNewWithLbl  func(label string) uintptr
	switchNew              func() uintptr
	switchSetActive        func(sw uintptr, active int32)
	switchGetActive        func(sw uintptr) int32
	toggleSetActive        func(tb uintptr, active int32)
	toggleGetActive        func(tb uintptr) int32
	entryNew               func() uintptr
	entrySetText           func(e uintptr, text string)
	entryGetText           func(e uintptr) string
	entrySetPlaceholder    func(e uintptr, text string)
	entrySetVisibility     func(e uintptr, vis int32)
	textViewNew            func() uintptr
	textViewGetBuffer      func(tv uintptr) uintptr
	textViewSetWrapMode    func(tv uintptr, mode int32)
	textBufferSetText      func(buf uintptr, text string, length int32)
	textBufferGetText      func(buf uintptr, start, end uintptr, hidden int32) string
	textBufferGetBounds    func(buf uintptr, start, end uintptr)
	comboTextNew           func() uintptr
	comboTextAppend        func(c uintptr, text string)
	comboTextGetActiveText func(c uintptr) string
	comboSetActive         func(c uintptr, idx int32)
	progressBarNew         func() uintptr
	progressSetFraction    func(p uintptr, frac float64)
	imageNewFromFile       func(path string) uintptr
	imageNewFromIconName   func(name string, size int32) uintptr
	menuBarNew             func() uintptr
	menuNew                func() uintptr
	menuShellAppend        func(shell, child uintptr)
	menuItemNewWithLabel   func(label string) uintptr
	separatorMenuItemNew   func() uintptr
	menuItemSetSubmenu     func(item, sub uintptr)
	clipboardGet           func(sel uintptr) uintptr
	clipboardSetText       func(cb uintptr, text string, length int32)
	clipboardWaitForText   func(cb uintptr) string
	cssProviderNew         func() uintptr
	cssLoadFromData        func(p uintptr, data string, length int64, errPtr uintptr) int32
	styleAddProvider       func(ctx, prov uintptr, prio uint32)
	msgDialogNew           func(parent uintptr, flags uint32, msgType, btns int32, format, arg string) uintptr
	dialogRun              func(dlg uintptr) int32
	fileChooserNew         func(title string, parent uintptr, action int32, cancelText string, cancelResp int32, okText string, okResp int32, end uintptr) uintptr
	fileChooserGetFilename func(fc uintptr) string
	fileChooserSetCurrName func(fc uintptr, name string)
}

var gtk = &gtkLib{}

func (g *gtkLib) ensureLoaded() error {
	g.initOnce.Do(func() {
		gtkH, err := purego.Dlopen("libgtk-3.so.0", purego.RTLD_LAZY)
		if err != nil {
			g.loadErr = fmt.Errorf("libgtk-3.so.0 unavailable (%w); install GTK3 or build with -tags tailnative_web", err)
			return
		}
		glibH, err := purego.Dlopen("libglib-2.0.so.0", purego.RTLD_LAZY)
		if err != nil {
			g.loadErr = fmt.Errorf("libglib-2.0.so.0 unavailable: %w", err)
			return
		}
		gobjH, err := purego.Dlopen("libgobject-2.0.so.0", purego.RTLD_LAZY)
		if err != nil {
			g.loadErr = fmt.Errorf("libgobject-2.0.so.0 unavailable: %w", err)
			return
		}
		gdkH, err := purego.Dlopen("libgdk-3.so.0", purego.RTLD_LAZY)
		if err != nil {
			g.loadErr = fmt.Errorf("libgdk-3.so.0 unavailable: %w", err)
			return
		}

		purego.RegisterLibFunc(&g.idleAdd, glibH, "g_idle_add")
		purego.RegisterLibFunc(&g.signalConnectData, gobjH, "g_signal_connect_data")
		purego.RegisterLibFunc(&g.atomIntern, gdkH, "gdk_atom_intern")

		purego.RegisterLibFunc(&g.initCheck, gtkH, "gtk_init_check")
		purego.RegisterLibFunc(&g.main, gtkH, "gtk_main")
		purego.RegisterLibFunc(&g.mainQuit, gtkH, "gtk_main_quit")
		purego.RegisterLibFunc(&g.windowNew, gtkH, "gtk_window_new")
		purego.RegisterLibFunc(&g.windowSetTitle, gtkH, "gtk_window_set_title")
		purego.RegisterLibFunc(&g.windowSetDefaultSize, gtkH, "gtk_window_set_default_size")
		purego.RegisterLibFunc(&g.windowResize, gtkH, "gtk_window_resize")
		purego.RegisterLibFunc(&g.widgetSetSizeRequest, gtkH, "gtk_widget_set_size_request")
		purego.RegisterLibFunc(&g.widgetSetSensitive, gtkH, "gtk_widget_set_sensitive")
		purego.RegisterLibFunc(&g.widgetSetOpacity, gtkH, "gtk_widget_set_opacity")
		purego.RegisterLibFunc(&g.widgetSetName, gtkH, "gtk_widget_set_name")
		purego.RegisterLibFunc(&g.widgetShowAll, gtkH, "gtk_widget_show_all")
		purego.RegisterLibFunc(&g.widgetDestroy, gtkH, "gtk_widget_destroy")
		purego.RegisterLibFunc(&g.widgetGetStyleContext, gtkH, "gtk_widget_get_style_context")
		purego.RegisterLibFunc(&g.containerAdd, gtkH, "gtk_container_add")
		purego.RegisterLibFunc(&g.containerRemove, gtkH, "gtk_container_remove")
		purego.RegisterLibFunc(&g.boxNew, gtkH, "gtk_box_new")
		purego.RegisterLibFunc(&g.boxPackStart, gtkH, "gtk_box_pack_start")
		purego.RegisterLibFunc(&g.fixedNew, gtkH, "gtk_fixed_new")
		purego.RegisterLibFunc(&g.fixedPut, gtkH, "gtk_fixed_put")
		purego.RegisterLibFunc(&g.scrolledWindowNew, gtkH, "gtk_scrolled_window_new")
		purego.RegisterLibFunc(&g.scrolledSetPolicy, gtkH, "gtk_scrolled_window_set_policy")
		purego.RegisterLibFunc(&g.labelNew, gtkH, "gtk_label_new")
		purego.RegisterLibFunc(&g.labelSetXAlign, gtkH, "gtk_label_set_xalign")
		purego.RegisterLibFunc(&g.labelSetJustify, gtkH, "gtk_label_set_justify")
		purego.RegisterLibFunc(&g.labelSetLineWrap, gtkH, "gtk_label_set_line_wrap")
		purego.RegisterLibFunc(&g.labelSetEllipsize, gtkH, "gtk_label_set_ellipsize")
		purego.RegisterLibFunc(&g.buttonNewWithLabel, gtkH, "gtk_button_new_with_label")
		purego.RegisterLibFunc(&g.checkButtonNewWithLbl, gtkH, "gtk_check_button_new_with_label")
		purego.RegisterLibFunc(&g.switchNew, gtkH, "gtk_switch_new")
		purego.RegisterLibFunc(&g.switchSetActive, gtkH, "gtk_switch_set_active")
		purego.RegisterLibFunc(&g.switchGetActive, gtkH, "gtk_switch_get_active")
		purego.RegisterLibFunc(&g.toggleSetActive, gtkH, "gtk_toggle_button_set_active")
		purego.RegisterLibFunc(&g.toggleGetActive, gtkH, "gtk_toggle_button_get_active")
		purego.RegisterLibFunc(&g.entryNew, gtkH, "gtk_entry_new")
		purego.RegisterLibFunc(&g.entrySetText, gtkH, "gtk_entry_set_text")
		purego.RegisterLibFunc(&g.entryGetText, gtkH, "gtk_entry_get_text")
		purego.RegisterLibFunc(&g.entrySetPlaceholder, gtkH, "gtk_entry_set_placeholder_text")
		purego.RegisterLibFunc(&g.entrySetVisibility, gtkH, "gtk_entry_set_visibility")
		purego.RegisterLibFunc(&g.textViewNew, gtkH, "gtk_text_view_new")
		purego.RegisterLibFunc(&g.textViewGetBuffer, gtkH, "gtk_text_view_get_buffer")
		purego.RegisterLibFunc(&g.textViewSetWrapMode, gtkH, "gtk_text_view_set_wrap_mode")
		purego.RegisterLibFunc(&g.textBufferSetText, gtkH, "gtk_text_buffer_set_text")
		purego.RegisterLibFunc(&g.textBufferGetText, gtkH, "gtk_text_buffer_get_text")
		purego.RegisterLibFunc(&g.textBufferGetBounds, gtkH, "gtk_text_buffer_get_bounds")
		purego.RegisterLibFunc(&g.comboTextNew, gtkH, "gtk_combo_box_text_new")
		purego.RegisterLibFunc(&g.comboTextAppend, gtkH, "gtk_combo_box_text_append_text")
		purego.RegisterLibFunc(&g.comboTextGetActiveText, gtkH, "gtk_combo_box_text_get_active_text")
		purego.RegisterLibFunc(&g.comboSetActive, gtkH, "gtk_combo_box_set_active")
		purego.RegisterLibFunc(&g.progressBarNew, gtkH, "gtk_progress_bar_new")
		purego.RegisterLibFunc(&g.progressSetFraction, gtkH, "gtk_progress_bar_set_fraction")
		purego.RegisterLibFunc(&g.imageNewFromFile, gtkH, "gtk_image_new_from_file")
		purego.RegisterLibFunc(&g.imageNewFromIconName, gtkH, "gtk_image_new_from_icon_name")
		purego.RegisterLibFunc(&g.menuBarNew, gtkH, "gtk_menu_bar_new")
		purego.RegisterLibFunc(&g.menuNew, gtkH, "gtk_menu_new")
		purego.RegisterLibFunc(&g.menuShellAppend, gtkH, "gtk_menu_shell_append")
		purego.RegisterLibFunc(&g.menuItemNewWithLabel, gtkH, "gtk_menu_item_new_with_label")
		purego.RegisterLibFunc(&g.separatorMenuItemNew, gtkH, "gtk_separator_menu_item_new")
		purego.RegisterLibFunc(&g.menuItemSetSubmenu, gtkH, "gtk_menu_item_set_submenu")
		purego.RegisterLibFunc(&g.clipboardGet, gtkH, "gtk_clipboard_get")
		purego.RegisterLibFunc(&g.clipboardSetText, gtkH, "gtk_clipboard_set_text")
		purego.RegisterLibFunc(&g.clipboardWaitForText, gtkH, "gtk_clipboard_wait_for_text")
		purego.RegisterLibFunc(&g.cssProviderNew, gtkH, "gtk_css_provider_new")
		purego.RegisterLibFunc(&g.cssLoadFromData, gtkH, "gtk_css_provider_load_from_data")
		purego.RegisterLibFunc(&g.styleAddProvider, gtkH, "gtk_style_context_add_provider")
		purego.RegisterLibFunc(&g.msgDialogNew, gtkH, "gtk_message_dialog_new")
		purego.RegisterLibFunc(&g.dialogRun, gtkH, "gtk_dialog_run")
		purego.RegisterLibFunc(&g.fileChooserNew, gtkH, "gtk_file_chooser_dialog_new")
		purego.RegisterLibFunc(&g.fileChooserGetFilename, gtkH, "gtk_file_chooser_get_filename")
		purego.RegisterLibFunc(&g.fileChooserSetCurrName, gtkH, "gtk_file_chooser_set_current_name")
	})
	return g.loadErr
}

type gtkWidgetRef struct {
	widget uintptr
	buf    uintptr
	node   *Node
	events map[string]string
}

type gtkSubWindow struct {
	handle *Window
	win    uintptr
	fixed  uintptr
	width  float64
	height float64
	tpl    string
	data   any
	refs   []uintptr
}

type gtkHost struct {
	host     hostController
	cfg      windowConfig
	mainWin  uintptr
	vbox     uintptr
	fixed    uintptr
	dark     bool
	width    float64
	height   float64
	inAction bool

	nextRef     uintptr
	refs        map[uintptr]*gtkWidgetRef
	mainRefs    []uintptr
	menuActions map[uintptr]func()
	subWins     []*gtkSubWindow
	winRefs     map[uintptr]*gtkSubWindow

	cbQuit      uintptr
	cbSubClose  uintptr
	cbClick     uintptr
	cbChange    uintptr
	cbSubmit    uintptr
	cbToggle    uintptr
	cbBufChange uintptr
	cbMenu      uintptr
	cbWake      uintptr
}

var activeGtkHost *gtkHost

func (gtkDriver) run(host hostController) error {
	runtime.LockOSThread()
	if err := gtk.ensureLoaded(); err != nil {
		return err
	}
	var argc int32
	if gtk.initCheck(&argc, nil) == 0 {
		return fmt.Errorf("gtk_init_check failed: no display available (use xvfb-run or -tags tailnative_web)")
	}

	cfg := host.windowConfig()
	h := &gtkHost{
		host:        host,
		cfg:         cfg,
		dark:        detectGtkDark(cfg.darkMode),
		width:       cfg.width,
		height:      cfg.height,
		nextRef:     1,
		refs:        map[uintptr]*gtkWidgetRef{},
		menuActions: map[uintptr]func(){},
		winRefs:     map[uintptr]*gtkSubWindow{},
	}
	activeGtkHost = h
	defer func() { activeGtkHost = nil }()
	h.initCallbacks()

	h.mainWin = gtk.windowNew(gtkWindowTopLevel)
	gtk.windowSetTitle(h.mainWin, cfg.title)
	gtk.windowSetDefaultSize(h.mainWin, int32(cfg.width), int32(cfg.height))
	gtk.signalConnectData(h.mainWin, "destroy", h.cbQuit, 0, 0, 0)

	h.vbox = gtk.boxNew(gtkOrientationVert, 0)
	if len(cfg.menus) > 0 {
		mb := h.buildMenuBar(cfg.menus)
		gtk.boxPackStart(h.vbox, mb, 0, 0, 0)
	}
	h.fixed = gtk.fixedNew()
	gtk.boxPackStart(h.vbox, h.fixed, 1, 1, 0)
	gtk.containerAdd(h.mainWin, h.vbox)
	if cfg.minWidth > 0 || cfg.minHeight > 0 {
		gtk.widgetSetSizeRequest(h.mainWin, int32(cfg.minWidth), int32(cfg.minHeight))
	}

	host.attachCallbacks(hostCallbacks{
		wake:     h.wake,
		pick:     func(title string, dir bool) string { return h.pickFile(title, dir) },
		save:     h.saveFile,
		mbTitle:  func(string) {},
		winTitle: func(title string) { gtk.windowSetTitle(h.mainWin, title) },
		resize: func(w, ht float64) {
			h.width, h.height = w, ht
			gtk.windowResize(h.mainWin, int32(w), int32(ht))
			_ = h.rerender()
		},
		copyText: h.copyText,
		paste:    h.pasteText,
		alert:    h.showAlert,
		confirm:  h.showConfirm,
		openWin:  h.openSubWindow,
		closeWin: h.closeSubWindow,
		subTitle: h.setSubWindowTitle,
		quit:     func() { gtk.idleAdd(h.cbQuit, 0) },
	})

	if err := h.rerender(); err != nil {
		return err
	}
	for _, spec := range host.takePendingWins() {
		h.openSubWindow(spec)
	}
	gtk.widgetShowAll(h.mainWin)

	if wp := host.watchFilePath(); wp != "" && !cfg.bench && cfg.shotPath == "" {
		stop := make(chan struct{})
		defer close(stop)
		go watchFile(wp, defaultWatchInterval, stop, host.queueReload)
	}

	if cfg.bench {
		fmt.Printf("READY pid=%d\n", os.Getpid())
		os.Stdout.Sync()
		go func() {
			sc := bufio.NewScanner(os.Stdin)
			for sc.Scan() {
				if strings.TrimSpace(sc.Text()) == "quit" {
					break
				}
			}
			gtk.idleAdd(h.cbQuit, 0)
		}()
	}

	gtk.main()
	return nil
}

func detectGtkDark(mode string) bool {
	switch mode {
	case "dark":
		return true
	case "light":
		return false
	}
	if env := strings.ToLower(os.Getenv("GTK_THEME")); strings.Contains(env, "dark") {
		return true
	}
	return false
}

func (h *gtkHost) initCallbacks() {
	h.cbQuit = purego.NewCallback(func(widget, data uintptr) {
		gtk.mainQuit()
	})
	h.cbWake = purego.NewCallback(func(data uintptr) int32 {
		if activeGtkHost != nil {
			activeGtkHost.processPending()
		}
		return 0 // G_SOURCE_REMOVE
	})
	h.cbSubClose = purego.NewCallback(func(widget, data uintptr) {
		if activeGtkHost != nil {
			activeGtkHost.detachSubWindow(data)
		}
	})
	h.cbClick = purego.NewCallback(func(widget, data uintptr) {
		if activeGtkHost == nil || activeGtkHost.inAction {
			return
		}
		ref, ok := activeGtkHost.refs[data]
		if !ok {
			return
		}
		if name := ref.events["click"]; name != "" {
			activeGtkHost.inAction = true
			if activeGtkHost.host.emitEvent(name, Event{Name: name, Value: ref.node.Value}) {
				_ = activeGtkHost.rerender()
			}
			activeGtkHost.inAction = false
		}
	})
	h.cbChange = purego.NewCallback(func(widget, data uintptr) {
		if activeGtkHost == nil || activeGtkHost.inAction {
			return
		}
		ref, ok := activeGtkHost.refs[data]
		if !ok {
			return
		}
		name := ref.events["change"]
		if name == "" {
			return
		}
		var val string
		switch ref.node.Tag {
		case "input":
			val = gtk.entryGetText(widget)
		case "select":
			val = gtk.comboTextGetActiveText(widget)
		}
		activeGtkHost.inAction = true
		emitted := activeGtkHost.host.emitEvent(name, Event{Name: name, Value: val})
		if emitted && ref.node.Tag == "select" {
			_ = activeGtkHost.rerender()
		}
		activeGtkHost.inAction = false
	})
	h.cbSubmit = purego.NewCallback(func(widget, data uintptr) {
		if activeGtkHost == nil || activeGtkHost.inAction {
			return
		}
		ref, ok := activeGtkHost.refs[data]
		if !ok {
			return
		}
		if name := ref.events["submit"]; name != "" {
			activeGtkHost.inAction = true
			if activeGtkHost.host.emitEvent(name, Event{Name: name, Value: gtk.entryGetText(widget)}) {
				_ = activeGtkHost.rerender()
			}
			activeGtkHost.inAction = false
		}
	})
	h.cbToggle = purego.NewCallback(func(widget, data uintptr) {
		if activeGtkHost == nil || activeGtkHost.inAction {
			return
		}
		ref, ok := activeGtkHost.refs[data]
		if !ok {
			return
		}
		var checked bool
		if ref.node.Tag == "toggle" {
			checked = gtk.switchGetActive(widget) != 0
		} else {
			checked = gtk.toggleGetActive(widget) != 0
		}
		activeGtkHost.inAction = true
		changed := false
		for _, k := range []string{"toggle", "change"} {
			if name := ref.events[k]; name != "" {
				if activeGtkHost.host.emitEvent(name, Event{Name: name, Checked: checked}) {
					changed = true
				}
			}
		}
		if changed {
			_ = activeGtkHost.rerender()
		}
		activeGtkHost.inAction = false
	})
	h.cbBufChange = purego.NewCallback(func(buf, data uintptr) {
		if activeGtkHost == nil || activeGtkHost.inAction {
			return
		}
		ref, ok := activeGtkHost.refs[data]
		if !ok {
			return
		}
		if name := ref.events["change"]; name != "" {
			// GtkTextIter is 80 bytes on Linux 64-bit; stack-allocate two zeroed iters.
			var startIter, endIter [16]uint64
			gtk.textBufferGetBounds(buf, uintptr(unsafe.Pointer(&startIter)), uintptr(unsafe.Pointer(&endIter)))
			txt := gtk.textBufferGetText(buf, uintptr(unsafe.Pointer(&startIter)), uintptr(unsafe.Pointer(&endIter)), 1)
			activeGtkHost.inAction = true
			activeGtkHost.host.emitEvent(name, Event{Name: name, Value: txt})
			activeGtkHost.inAction = false
		}
	})
	h.cbMenu = purego.NewCallback(func(widget, data uintptr) {
		if activeGtkHost == nil || activeGtkHost.inAction {
			return
		}
		if fn := activeGtkHost.menuActions[data]; fn != nil {
			activeGtkHost.inAction = true
			fn()
			_ = activeGtkHost.rerender()
			activeGtkHost.inAction = false
		}
	})
}

func (h *gtkHost) wake() {
	gtk.idleAdd(h.cbWake, 0)
}

func (h *gtkHost) processPending() {
	dirty := h.host.drainQueue()
	if nextTpl, ok := h.host.takePendingTpl(); ok {
		wp := h.host.watchFilePath()
		if _, err := h.host.tryReloadTemplate(nextTpl, h.dark); err != nil {
			fmt.Fprintf(os.Stderr, "[tailnative] reload error (%s): %v\n", wp, err)
			if dirty {
				_ = h.rerender()
			}
			return
		}
		_ = h.rerender()
		return
	}
	if dirty {
		_ = h.rerender()
	}
}

func (h *gtkHost) allocRef(ref *gtkWidgetRef, owner *[]uintptr) uintptr {
	id := h.nextRef
	h.nextRef++
	h.refs[id] = ref
	if owner != nil {
		*owner = append(*owner, id)
	}
	return id
}

func (h *gtkHost) dropRefs(ids *[]uintptr) {
	for _, id := range *ids {
		delete(h.refs, id)
	}
	*ids = nil
}

func (h *gtkHost) buildMenuBar(menus []Menu) uintptr {
	bar := gtk.menuBarNew()
	for _, m := range menus {
		top := gtk.menuItemNewWithLabel(m.Title)
		sub := gtk.menuNew()
		for _, item := range m.Items {
			if item.Title == "" {
				gtk.menuShellAppend(sub, gtk.separatorMenuItemNew())
				continue
			}
			label := item.Title
			if item.Shortcut != "" {
				label += " (Ctrl+" + strings.ToUpper(item.Shortcut) + ")"
			}
			mi := gtk.menuItemNewWithLabel(label)
			id := h.nextRef
			h.nextRef++
			h.menuActions[id] = item.OnClick
			gtk.signalConnectData(mi, "activate", h.cbMenu, id, 0, 0)
			gtk.menuShellAppend(sub, mi)
		}
		gtk.menuItemSetSubmenu(top, sub)
		gtk.menuShellAppend(bar, top)
	}
	return bar
}

func applyGtkCSS(w uintptr, id uintptr, s Style) {
	var rules []string
	if s.Bg.Set {
		rules = append(rules, fmt.Sprintf("background-color:rgba(%d,%d,%d,%.3f)",
			int(s.Bg.R*255+0.5), int(s.Bg.G*255+0.5), int(s.Bg.B*255+0.5), s.Bg.A))
	}
	if s.BorderWidth > 0 {
		bc := s.BorderColor
		if !bc.Set {
			bc = Color{0.886, 0.910, 0.941, 1, true}
		}
		rules = append(rules, fmt.Sprintf("border:%gpx solid rgba(%d,%d,%d,%.3f)",
			s.BorderWidth, int(bc.R*255+0.5), int(bc.G*255+0.5), int(bc.B*255+0.5), bc.A))
	}
	if s.Radius > 0 {
		rules = append(rules, fmt.Sprintf("border-radius:%gpx", s.Radius))
	}
	if s.TextColor.Set {
		rules = append(rules, fmt.Sprintf("color:rgba(%d,%d,%d,%.3f)",
			int(s.TextColor.R*255+0.5), int(s.TextColor.G*255+0.5), int(s.TextColor.B*255+0.5), s.TextColor.A))
	}
	if s.FontSize > 0 {
		rules = append(rules, fmt.Sprintf("font-size:%gpx", s.FontSize))
	}
	if s.FontWeight >= 500 {
		rules = append(rules, fmt.Sprintf("font-weight:%d", s.FontWeight))
	}
	if s.Mono {
		rules = append(rules, "font-family:monospace")
	}
	if len(rules) == 0 {
		return
	}
	name := fmt.Sprintf("tn-w-%d", id)
	gtk.widgetSetName(w, name)
	css := fmt.Sprintf("#%s { %s; }", name, strings.Join(rules, "; "))
	prov := gtk.cssProviderNew()
	gtk.cssLoadFromData(prov, css, int64(len(css)), 0)
	ctx := gtk.widgetGetStyleContext(w)
	gtk.styleAddProvider(ctx, prov, gtkStylePrioApp)
}

func (h *gtkHost) rerender() error {
	root, err := h.host.renderTree(h.dark)
	if err != nil {
		return err
	}
	if root != nil {
		Layout(root, h.width, h.height)
		h.dropRefs(&h.mainRefs)
		if h.fixed != 0 {
			gtk.containerRemove(h.vbox, h.fixed)
			gtk.widgetDestroy(h.fixed)
		}
		h.fixed = gtk.fixedNew()
		h.mountTree(h.fixed, root, &h.mainRefs)
		gtk.boxPackStart(h.vbox, h.fixed, 1, 1, 0)
		gtk.widgetShowAll(h.fixed)
	}
	for _, sw := range h.subWins {
		h.renderSubWindow(sw)
	}
	return nil
}

func (h *gtkHost) mountTree(parent uintptr, n *Node, owner *[]uintptr) {
	if n == nil || n.Style.Hidden {
		return
	}
	ref := &gtkWidgetRef{node: n, events: n.Events}
	rid := h.allocRef(ref, owner)
	var w uintptr

	switch n.Tag {
	case "h1", "h2", "h3", "p", "span", "label":
		w = gtk.labelNew(n.Text)
		switch n.Style.Align {
		case 1:
			gtk.labelSetXAlign(w, 0.5)
			gtk.labelSetJustify(w, gtkJustifyCenter)
		case 2:
			gtk.labelSetXAlign(w, 1.0)
			gtk.labelSetJustify(w, gtkJustifyRight)
		default:
			gtk.labelSetXAlign(w, 0.0)
			gtk.labelSetJustify(w, gtkJustifyLeft)
		}
		if n.Style.Truncate {
			gtk.labelSetEllipsize(w, gtkEllipsizeEnd)
		} else if n.Style.WrapText {
			gtk.labelSetLineWrap(w, 1)
		}
	case "button":
		w = gtk.buttonNewWithLabel(n.Text)
		gtk.signalConnectData(w, "clicked", h.cbClick, rid, 0, 0)
		if n.Disabled {
			gtk.widgetSetSensitive(w, 0)
		}
	case "checkbox":
		w = gtk.checkButtonNewWithLbl(n.Text)
		if n.Checked {
			gtk.toggleSetActive(w, 1)
		}
		gtk.signalConnectData(w, "toggled", h.cbToggle, rid, 0, 0)
		if n.Disabled {
			gtk.widgetSetSensitive(w, 0)
		}
	case "toggle":
		w = gtk.switchNew()
		if n.Checked {
			gtk.switchSetActive(w, 1)
		}
		gtk.signalConnectData(w, "notify::active", h.cbToggle, rid, 0, 0)
		if n.Disabled {
			gtk.widgetSetSensitive(w, 0)
		}
	case "input":
		w = gtk.entryNew()
		if n.Value != "" {
			gtk.entrySetText(w, n.Value)
		}
		if n.Placeholder != "" {
			gtk.entrySetPlaceholder(w, n.Placeholder)
		}
		if n.Type == "password" {
			gtk.entrySetVisibility(w, 0)
		}
		gtk.signalConnectData(w, "changed", h.cbChange, rid, 0, 0)
		gtk.signalConnectData(w, "activate", h.cbSubmit, rid, 0, 0)
	case "textarea":
		sw := gtk.scrolledWindowNew(0, 0)
		gtk.scrolledSetPolicy(sw, gtkPolicyNever, gtkPolicyAuto)
		tv := gtk.textViewNew()
		gtk.textViewSetWrapMode(tv, gtkWrapWordChar)
		buf := gtk.textViewGetBuffer(tv)
		if n.Value != "" {
			gtk.textBufferSetText(buf, n.Value, -1)
		}
		ref.buf = buf
		gtk.signalConnectData(buf, "changed", h.cbBufChange, rid, 0, 0)
		gtk.containerAdd(sw, tv)
		w = sw
	case "select":
		w = gtk.comboTextNew()
		selIdx := -1
		for i, opt := range splitSelectOptions(n.Options) {
			gtk.comboTextAppend(w, opt)
			if opt == n.Value {
				selIdx = i
			}
		}
		if selIdx >= 0 {
			gtk.comboSetActive(w, int32(selIdx))
		}
		gtk.signalConnectData(w, "changed", h.cbChange, rid, 0, 0)
	case "progress":
		w = gtk.progressBarNew()
		gtk.progressSetFraction(w, max(0, min(1, n.Progress/100)))
	case "img":
		if strings.HasPrefix(n.Src, "sf:") {
			w = gtk.imageNewFromIconName("image-x-generic", 1)
		} else {
			w = gtk.imageNewFromFile(n.Src)
		}
	default:
		if n.Style.ScrollY {
			sw := gtk.scrolledWindowNew(0, 0)
			gtk.scrolledSetPolicy(sw, gtkPolicyNever, gtkPolicyAuto)
			inner := gtk.fixedNew()
			for _, c := range n.Children {
				h.mountTree(inner, c, owner)
			}
			gtk.containerAdd(sw, inner)
			w = sw
		} else {
			f := gtk.fixedNew()
			for _, c := range n.Children {
				h.mountTree(f, c, owner)
			}
			w = f
		}
	}

	if w != 0 {
		ref.widget = w
		gtk.widgetSetSizeRequest(w, int32(max(1, n.W)), int32(max(1, n.H)))
		applyGtkCSS(w, rid, n.Style)
		if n.Style.HasOpacity {
			gtk.widgetSetOpacity(w, n.Style.Opacity)
		}
		gtk.fixedPut(parent, w, int32(n.X), int32(n.Y))
	}
}

func (h *gtkHost) copyText(text string) {
	atom := gtk.atomIntern("CLIPBOARD", 0)
	cb := gtk.clipboardGet(atom)
	if cb != 0 {
		gtk.clipboardSetText(cb, text, -1)
	}
}

func (h *gtkHost) pasteText() string {
	atom := gtk.atomIntern("CLIPBOARD", 0)
	cb := gtk.clipboardGet(atom)
	if cb == 0 {
		return ""
	}
	return gtk.clipboardWaitForText(cb)
}

func (h *gtkHost) showAlert(title, msg string) {
	dlg := gtk.msgDialogNew(h.mainWin, 0, gtkMessageInfo, gtkButtonsOK, "%s", title+": "+msg)
	gtk.dialogRun(dlg)
	gtk.widgetDestroy(dlg)
}

func (h *gtkHost) showConfirm(title, msg string) bool {
	dlg := gtk.msgDialogNew(h.mainWin, 0, gtkMessageQuestion, gtkButtonsOKCancel, "%s", title+": "+msg)
	resp := gtk.dialogRun(dlg)
	gtk.widgetDestroy(dlg)
	return resp == gtkResponseOK
}

func (h *gtkHost) pickFile(title string, dir bool) string {
	action := gtkFileActionOpen
	if dir {
		action = gtkFileActionFolder
	}
	dlg := gtk.fileChooserNew(title, h.mainWin, action, "Cancel", -6, "Open", gtkResponseAccept, 0)
	resp := gtk.dialogRun(dlg)
	var out string
	if resp == gtkResponseAccept {
		out = gtk.fileChooserGetFilename(dlg)
	}
	gtk.widgetDestroy(dlg)
	return out
}

func (h *gtkHost) saveFile(title, defaultName string) string {
	dlg := gtk.fileChooserNew(title, h.mainWin, gtkFileActionSave, "Cancel", -6, "Save", gtkResponseAccept, 0)
	if defaultName != "" {
		gtk.fileChooserSetCurrName(dlg, defaultName)
	}
	resp := gtk.dialogRun(dlg)
	var out string
	if resp == gtkResponseAccept {
		out = gtk.fileChooserGetFilename(dlg)
	}
	gtk.widgetDestroy(dlg)
	return out
}

func (h *gtkHost) openSubWindow(spec *subWindowSpec) {
	if spec == nil || spec.width <= 0 || spec.height <= 0 {
		return
	}
	win := gtk.windowNew(gtkWindowTopLevel)
	gtk.windowSetTitle(win, spec.title)
	gtk.windowSetDefaultSize(win, int32(spec.width), int32(spec.height))
	fixed := gtk.fixedNew()
	gtk.containerAdd(win, fixed)
	sw := &gtkSubWindow{handle: spec.handle, win: win, fixed: fixed, width: spec.width, height: spec.height, tpl: spec.tpl, data: spec.data}
	id := h.nextRef
	h.nextRef++
	h.winRefs[id] = sw
	h.subWins = append(h.subWins, sw)
	gtk.signalConnectData(win, "destroy", h.cbSubClose, id, 0, 0)
	h.renderSubWindow(sw)
	gtk.widgetShowAll(win)
}

func (h *gtkHost) renderSubWindow(sw *gtkSubWindow) {
	rendered, err := renderTemplate(sw.tpl, sw.data)
	if err != nil {
		return
	}
	root, err := ParseHTML(rendered, h.dark)
	if err != nil || root == nil {
		return
	}
	Layout(root, sw.width, sw.height)
	h.dropRefs(&sw.refs)
	if sw.fixed != 0 {
		gtk.containerRemove(sw.win, sw.fixed)
		gtk.widgetDestroy(sw.fixed)
	}
	sw.fixed = gtk.fixedNew()
	h.mountTree(sw.fixed, root, &sw.refs)
	gtk.containerAdd(sw.win, sw.fixed)
	gtk.widgetShowAll(sw.fixed)
}

func (h *gtkHost) closeSubWindow(handle *Window) {
	for _, sw := range h.subWins {
		if sw.handle == handle && sw.win != 0 {
			gtk.widgetDestroy(sw.win)
			return
		}
	}
}

func (h *gtkHost) setSubWindowTitle(handle *Window, title string) {
	for _, sw := range h.subWins {
		if sw.handle == handle && sw.win != 0 {
			gtk.windowSetTitle(sw.win, title)
			return
		}
	}
}

func (h *gtkHost) detachSubWindow(id uintptr) {
	sw, ok := h.winRefs[id]
	if !ok {
		return
	}
	delete(h.winRefs, id)
	h.dropRefs(&sw.refs)
	for i, cur := range h.subWins {
		if cur == sw {
			h.subWins = append(h.subWins[:i], h.subWins[i+1:]...)
			break
		}
	}
}
