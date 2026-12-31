//go:build linux && !android && !tailnative_web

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
	"unsafe"

	"github.com/akapril/tailnative/canvas"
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
	gtkDestDefaultAll     int32 = 7
	gdkActionCopy         int32 = 2
	gdkKeyPressMask       int32 = 1 << 10
	gdkShiftMask          uint32 = 1 << 0
	gdkControlMask        uint32 = 1 << 2
	gdkMod1Mask           uint32 = 1 << 3
)

// GTK3 supplies a Cairo context for each draw signal. Resolve its native
// drawing functions through the already-loaded GTK dependency tree.
type gtkCairo struct {
	save, restore, stroke, fill, newPath func(cr uintptr)
	translate, scale, moveTo, lineTo     func(cr uintptr, x, y float64)
	source                               func(cr uintptr, r, g, b float64)
	width                                func(cr uintptr, width float64)
	rectangle                            func(cr uintptr, x, y, w, h float64)
	arc                                  func(cr uintptr, x, y, r, start, end float64)
}

func (c *gtkCairo) load(lib uintptr) {
	purego.RegisterLibFunc(&c.save, lib, "cairo_save")
	purego.RegisterLibFunc(&c.restore, lib, "cairo_restore")
	purego.RegisterLibFunc(&c.stroke, lib, "cairo_stroke")
	purego.RegisterLibFunc(&c.fill, lib, "cairo_fill")
	purego.RegisterLibFunc(&c.newPath, lib, "cairo_new_path")
	purego.RegisterLibFunc(&c.translate, lib, "cairo_translate")
	purego.RegisterLibFunc(&c.scale, lib, "cairo_scale")
	purego.RegisterLibFunc(&c.moveTo, lib, "cairo_move_to")
	purego.RegisterLibFunc(&c.lineTo, lib, "cairo_line_to")
	purego.RegisterLibFunc(&c.source, lib, "cairo_set_source_rgb")
	purego.RegisterLibFunc(&c.width, lib, "cairo_set_line_width")
	purego.RegisterLibFunc(&c.rectangle, lib, "cairo_rectangle")
	purego.RegisterLibFunc(&c.arc, lib, "cairo_arc")
}

func gtkCanvas(value string) *canvas.Scene {
	scene, err := canvas.Decode(value)
	if err != nil {
		return nil
	}
	return &scene
}

func (c *gtkCairo) draw(cr uintptr, scene *canvas.Scene, w, h float64) {
	scale, ox, oy := scene.Fit(w, h)
	if scale <= 0 || len(scene.Ops) == 0 {
		return
	}
	c.save(cr)
	c.newPath(cr)
	c.translate(cr, ox, oy)
	c.scale(cr, scale, scale)
	for _, op := range scene.Ops {
		c.source(cr, float64(op.RGB>>16)/255, float64(op.RGB>>8&255)/255, float64(op.RGB&255)/255)
		x, y, a, b := float64(op.X), float64(op.Y), float64(op.A), float64(op.B)
		switch op.Kind {
		case 'L':
			c.width(cr, float64(op.Width))
			c.moveTo(cr, x, y)
			c.lineTo(cr, a, b)
			c.stroke(cr)
		case 'R':
			c.rectangle(cr, x, y, a, b)
			c.fill(cr)
		case 'E':
			c.save(cr)
			c.translate(cr, x+a/2, y+b/2)
			c.scale(cr, a/2, b/2)
			c.arc(cr, 0, 0, 1, 0, 2*math.Pi)
			c.restore(cr)
			c.fill(cr)
		}
	}
	c.restore(cr)
}

type gtkLib struct {
	initOnce sync.Once
	cairo    gtkCairo
	loadErr  error

	// GLib
	idleAdd      func(fn uintptr, data uintptr) uint32
	timeoutAdd   func(interval uint32, fn, data uintptr) uint32
	sourceRemove func(id uint32) int32
	free         func(ptr *byte)
	strFreeV     func(strArray **byte)

	// GObject
	signalConnectData func(inst uintptr, signal string, handler, data, destroy uintptr, flags uint32) uint64
	signalDisconnect  func(inst uintptr, handler uint64)
	objectGetDPI      func(uintptr, string, *int32, uintptr)
	objectGetTheme    func(obj uintptr, key string, name **byte, key2 string, preferDark *int32, end uintptr)
	objectUnref       func(obj uintptr)

	// GDK
	atomIntern     func(name string, onlyIfExists int32) uintptr
	keyvalName     func(keyval uint32) string
	eventGetButton func(event *gdkEvent, button *uint32) int32
	windowRaise    func(window uintptr)

	windowGetOrigin    func(win uintptr, x, y *int32) int32
	eventGetRootCoords func(event *gdkEvent, x, y *float64) int32
	eventGetState      func(event *gdkEvent, state *uint32) int32
	cursorForDisplay   func(display uintptr, kind int32) uintptr
	windowSetCursor    func(window, cursor uintptr)

	// GTK
	initCheck              func(argc *int32, argv ***byte) int32
	main                   func()
	mainQuit               func()
	windowNew              func(typ int32) uintptr
	windowSetTitle         func(win uintptr, title string)
	windowSetDefaultSize   func(win uintptr, w, h int32)
	windowResize           func(win uintptr, w, h int32)
	windowGetFocus         func(win uintptr) uintptr
	windowIsActive         func(win uintptr) int32
	settingsGetDefault     func() uintptr
	widgetSetSizeRequest   func(w uintptr, width, height int32)
	widgetSetSensitive     func(w uintptr, sens int32)
	widgetSetOpacity       func(w uintptr, opacity float64)
	widgetSetName          func(w uintptr, name string)
	widgetGrabFocus        func(w uintptr)
	drawingAreaNew         func() uintptr
	widgetQueueDraw        func(w uintptr)
	widgetAddEvents        func(w uintptr, events int32)
	widgetGetWindow        func(w uintptr) uintptr
	widgetShowAll          func(w uintptr)
	widgetDestroy          func(w uintptr)
	widgetGetStyleContext  func(w uintptr) uintptr
	widgetGetAllocation    func(w uintptr, alloc *gtkAllocation)
	renderBackground       func(ctx, cr uintptr, x, y, w, h float64)
	renderFrame            func(ctx, cr uintptr, x, y, w, h float64)
	containerAdd           func(c, w uintptr)
	boxNew                 func(orient int32, spacing int32) uintptr
	boxPackStart           func(box, child uintptr, expand, fill int32, pad uint32)
	eventBoxNew            func() uintptr
	eventBoxSetAboveChild  func(w uintptr, above int32)
	widgetGetDisplay       func(w uintptr) uintptr
	fixedNew               func() uintptr
	fixedPut               func(fixed, widget uintptr, x, y int32)
	fixedMove              func(fixed, widget uintptr, x, y int32)
	widgetGetParent        func(w uintptr) uintptr
	scrolledWindowNew      func(hadj, vadj uintptr) uintptr
	scrolledSetPolicy      func(sw uintptr, hpol, vpol int32)
	scrolledVAdjustment    func(sw uintptr) uintptr
	adjustmentSet          func(uintptr, float64)
	adjustmentSetUpper     func(uintptr, float64)
	adjustmentValue        func(adj uintptr) float64
	labelNew               func(text string) uintptr
	labelSetXAlign         func(lbl uintptr, xalign float32)
	labelSetJustify        func(lbl uintptr, j int32)
	labelSetLineWrap       func(lbl uintptr, wrap int32)
	labelSetText           func(lbl uintptr, text string)
	labelSetEllipsize      func(lbl uintptr, mode int32)
	buttonNewWithLabel     func(label string) uintptr
	buttonSetLabel         func(btn uintptr, label string)
	checkButtonNewWithLbl  func(label string) uintptr
	switchNew              func() uintptr
	switchSetActive        func(sw uintptr, active int32)
	switchGetActive        func(sw uintptr) int32
	toggleSetActive        func(tb uintptr, active int32)
	toggleGetActive        func(tb uintptr) int32
	entryNew               func() uintptr
	entrySetWidthChars     func(e uintptr, chars int32)
	entrySetText           func(e uintptr, text string)
	entryGetText           func(e uintptr) string
	entryFilterKey         func(e uintptr, event *gdkEventKey) int32
	entrySetPlaceholder    func(e uintptr, text string)
	entrySetVisibility     func(e uintptr, vis int32)
	editableGetPos         func(e uintptr) int32
	editableSetPos         func(e uintptr, pos int32)
	textViewNew            func() uintptr
	textViewGetBuffer      func(tv uintptr) uintptr
	textViewSetWrapMode    func(tv uintptr, mode int32)
	textBufferSetText      func(buf uintptr, text string, length int32)
	textBufferGetText      func(buf uintptr, start, end *gtkTextIter, hidden int32) *byte
	textBufferGetBounds    func(buf uintptr, start, end *gtkTextIter)
	textBufferGetInsert    func(buf uintptr) uintptr
	textBufferGetIterMark  func(buf, iter, mark uintptr)
	textBufferGetIterOff   func(buf, iter uintptr, offset int32)
	textBufferPlaceCursor  func(buf, iter uintptr)
	textIterGetOffset      func(iter uintptr) int32
	comboTextNew           func() uintptr
	comboTextAppend        func(c uintptr, text string)
	comboTextRemoveAll     func(c uintptr)
	comboTextGetActiveText func(c uintptr) *byte
	comboSetActive         func(c uintptr, idx int32)
	progressBarNew         func() uintptr
	progressSetFraction    func(p uintptr, frac float64)
	imageNewFromFile       func(path string) uintptr
	imageSetFromFile       func(img uintptr, path string)
	imageNewFromIconName   func(name string, size int32) uintptr
	menuBarNew             func() uintptr
	menuNew                func() uintptr
	menuShellAppend        func(shell, child uintptr)
	menuItemNewWithLabel   func(label string) uintptr
	separatorMenuItemNew   func() uintptr
	menuItemSetSubmenu     func(item, sub uintptr)
	clipboardGet           func(sel uintptr) uintptr
	clipboardSetText       func(cb uintptr, text string, length int32)
	clipboardWaitForText   func(cb uintptr) *byte
	cssProviderNew         func() uintptr
	cssLoadFromData        func(p uintptr, data string, length int64, errPtr uintptr) int32
	styleAddProvider       func(ctx, prov uintptr, prio uint32)
	msgDialogNew           func(parent uintptr, flags uint32, msgType, btns int32, format, arg string) uintptr
	dialogRun              func(dlg uintptr) int32
	fileChooserNew         func(title string, parent uintptr, action int32, cancelText string, cancelResp int32, okText string, okResp int32, end uintptr) uintptr
	fileChooserGetFilename func(fc uintptr) *byte
	fileChooserSetCurrName func(fc uintptr, name string)
	dragDestSet            func(w uintptr, flags int32, targets uintptr, nTargets int32, actions int32)
	selectionDataGetURIs   func(data uintptr) **byte
	createPangoLayout      func(widget uintptr, text string) uintptr
	pangoSetFontDesc       func(layout, desc uintptr)
	pangoSetWidth          func(layout uintptr, width int32)
	pangoGetPixelSize      func(layout uintptr, w, h *int32)
	pangoFontDescFromStr   func(str string) uintptr
	pangoFontDescFree      func(desc uintptr)
	hasPango               bool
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
		purego.RegisterLibFunc(&g.timeoutAdd, glibH, "g_timeout_add")
		purego.RegisterLibFunc(&g.sourceRemove, glibH, "g_source_remove")
		purego.RegisterLibFunc(&g.free, glibH, "g_free")
		purego.RegisterLibFunc(&g.strFreeV, glibH, "g_strfreev")
		purego.RegisterLibFunc(&g.signalConnectData, gobjH, "g_signal_connect_data")
		purego.RegisterLibFunc(&g.signalDisconnect, gobjH, "g_signal_handler_disconnect")
		purego.RegisterLibFunc(&g.objectGetDPI, gobjH, "g_object_get")
		purego.RegisterLibFunc(&g.objectGetTheme, gobjH, "g_object_get")
		purego.RegisterLibFunc(&g.objectUnref, gobjH, "g_object_unref")
		purego.RegisterLibFunc(&g.atomIntern, gdkH, "gdk_atom_intern")
		purego.RegisterLibFunc(&g.keyvalName, gdkH, "gdk_keyval_name")
		purego.RegisterLibFunc(&g.eventGetButton, gdkH, "gdk_event_get_button")
		purego.RegisterLibFunc(&g.windowRaise, gdkH, "gdk_window_raise")
		purego.RegisterLibFunc(&g.windowGetOrigin, gdkH, "gdk_window_get_origin")
		purego.RegisterLibFunc(&g.eventGetRootCoords, gdkH, "gdk_event_get_root_coords")
		purego.RegisterLibFunc(&g.eventGetState, gdkH, "gdk_event_get_state")
		purego.RegisterLibFunc(&g.cursorForDisplay, gdkH, "gdk_cursor_new_for_display")
		purego.RegisterLibFunc(&g.windowSetCursor, gdkH, "gdk_window_set_cursor")

		purego.RegisterLibFunc(&g.initCheck, gtkH, "gtk_init_check")
		purego.RegisterLibFunc(&g.main, gtkH, "gtk_main")
		purego.RegisterLibFunc(&g.mainQuit, gtkH, "gtk_main_quit")
		purego.RegisterLibFunc(&g.windowNew, gtkH, "gtk_window_new")
		purego.RegisterLibFunc(&g.windowIsActive, gtkH, "gtk_window_is_active")
		purego.RegisterLibFunc(&g.settingsGetDefault, gtkH, "gtk_settings_get_default")
		purego.RegisterLibFunc(&g.windowSetTitle, gtkH, "gtk_window_set_title")
		purego.RegisterLibFunc(&g.windowSetDefaultSize, gtkH, "gtk_window_set_default_size")
		purego.RegisterLibFunc(&g.windowResize, gtkH, "gtk_window_resize")
		purego.RegisterLibFunc(&g.windowGetFocus, gtkH, "gtk_window_get_focus")
		purego.RegisterLibFunc(&g.widgetSetSizeRequest, gtkH, "gtk_widget_set_size_request")
		purego.RegisterLibFunc(&g.widgetSetSensitive, gtkH, "gtk_widget_set_sensitive")
		purego.RegisterLibFunc(&g.widgetSetOpacity, gtkH, "gtk_widget_set_opacity")
		purego.RegisterLibFunc(&g.widgetSetName, gtkH, "gtk_widget_set_name")
		purego.RegisterLibFunc(&g.widgetGrabFocus, gtkH, "gtk_widget_grab_focus")
		purego.RegisterLibFunc(&g.drawingAreaNew, gtkH, "gtk_drawing_area_new")
		purego.RegisterLibFunc(&g.widgetQueueDraw, gtkH, "gtk_widget_queue_draw")
		g.cairo.load(gtkH)
		purego.RegisterLibFunc(&g.widgetAddEvents, gtkH, "gtk_widget_add_events")
		purego.RegisterLibFunc(&g.widgetGetWindow, gtkH, "gtk_widget_get_window")
		purego.RegisterLibFunc(&g.widgetShowAll, gtkH, "gtk_widget_show_all")
		purego.RegisterLibFunc(&g.widgetDestroy, gtkH, "gtk_widget_destroy")
		purego.RegisterLibFunc(&g.widgetGetStyleContext, gtkH, "gtk_widget_get_style_context")
		purego.RegisterLibFunc(&g.widgetGetAllocation, gtkH, "gtk_widget_get_allocation")
		purego.RegisterLibFunc(&g.renderBackground, gtkH, "gtk_render_background")
		purego.RegisterLibFunc(&g.renderFrame, gtkH, "gtk_render_frame")
		purego.RegisterLibFunc(&g.containerAdd, gtkH, "gtk_container_add")
		purego.RegisterLibFunc(&g.boxNew, gtkH, "gtk_box_new")
		purego.RegisterLibFunc(&g.boxPackStart, gtkH, "gtk_box_pack_start")
		purego.RegisterLibFunc(&g.eventBoxNew, gtkH, "gtk_event_box_new")
		purego.RegisterLibFunc(&g.eventBoxSetAboveChild, gtkH, "gtk_event_box_set_above_child")
		purego.RegisterLibFunc(&g.widgetGetDisplay, gtkH, "gtk_widget_get_display")
		purego.RegisterLibFunc(&g.fixedNew, gtkH, "gtk_fixed_new")
		purego.RegisterLibFunc(&g.fixedPut, gtkH, "gtk_fixed_put")
		purego.RegisterLibFunc(&g.fixedMove, gtkH, "gtk_fixed_move")
		purego.RegisterLibFunc(&g.widgetGetParent, gtkH, "gtk_widget_get_parent")
		purego.RegisterLibFunc(&g.scrolledWindowNew, gtkH, "gtk_scrolled_window_new")
		purego.RegisterLibFunc(&g.scrolledSetPolicy, gtkH, "gtk_scrolled_window_set_policy")
		purego.RegisterLibFunc(&g.scrolledVAdjustment, gtkH, "gtk_scrolled_window_get_vadjustment")
		purego.RegisterLibFunc(&g.adjustmentSet, gtkH, "gtk_adjustment_set_value")
		purego.RegisterLibFunc(&g.adjustmentSetUpper, gtkH, "gtk_adjustment_set_upper")
		purego.RegisterLibFunc(&g.adjustmentValue, gtkH, "gtk_adjustment_get_value")
		purego.RegisterLibFunc(&g.labelNew, gtkH, "gtk_label_new")
		purego.RegisterLibFunc(&g.labelSetText, gtkH, "gtk_label_set_text")
		purego.RegisterLibFunc(&g.labelSetXAlign, gtkH, "gtk_label_set_xalign")
		purego.RegisterLibFunc(&g.labelSetJustify, gtkH, "gtk_label_set_justify")
		purego.RegisterLibFunc(&g.labelSetLineWrap, gtkH, "gtk_label_set_line_wrap")
		purego.RegisterLibFunc(&g.labelSetEllipsize, gtkH, "gtk_label_set_ellipsize")
		purego.RegisterLibFunc(&g.buttonNewWithLabel, gtkH, "gtk_button_new_with_label")
		purego.RegisterLibFunc(&g.buttonSetLabel, gtkH, "gtk_button_set_label")
		purego.RegisterLibFunc(&g.checkButtonNewWithLbl, gtkH, "gtk_check_button_new_with_label")
		purego.RegisterLibFunc(&g.switchNew, gtkH, "gtk_switch_new")
		purego.RegisterLibFunc(&g.switchSetActive, gtkH, "gtk_switch_set_active")
		purego.RegisterLibFunc(&g.switchGetActive, gtkH, "gtk_switch_get_active")
		purego.RegisterLibFunc(&g.toggleSetActive, gtkH, "gtk_toggle_button_set_active")
		purego.RegisterLibFunc(&g.toggleGetActive, gtkH, "gtk_toggle_button_get_active")
		purego.RegisterLibFunc(&g.entryNew, gtkH, "gtk_entry_new")
		purego.RegisterLibFunc(&g.entrySetWidthChars, gtkH, "gtk_entry_set_width_chars")
		purego.RegisterLibFunc(&g.entrySetText, gtkH, "gtk_entry_set_text")
		purego.RegisterLibFunc(&g.entryGetText, gtkH, "gtk_entry_get_text")
		purego.RegisterLibFunc(&g.entryFilterKey, gtkH, "gtk_entry_im_context_filter_keypress")
		purego.RegisterLibFunc(&g.entrySetPlaceholder, gtkH, "gtk_entry_set_placeholder_text")
		purego.RegisterLibFunc(&g.entrySetVisibility, gtkH, "gtk_entry_set_visibility")
		purego.RegisterLibFunc(&g.editableGetPos, gtkH, "gtk_editable_get_position")
		purego.RegisterLibFunc(&g.editableSetPos, gtkH, "gtk_editable_set_position")
		purego.RegisterLibFunc(&g.textViewNew, gtkH, "gtk_text_view_new")
		purego.RegisterLibFunc(&g.textViewGetBuffer, gtkH, "gtk_text_view_get_buffer")
		purego.RegisterLibFunc(&g.textViewSetWrapMode, gtkH, "gtk_text_view_set_wrap_mode")
		purego.RegisterLibFunc(&g.textBufferSetText, gtkH, "gtk_text_buffer_set_text")
		purego.RegisterLibFunc(&g.textBufferGetText, gtkH, "gtk_text_buffer_get_text")
		purego.RegisterLibFunc(&g.textBufferGetBounds, gtkH, "gtk_text_buffer_get_bounds")
		purego.RegisterLibFunc(&g.textBufferGetInsert, gtkH, "gtk_text_buffer_get_insert")
		purego.RegisterLibFunc(&g.textBufferGetIterMark, gtkH, "gtk_text_buffer_get_iter_at_mark")
		purego.RegisterLibFunc(&g.textBufferGetIterOff, gtkH, "gtk_text_buffer_get_iter_at_offset")
		purego.RegisterLibFunc(&g.textBufferPlaceCursor, gtkH, "gtk_text_buffer_place_cursor")
		purego.RegisterLibFunc(&g.textIterGetOffset, gtkH, "gtk_text_iter_get_offset")
		purego.RegisterLibFunc(&g.comboTextNew, gtkH, "gtk_combo_box_text_new")
		purego.RegisterLibFunc(&g.comboTextAppend, gtkH, "gtk_combo_box_text_append_text")
		purego.RegisterLibFunc(&g.comboTextRemoveAll, gtkH, "gtk_combo_box_text_remove_all")
		purego.RegisterLibFunc(&g.comboTextGetActiveText, gtkH, "gtk_combo_box_text_get_active_text")
		purego.RegisterLibFunc(&g.comboSetActive, gtkH, "gtk_combo_box_set_active")
		purego.RegisterLibFunc(&g.progressBarNew, gtkH, "gtk_progress_bar_new")
		purego.RegisterLibFunc(&g.progressSetFraction, gtkH, "gtk_progress_bar_set_fraction")
		purego.RegisterLibFunc(&g.imageNewFromFile, gtkH, "gtk_image_new_from_file")
		purego.RegisterLibFunc(&g.imageSetFromFile, gtkH, "gtk_image_set_from_file")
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
		purego.RegisterLibFunc(&g.dragDestSet, gtkH, "gtk_drag_dest_set")
		purego.RegisterLibFunc(&g.selectionDataGetURIs, gtkH, "gtk_selection_data_get_uris")
		purego.RegisterLibFunc(&g.createPangoLayout, gtkH, "gtk_widget_create_pango_layout")
		if pangoH, err := purego.Dlopen("libpango-1.0.so.0", purego.RTLD_LAZY); err == nil {
			purego.RegisterLibFunc(&g.pangoSetFontDesc, pangoH, "pango_layout_set_font_description")
			purego.RegisterLibFunc(&g.pangoSetWidth, pangoH, "pango_layout_set_width")
			purego.RegisterLibFunc(&g.pangoGetPixelSize, pangoH, "pango_layout_get_pixel_size")
			purego.RegisterLibFunc(&g.pangoFontDescFromStr, pangoH, "pango_font_description_from_string")
			purego.RegisterLibFunc(&g.pangoFontDescFree, pangoH, "pango_font_description_free")
			g.hasPango = true
		}
	})
	return g.loadErr
}

type gtkTargetEntry struct {
	target *byte
	flags  uint32
	info   uint32
}

type gtkAllocation struct {
	x, y, width, height int32
}

// All GTK 3 GdkEvent union members have this prefix.
type gdkEvent struct {
	typ int32
}

type gdkEventKey struct {
	typ       int32
	_         int32
	window    uintptr
	sendEvent int8
	_         [3]byte
	time      uint32
	state     uint32
	keyval    uint32
}

type gtkWidgetRef struct {
	scene     *canvas.Scene
	rid       uintptr
	css       uintptr
	drawFixed bool
	hasPress  bool
	hasKeys   bool
	scrollAdj uintptr
	scrollJob bool
	scrollTop int
	nodeID    uint32
	widget    uintptr
	container uintptr
	label     uintptr
	focusable uintptr
	buf       uintptr
	editOrd   int
	node      *Node
	events    map[string]string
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
	host           hostController
	life           hostLifecycle
	cfg            windowConfig
	mainWin        uintptr
	dialog         uintptr
	winCSS         uintptr
	winBg          Color
	lifeJob        uint32
	fontScale      float64
	metricsPending bool
	vbox           uintptr
	fixed          uintptr
	dark           bool
	width          float64
	height         float64
	inAction       bool

	nextRef     uintptr
	editSeq     int
	cmdFocus    uintptr
	rec         Reconciler
	lists       scrollWindows
	byNodeID    map[uint32]*gtkWidgetRef
	refs        map[uintptr]*gtkWidgetRef
	mainRefs    []uintptr
	menuActions map[uintptr]func()
	subWins     []*gtkSubWindow
	winRefs     map[uintptr]*gtkSubWindow

	cbQuit      uintptr
	cbLife      uintptr
	cbMetrics   uintptr
	cbSyncLife  uintptr
	cbSubClose  uintptr
	cbClick     uintptr
	cbPress     uintptr
	cbChange    uintptr
	cbSubmit    uintptr
	cbToggle    uintptr
	cbSwitch    uintptr
	cbBufChange uintptr
	cbMenu      uintptr
	cbWake      uintptr
	cbKey       uintptr
	cbDrop      uintptr
	cbResize    uintptr
	cbDraw      uintptr

	cbScroll     uintptr
	cbScrollIdle uintptr
	cbPointer    uintptr
	cbCursor     uintptr
	drag         gtkPointerDrag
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
		byNodeID:    map[uint32]*gtkWidgetRef{},
		refs:        map[uintptr]*gtkWidgetRef{},
		menuActions: map[uintptr]func(){},
		winRefs:     map[uintptr]*gtkSubWindow{},
	}
	activeGtkHost = h
	h.life.setTheme(host, h.dark)
	defer func() {
		if h.lifeJob != 0 {
			gtk.sourceRemove(h.lifeJob)
		}
		SetTextMeasurer(nil)
		activeGtkHost = nil
	}()
	h.initCallbacks()

	h.mainWin = gtk.windowNew(gtkWindowTopLevel)
	h.fontScale = gtkTextScale()
	if gtk.hasPango {
		SetTextMeasurer(gtkTextMeasurer{h: h})
	}
	gtk.windowSetTitle(h.mainWin, cfg.title)
	gtk.windowSetDefaultSize(h.mainWin, int32(cfg.width), int32(cfg.height))
	gtk.signalConnectData(h.mainWin, "destroy", h.cbQuit, 0, 0, 0)
	gtk.signalConnectData(h.mainWin, "notify::is-active", h.cbLife, 0, 0, 0)
	gtk.signalConnectData(h.mainWin, "notify::scale-factor", h.cbMetrics, 0, 0, 0)
	if settings := gtk.settingsGetDefault(); settings != 0 {
		for _, signal := range []string{"notify::gtk-xft-dpi", "notify::gtk-font-name"} {
			id := gtk.signalConnectData(settings, signal, h.cbMetrics, 0, 0, 0)
			defer gtk.signalDisconnect(settings, id)
		}
	}
	if settings := gtk.settingsGetDefault(); settings != 0 && cfg.darkMode == "auto" && os.Getenv("GTK_THEME") == "" {
		// GtkSettings outlives the host and its windows.
		for _, signal := range []string{"notify::gtk-theme-name", "notify::gtk-application-prefer-dark-theme"} {
			id := gtk.signalConnectData(settings, signal, h.cbLife, 0, 0, 0)
			defer gtk.signalDisconnect(settings, id)
		}
	}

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
	if host.hasKeyHandlers() {
		gtk.widgetAddEvents(h.mainWin, gdkKeyPressMask)
		gtk.signalConnectData(h.mainWin, "key-press-event", h.cbKey, 0, 0, 0)
	}
	if host.hasDropHandler() {
		target := []byte("text/uri-list\x00")
		te := gtkTargetEntry{target: &target[0]}
		gtk.dragDestSet(h.mainWin, gtkDestDefaultAll, uintptr(unsafe.Pointer(&te)), 1, gdkActionCopy)
		gtk.signalConnectData(h.mainWin, "drag-data-received", h.cbDrop, 0, 0, 0)
	}
	gtk.signalConnectData(h.fixed, "size-allocate", h.cbResize, 0, 0, 0)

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

type gtkTextMeasurer struct{ h *gtkHost }

func (m gtkTextMeasurer) MeasureText(text string, fontSize float64, weight int, mono bool, maxWidth float64) TextMetrics {
	if text == "" {
		return TextMetrics{Height: fontSize * 1.42}
	}
	if !gtk.hasPango || m.h == nil || m.h.mainWin == 0 {
		return heuristicMeasureText(text, fontSize, weight, mono, maxWidth)
	}
	layout := gtk.createPangoLayout(m.h.mainWin, text)
	if layout == 0 {
		return heuristicMeasureText(text, fontSize, weight, mono, maxWidth)
	}
	defer gtk.objectUnref(layout)
	family := "Sans"
	if mono {
		family = "Monospace"
	}
	wStr := ""
	if weight >= 700 {
		wStr = "Bold "
	} else if weight >= 500 {
		wStr = "Medium "
	}
	desc := gtk.pangoFontDescFromStr(fmt.Sprintf("%s %s%gpx", family, wStr, fontSize))
	if desc != 0 {
		gtk.pangoSetFontDesc(layout, desc)
		gtk.pangoFontDescFree(desc)
	}
	if maxWidth > 0 {
		gtk.pangoSetWidth(layout, int32(maxWidth*1024)) // PANGO_SCALE = 1024
	}
	var w, ht int32
	gtk.pangoGetPixelSize(layout, &w, &ht)
	fh := float64(ht)
	if fh < fontSize*1.2 {
		fh = fontSize * 1.42
	}
	return TextMetrics{Width: float64(w), Height: fh}
}

// GTK uses logical pixels for allocations and backs them with the window's
// scale factor. Only the text DPI preference applies to absolute CSS/Pango px.
func gtkTextScale() float64 {
	if settings := gtk.settingsGetDefault(); settings != 0 {
		var dpi int32
		gtk.objectGetDPI(settings, "gtk-xft-dpi", &dpi, 0)
		if dpi > 0 {
			return float64(dpi) / (96 * 1024)
		}
	}
	return 1
}

func detectGtkDark(mode string) bool {
	switch mode {
	case "dark":
		return true
	case "light":
		return false
	}
	if env := os.Getenv("GTK_THEME"); env != "" {
		return strings.Contains(strings.ToLower(env), "dark")
	}
	settings := gtk.settingsGetDefault()
	if settings == 0 {
		return false
	}
	var name *byte
	var preferDark int32
	gtk.objectGetTheme(settings, "gtk-theme-name", &name, "gtk-application-prefer-dark-theme", &preferDark, 0)
	defer gtk.free(name)
	return preferDark != 0 || strings.Contains(strings.ToLower(goCString(name)), "dark")
}

func (h *gtkHost) isActive() bool {
	if gtk.windowIsActive(h.mainWin) != 0 || (h.dialog != 0 && gtk.windowIsActive(h.dialog) != 0) {
		return true
	}
	for _, sw := range h.subWins {
		if gtk.windowIsActive(sw.win) != 0 {
			return true
		}
	}
	return false
}

func (h *gtkHost) scheduleLifecycle() {
	// A window manager can send focus-in after GTK has already gone idle.
	// Coalesce the handoff into one UI-thread check across all our windows.
	if h.lifeJob == 0 {
		h.lifeJob = gtk.timeoutAdd(32, h.cbSyncLife, 0)
	}
}

func (h *gtkHost) syncLifecycle() {
	h.lifeJob = 0
	h.life.setActive(h.host, h.isActive())
	refresh := h.metricsPending
	if refresh {
		h.metricsPending = false
		h.fontScale = gtkTextScale()
		if gtk.hasPango {
			SetTextMeasurer(gtkTextMeasurer{h: h})
		}
	}
	if dark := detectGtkDark(h.cfg.darkMode); dark != h.dark {
		h.dark = dark
		h.life.setTheme(h.host, dark)
		refresh = true
	}
	if refresh {
		_ = h.rerender()
	}
}

// GtkButton emits "clicked" on activation, so its primary press must pass
// through. An event box has no such signal and handles that press here.
func (h *gtkHost) press(id uintptr, button uint32) bool {
	ref := h.refs[id]
	if ref == nil || h.inAction || ref.node.Disabled {
		return false
	}
	var name string
	if ref.node.Tag == "button" && button == 3 {
		name = ref.events["contextmenu"]
	} else if ref.node.Tag != "button" && button == 1 {
		name = ref.events["click"]
	}
	if name == "" {
		return false
	}
	h.inAction = true
	defer func() { h.inAction = false }()
	if button == 3 {
		// Move focus off the previous editor so Escape can dismiss the menu.
		gtk.widgetGrabFocus(ref.widget)
	}
	if !h.host.emitEvent(name, Event{Name: name, Value: ref.node.Value}) {
		return false
	}
	_ = h.rerender()
	return true
}

func (h *gtkHost) entryKey(rid uintptr, ev *gdkEventKey) bool {
	ref := h.refs[rid]
	if ref == nil || ref.node.Tag != "input" || ref.node.Disabled || ev.state&(gdkShiftMask|gdkControlMask|gdkMod1Mask) != 0 {
		return false
	}
	var action string
	switch ev.keyval {
	case 0xff52, 0xff97:
		action = "up" // GDK_KEY_Up, KP_Up
	case 0xff54, 0xff99:
		action = "down" // GDK_KEY_Down, KP_Down
	case 0xff1b:
		action = "escape"
	default:
		return false // Return uses GtkEntry::activate.
	}
	if ref.events[action] == "" {
		return false
	}
	// GtkEntry has not run its default key handler yet. Give its input
	// method first refusal, including candidate selection and cancellation.
	if gtk.entryFilterKey(ref.widget, ev) != 0 {
		return true
	}
	return h.entryAction(ref, action)
}

func (h *gtkHost) entryAction(ref *gtkWidgetRef, action string) bool {
	if ref == nil || ref.node.Disabled || h.inAction {
		return false
	}
	name := ref.events[action]
	if name == "" {
		return false
	}
	h.inAction = true
	defer func() { h.inAction = false }()
	if !h.host.emitEvent(name, Event{Name: name, Value: gtk.entryGetText(ref.widget)}) {
		return false
	}
	_ = h.rerender()
	return true
}

type gtkPointerDrag struct {
	drop             dropGesture
	rid              uintptr
	axis, name, last string
	origin, start    float64
}

func (h *gtkHost) sendPointer(ev Event) {
	if ev.Name == "" || h.inAction {
		return
	}
	h.inAction = true
	defer func() { h.inAction = false }()
	if h.host.emitEvent(ev.Name, ev) {
		_ = h.rerender()
	}
}

func (h *gtkHost) cancelPointer() {
	ev := h.drag.drop.cancel()
	h.drag = gtkPointerDrag{}
	h.sendPointer(ev)
}

// GDK's implicit button grab continues delivering motion outside the grip.
// Root coordinates stay stable as the grip moves under the pointer.
func (h *gtkHost) pointerEvent(rid uintptr, ev *gdkEvent) bool {
	const (
		motion     = 3
		press      = 4
		release    = 7
		leave      = 11
		grabBroken = 35
		button1    = 1 << 8
	)
	ref := h.refs[rid]
	d := &h.drag
	if ev.typ != press && d.rid != rid {
		return false
	}
	if ev.typ == grabBroken || ref == nil || (splitAxis(ref.node) == "" && !dropEnabled(ref.node)) || h.inAction {
		if d.rid == rid {
			h.cancelPointer()
		}
		return false
	}
	// Crossing the grip boundary may deliver only GDK_LEAVE_NOTIFY.
	if ev.typ == motion || ev.typ == leave {
		var state uint32
		if gtk.eventGetState(ev, &state) == 0 || state&button1 == 0 {
			h.cancelPointer()
			return false
		}
	} else {
		var button uint32
		if (ev.typ != press && ev.typ != release) || gtk.eventGetButton(ev, &button) == 0 || button != 1 {
			return false
		}
	}
	var x, y float64
	if gtk.eventGetRootCoords(ev, &x, &y) == 0 {
		h.cancelPointer()
		return false
	}
	if dragSource(ref.node) {
		// GTK reports logical screen coordinates. Exclude window decorations
		// and the optional native menu above the main GtkFixed.
		root := h.rec.Prev()
		var ox, oy int32
		if ref.nodeID == 0 || root == nil || gtk.windowGetOrigin(gtk.widgetGetWindow(h.mainWin), &ox, &oy) == 0 {
			h.cancelPointer()
			return false
		}
		var content gtkAllocation
		gtk.widgetGetAllocation(h.fixed, &content)
		x -= float64(ox + content.x)
		y -= float64(oy + content.y)
		if ev.typ == press {
			*d = gtkPointerDrag{rid: rid}
			d.drop.begin(ref.node, x, y)
		} else {
			event := d.drop.update(root.Node, ref.node, x, y, ev.typ == release)
			if ev.typ == release {
				*d = gtkPointerDrag{}
			}
			h.sendPointer(event)
		}
		return true
	}
	axis, name := splitAxis(ref.node), ref.events["drag"]
	origin, pos := ref.node.X, x
	if axis == "y" {
		origin, pos = ref.node.Y, y
	}
	if ev.typ == press {
		*d = gtkPointerDrag{rid: rid, axis: axis, name: name, origin: origin, start: pos, last: dragValue(origin, 0)}
		return true
	}
	if axis != d.axis || name != d.name {
		*d = gtkPointerDrag{}
		return false
	}
	value, last := dragValue(d.origin, pos-d.start), d.last
	d.last = value
	if ev.typ == release {
		*d = gtkPointerDrag{}
	}
	if value != last {
		h.sendPointer(Event{Name: name, Value: value})
	}
	return true
}

func setGTKPointerCursor(ref *gtkWidgetRef) {
	if ref == nil {
		return
	}
	win := gtk.widgetGetWindow(ref.widget)
	if win == 0 {
		return
	}
	axis := splitAxis(ref.node)
	if axis == "" && !dropEnabled(ref.node) {
		gtk.windowSetCursor(win, 0)
		return
	}
	// GDK_SB_H_DOUBLE_ARROW and GDK_SB_V_DOUBLE_ARROW also work on X11
	// systems without a named cursor theme.
	kind := int32(108)
	if axis == "y" {
		kind = 116
	} else if dropEnabled(ref.node) {
		kind = 52 // GDK_FLEUR
	}
	cursor := gtk.cursorForDisplay(gtk.widgetGetDisplay(ref.widget), kind)
	gtk.windowSetCursor(win, cursor)
	if cursor != 0 {
		gtk.objectUnref(cursor)
	}
}

func (h *gtkHost) initCallbacks() {
	h.cbPointer = purego.NewCallback(func(widget uintptr, event *gdkEvent, rid uintptr) int32 {
		if activeGtkHost != nil && event != nil && activeGtkHost.pointerEvent(rid, event) {
			return 1
		}
		return 0
	})
	h.cbCursor = purego.NewCallback(func(widget, rid uintptr) {
		if activeGtkHost != nil {
			setGTKPointerCursor(activeGtkHost.refs[rid])
		}
	})
	h.cbDraw = purego.NewCallback(func(w, cr, data uintptr) int32 {
		var a gtkAllocation
		gtk.widgetGetAllocation(w, &a)
		ctx := gtk.widgetGetStyleContext(w)
		gtk.renderBackground(ctx, cr, 0, 0, float64(a.width), float64(a.height))
		if data != 0 && activeGtkHost != nil {
			if ref := activeGtkHost.refs[data]; ref != nil && ref.widget == w && ref.scene != nil {
				gtk.cairo.draw(cr, ref.scene, float64(a.width), float64(a.height))
			}
		}
		gtk.renderFrame(ctx, cr, 0, 0, float64(a.width), float64(a.height))
		return 0 // GTK still draws the children.
	})
	h.cbMetrics = purego.NewCallback(func(widget, pspec, data uintptr) {
		if h := activeGtkHost; h != nil {
			h.metricsPending = true
			h.scheduleLifecycle()
		}
	})
	h.cbLife = purego.NewCallback(func(widget, pspec, data uintptr) {
		if activeGtkHost != nil {
			activeGtkHost.scheduleLifecycle()
		}
	})
	h.cbSyncLife = purego.NewCallback(func(data uintptr) int32 {
		if activeGtkHost != nil {
			activeGtkHost.syncLifecycle()
		}
		return 0
	})
	h.cbQuit = purego.NewCallback(func(widget, data uintptr) {
		gtk.mainQuit()
	})
	h.cbScroll = purego.NewCallback(func(adj, rid uintptr) {
		if activeGtkHost != nil {
			activeGtkHost.queueScroll(rid)
		}
	})
	h.cbScrollIdle = purego.NewCallback(func(rid uintptr) int32 {
		if activeGtkHost != nil {
			activeGtkHost.deliverScroll(rid)
		}
		return 0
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
		if !ok || ref.node.Disabled {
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
			val = gtkOwnedString(gtk.comboTextGetActiveText(widget))
		}
		activeGtkHost.inAction = true
		emitted := activeGtkHost.host.emitEvent(name, Event{Name: name, Value: val})
		if emitted && ref.node.Tag == "select" {
			_ = activeGtkHost.rerender()
		}
		activeGtkHost.inAction = false
	})
	h.cbSubmit = purego.NewCallback(func(widget, data uintptr) {
		if h := activeGtkHost; h != nil {
			h.entryAction(h.refs[data], "submit")
		}
	})
	toggle := func(widget, data uintptr) {
		if activeGtkHost == nil || activeGtkHost.inAction {
			return
		}
		ref, ok := activeGtkHost.refs[data]
		if !ok || ref.widget != widget || ref.node.Disabled {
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
	}
	h.cbToggle = purego.NewCallback(toggle)
	// GtkSwitch::notify includes the GParamSpec before the reference ID.
	// GtkCheckButton::toggled passes only the button and the ID.
	h.cbSwitch = purego.NewCallback(func(widget, pspec, data uintptr) { toggle(widget, data) })
	h.cbBufChange = purego.NewCallback(func(buf, data uintptr) {
		if activeGtkHost == nil || activeGtkHost.inAction {
			return
		}
		ref, ok := activeGtkHost.refs[data]
		if !ok {
			return
		}
		if name := ref.events["change"]; name != "" {
			txt := gtkBufferText(buf)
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
	h.cbPress = purego.NewCallback(func(widget uintptr, event *gdkEvent, data uintptr) int32 {
		// GTK sends additional synthetic press events on double/triple clicks.
		const gdkButtonPress = 4
		if activeGtkHost == nil || event == nil || event.typ != gdkButtonPress {
			return 0
		}
		var button uint32
		if gtk.eventGetButton(event, &button) != 0 && activeGtkHost.press(data, button) {
			return 1
		}
		return 0
	})
	h.cbKey = purego.NewCallback(func(widget uintptr, ev *gdkEventKey, data uintptr) int32 {
		if activeGtkHost == nil || activeGtkHost.inAction || ev == nil {
			return 0
		}
		if data != 0 {
			if activeGtkHost.entryKey(data, ev) {
				return 1
			}
			return 0
		}
		focus := gtk.windowGetFocus(activeGtkHost.mainWin)
		for _, ref := range activeGtkHost.refs {
			if (ref.focusable == focus || ref.widget == focus) && (ref.node.Tag == "input" || ref.node.Tag == "textarea") {
				return 0
			}
		}
		key := strings.ToLower(gtk.keyvalName(ev.keyval))
		switch key {
		case "return", "kp_enter":
			key = "enter"
		case "space":
			key = "space"
		}
		if key == "" {
			return 0
		}
		var mods []string
		if ev.state&gdkControlMask != 0 {
			mods = append(mods, "ctrl")
		}
		if ev.state&gdkMod1Mask != 0 {
			mods = append(mods, "alt")
		}
		if ev.state&gdkShiftMask != 0 {
			mods = append(mods, "shift")
		}
		if len(mods) > 0 {
			key = strings.Join(mods, "+") + "+" + key
		}
		activeGtkHost.inAction = true
		handled := activeGtkHost.host.emitKey(key)
		if handled {
			_ = activeGtkHost.rerender()
		}
		activeGtkHost.inAction = false
		if handled {
			return 1
		}
		return 0
	})
	h.cbDrop = purego.NewCallback(func(widget, ctx uintptr, x, y int32, selData uintptr, info, time, data uintptr) {
		if activeGtkHost == nil || activeGtkHost.inAction || selData == 0 {
			return
		}
		uris := gtk.selectionDataGetURIs(selData)
		if uris == nil {
			return
		}
		defer gtk.strFreeV(uris)
		var paths []string
		for _, strPtr := range unsafe.Slice(uris, 64) {
			if strPtr == nil {
				break
			}
			if p := decodeFileURI(goCString(strPtr)); p != "" {
				paths = append(paths, p)
			}
		}
		if len(paths) > 0 {
			activeGtkHost.inAction = true
			if activeGtkHost.host.emitDrop(paths) {
				_ = activeGtkHost.rerender()
			}
			activeGtkHost.inAction = false
		}
	})
	h.cbResize = purego.NewCallback(func(widget uintptr, alloc *gtkAllocation, data uintptr) {
		if activeGtkHost == nil || activeGtkHost.inAction || alloc == nil {
			return
		}
		w := float64(alloc.width)
		ht := float64(alloc.height)
		if w > 10 && ht > 10 && (absFloat(w-activeGtkHost.width) > 1 || absFloat(ht-activeGtkHost.height) > 1) {
			activeGtkHost.width = w
			activeGtkHost.height = ht
			activeGtkHost.inAction = true
			_ = activeGtkHost.rerender()
			activeGtkHost.inAction = false
		}
	})
}

func absFloat(v float64) float64 {
	if v < 0 {
		return -v
	}
	return v
}

// GtkTextIter is opaque and 80 bytes on 64-bit GTK 3.
type gtkTextIter [16]uint64

func gtkBufferText(buf uintptr) string {
	var start, end gtkTextIter
	gtk.textBufferGetBounds(buf, &start, &end)
	// gtk_text_buffer_get_text transfers ownership, even for empty text.
	return gtkOwnedString(gtk.textBufferGetText(buf, &start, &end, 1))
}

// gtkOwnedString copies a transfer-full gchar* before releasing it. Borrowed
// strings such as gtk_entry_get_text must keep their original ownership.
func gtkOwnedString(p *byte) string {
	if p == nil {
		return ""
	}
	defer gtk.free(p)
	return goCString(p)
}

func goCString(ptr *byte) string {
	if ptr == nil {
		return ""
	}
	// GTK strings are NUL-terminated. Copy only the actual UTF-8 bytes.
	n := 0
	for *(*byte)(unsafe.Add(unsafe.Pointer(ptr), n)) != 0 {
		n++
	}
	return string(unsafe.Slice(ptr, n))
}

func decodeFileURI(uri string) string {
	uri = strings.TrimSpace(uri)
	if !strings.HasPrefix(uri, "file://") {
		return ""
	}
	p := strings.TrimPrefix(uri, "file://")
	out := make([]byte, 0, len(p))
	for i := 0; i < len(p); i++ {
		if p[i] == '%' && i+2 < len(p) {
			hi := hexVal(p[i+1])
			lo := hexVal(p[i+2])
			if hi >= 0 && lo >= 0 {
				out = append(out, byte((hi<<4)|lo))
				i += 2
				continue
			}
		}
		out = append(out, p[i])
	}
	return string(out)
}

func hexVal(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c - 'a' + 10)
	case c >= 'A' && c <= 'F':
		return int(c - 'A' + 10)
	}
	return -1
}

// Adjustment signals can arrive while GTK is allocating a new scroll range.
// Wait for the pending layout to settle and sample the final offset once.
func (h *gtkHost) queueScroll(rid uintptr) {
	ref := h.refs[rid]
	if ref == nil || ref.scrollJob || ref.node.Disabled || (ref.events["scroll"] == "" && !h.lists.managed(ref.node)) {
		return
	}
	ref.scrollJob = true
	gtk.idleAdd(h.cbScrollIdle, rid)
}

func (h *gtkHost) deliverScroll(rid uintptr) {
	ref := h.refs[rid]
	if ref == nil || !ref.scrollJob {
		return // The list was replaced before the idle callback ran.
	}
	ref.scrollJob = false
	name := ref.events["scroll"]
	if ref.node.Disabled || h.inAction || (name == "" && !h.lists.managed(ref.node)) {
		return
	}
	offset := max(0, gtk.adjustmentValue(ref.scrollAdj))
	if name == "" {
		if h.lists.scroll(ref.node, offset) {
			root := h.lists.reproject(h.rec.Prev().Node)
			ops, rn := h.rec.Reconcile(root)
			h.applyGtkOps(ops, rn)
			h.syncGtkWindows(rn)
		}
		return
	}
	top := int(offset)
	if top == ref.scrollTop {
		return
	}
	ref.scrollTop = top
	h.inAction = true
	defer func() { h.inAction = false }()
	if h.host.emitEvent(name, Event{Name: name, Value: strconv.Itoa(top)}) {
		_ = h.rerender()
	}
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
		if h.drag.rid == id {
			h.drag = gtkPointerDrag{}
		}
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

func applyGtkCSS(w uintptr, id uintptr, tag string, s Style, provider *uintptr) {
	var css string
	name := fmt.Sprintf("tn-w-%d", id)
	if tag == "progress" {
		track := s.Bg
		if !track.Set {
			track = Color{0.886, 0.910, 0.941, 1, true}
		}
		fill := s.TextColor
		if !fill.Set {
			fill = Color{0.145, 0.388, 0.922, 1, true}
		}
		rad := s.Radius
		if rad <= 0 {
			rad = 4
		}
		css = fmt.Sprintf(
			"#%s trough { background-color:rgba(%d,%d,%d,%.3f); border-radius:%gpx; min-height:6px; border:none; } "+
				"#%s progress { background-color:rgba(%d,%d,%d,%.3f); border-radius:%gpx; min-height:6px; border:none; }",
			name,
			int(track.R*255+0.5), int(track.G*255+0.5), int(track.B*255+0.5), track.A, rad,
			name,
			int(fill.R*255+0.5), int(fill.G*255+0.5), int(fill.B*255+0.5), fill.A, rad,
		)
	} else {
		var rules []string
		if tag == "button" {
			// Adwaita adds a minimum footprint and a gradient over the fill.
			if s.HasWidth {
				rules = append(rules, "min-width:0", "padding-left:0", "padding-right:0")
			}
			if s.HasHeight {
				rules = append(rules, "min-height:0", "padding-top:0", "padding-bottom:0")
			}
			if s.Bg.Set {
				rules = append(rules, "background-image:none", "box-shadow:none", "text-shadow:none")
			}
		}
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
		if tag == "textarea" && (s.PadTop > 0 || s.PadBottom > 0 || s.PadLeft > 0 || s.PadRight > 0) {
			rules = append(rules, fmt.Sprintf("padding:%gpx %gpx %gpx %gpx", s.PadTop, s.PadRight, s.PadBottom, s.PadLeft))
		}
		if len(rules) > 0 {
			css = fmt.Sprintf("#%s { %s; }", name, strings.Join(rules, "; "))
			if tag == "textarea" {
				// GtkTextView's text node paints its own theme colors.
				css += fmt.Sprintf("#%s text { background-color:inherit; color:inherit; }", name)
			}
		} else if *provider == 0 {
			return
		}
	}
	// The style context owns the provider. Reloading it also clears rules
	// from the previous theme, e.g. when a dark-only color no longer applies.
	if *provider == 0 {
		gtk.widgetSetName(w, name)
		*provider = gtk.cssProviderNew()
		gtk.styleAddProvider(gtk.widgetGetStyleContext(w), *provider, gtkStylePrioApp)
		gtk.objectUnref(*provider)
	}
	gtk.cssLoadFromData(*provider, css, int64(len(css)), 0)
}

func findGtkReconciledNode(root *ReconciledNode, id uint32) *ReconciledNode {
	if root == nil {
		return nil
	}
	if root.ID == id {
		return root
	}
	for _, c := range root.Children {
		if got := findGtkReconciledNode(c, id); got != nil {
			return got
		}
	}
	return nil
}

func (h *gtkHost) configureWidget(ref *gtkWidgetRef) {
	n := ref.node
	if n.Style.ScrollY && ref.container != 0 && ref.scrollAdj == 0 && (ref.events["scroll"] != "" || h.lists.managed(n)) {
		ref.scrollAdj = gtk.scrolledVAdjustment(ref.widget)
		gtk.signalConnectData(ref.scrollAdj, "value-changed", h.cbScroll, ref.rid, 0, 0)
	}
	if n.Tag == "input" && !ref.hasKeys && (n.Events["up"] != "" || n.Events["down"] != "" || n.Events["escape"] != "") {
		gtk.signalConnectData(ref.widget, "key-press-event", h.cbKey, ref.rid, 0, 0)
		ref.hasKeys = true
	}
	// An existing button may gain a context action on a later patch.
	if n.Tag == "button" && !ref.hasPress && n.Events["contextmenu"] != "" {
		gtk.signalConnectData(ref.widget, "button-press-event", h.cbPress, ref.rid, 0, 0)
		ref.hasPress = true
	}
	// GtkFixed positions children but does not paint its own CSS box. Let GTK
	// render it before the children, including when a patch first adds color.
	if ref.container == ref.widget && ref.container != 0 && !ref.drawFixed && (n.Style.Bg.Set || n.Style.BorderWidth > 0) {
		gtk.signalConnectData(ref.widget, "draw", h.cbDraw, 0, 0, 0)
		ref.drawFixed = true
	}
	target := ref.widget
	if n.Tag == "textarea" && ref.focusable != 0 {
		target = ref.focusable
	}
	applyGtkCSS(target, ref.rid, n.Tag, n.Style, &ref.css)
}

func (h *gtkHost) patchGtkRef(ref *gtkWidgetRef, n *Node) {
	old := ref.node
	ref.node = n
	ref.events = n.Events
	if h.drag.rid == ref.rid && dragSource(n) {
		h.drag.drop.rebind(n)
	}

	if (splitHandle(n) || dragSource(n)) && !n.Style.ScrollY &&
		(splitAxis(old) != splitAxis(n) || old.Events["drag"] != n.Events["drag"] || dropEnabled(old) != dropEnabled(n)) {
		if h.drag.rid == ref.rid && splitHandle(n) {
			h.drag = gtkPointerDrag{}
		}
		var above int32
		if splitAxis(n) != "" || dropEnabled(n) {
			above = 1
		}
		gtk.eventBoxSetAboveChild(ref.widget, above)
		setGTKPointerCursor(ref)
	}
	if n.Style.ScrollY && ref.container != 0 && old.Disabled != n.Disabled {
		if n.Disabled {
			gtk.widgetSetSensitive(ref.widget, 0)
		} else {
			gtk.widgetSetSensitive(ref.widget, 1)
			h.queueScroll(ref.rid)
		}
	}
	if old.X != n.X || old.Y != n.Y {
		if parent := gtk.widgetGetParent(ref.widget); parent != 0 {
			gtk.fixedMove(parent, ref.widget, int32(n.X), int32(n.Y))
		}
	}
	if old.W != n.W || old.H != n.H {
		gtk.widgetSetSizeRequest(ref.widget, int32(max(1, n.W)), int32(max(1, n.H)))
	}

	switch n.Tag {
	case "h1", "h2", "h3", "p", "span", "label":
		if old.Text != n.Text && ref.label != 0 {
			gtk.labelSetText(ref.label, n.Text)
		}
	case "button":
		if old.Text != n.Text {
			gtk.buttonSetLabel(ref.widget, n.Text)
		}
		if old.Disabled != n.Disabled {
			sens := int32(1)
			if n.Disabled {
				sens = 0
			}
			gtk.widgetSetSensitive(ref.widget, sens)
		}
	case "checkbox":
		if old.Checked != n.Checked {
			act := int32(0)
			if n.Checked {
				act = 1
			}
			gtk.toggleSetActive(ref.widget, act)
		}
		if old.Disabled != n.Disabled {
			sens := int32(1)
			if n.Disabled {
				sens = 0
			}
			gtk.widgetSetSensitive(ref.widget, sens)
		}
	case "toggle":
		if old.Checked != n.Checked {
			act := int32(0)
			if n.Checked {
				act = 1
			}
			gtk.switchSetActive(ref.widget, act)
		}
		if old.Disabled != n.Disabled {
			sens := int32(1)
			if n.Disabled {
				sens = 0
			}
			gtk.widgetSetSensitive(ref.widget, sens)
		}
	case "input":
		if old.Style.HasWidth != n.Style.HasWidth {
			chars := int32(-1)
			if n.Style.HasWidth {
				chars = 1
			}
			gtk.entrySetWidthChars(ref.widget, chars)
		}
		// A style-only patch must not erase an unbound native draft.
		if (old.Value != n.Value || n.Events["change"] != "") && gtk.entryGetText(ref.widget) != n.Value {
			gtk.entrySetText(ref.widget, n.Value)
		}
		if old.Disabled != n.Disabled {
			sens := int32(1)
			if n.Disabled {
				sens = 0
			}
			gtk.widgetSetSensitive(ref.widget, sens)
		}
	case "textarea":
		if ref.buf != 0 && (old.Value != n.Value || n.Events["change"] != "") {
			if gtkBufferText(ref.buf) != n.Value {
				gtk.textBufferSetText(ref.buf, n.Value, -1)
			}
		}
		if old.Disabled != n.Disabled && ref.focusable != 0 {
			sens := int32(1)
			if n.Disabled {
				sens = 0
			}
			gtk.widgetSetSensitive(ref.focusable, sens)
		}
	case "select":
		if old.Options != n.Options {
			gtk.comboTextRemoveAll(ref.widget)
			selIdx := -1
			for i, opt := range splitSelectOptions(n.Options) {
				gtk.comboTextAppend(ref.widget, opt)
				if opt == n.Value {
					selIdx = i
				}
			}
			if selIdx >= 0 {
				gtk.comboSetActive(ref.widget, int32(selIdx))
			}
		} else if old.Value != n.Value {
			for i, opt := range splitSelectOptions(n.Options) {
				if opt == n.Value {
					gtk.comboSetActive(ref.widget, int32(i))
					break
				}
			}
		}
		if old.Disabled != n.Disabled {
			sens := int32(1)
			if n.Disabled {
				sens = 0
			}
			gtk.widgetSetSensitive(ref.widget, sens)
		}
	case "canvas":
		if old.Value != n.Value {
			ref.scene = gtkCanvas(n.Value)
		}
		if old.Value != n.Value || old.W != n.W || old.H != n.H {
			gtk.widgetQueueDraw(ref.widget)
		}
	case "progress":
		if old.Progress != n.Progress {
			gtk.progressSetFraction(ref.widget, max(0, min(1, n.Progress/100)))
		}
	case "img":
		if old.Src != n.Src && !strings.HasPrefix(n.Src, "sf:") {
			gtk.imageSetFromFile(ref.widget, n.Src)
		}
	}

	h.configureWidget(ref)
	if n.Style.HasOpacity {
		gtk.widgetSetOpacity(ref.widget, n.Style.Opacity)
	} else if old.Style.HasOpacity {
		gtk.widgetSetOpacity(ref.widget, 1)
	}
}

// GTK recursively destroys children. Remove their signal references before
// destroying the roots, leaving the separately owned subwindow refs intact.
func (h *gtkHost) detachRemoved(ops []PatchOp, root *ReconciledNode) []uintptr {
	keep := retainedNodeIDs(ops, root)
	if keep == nil {
		return nil
	}
	var removed []uintptr
	for _, op := range ops {
		if op.Op == PatchRemove {
			if ref := h.byNodeID[op.ID]; ref != nil && ref.widget != 0 {
				removed = append(removed, ref.widget)
			}
		}
	}
	live := h.mainRefs[:0]
	for _, id := range h.mainRefs {
		ref := h.refs[id]
		if keep[ref.nodeID] {
			live = append(live, id)
			continue
		}
		delete(h.byNodeID, ref.nodeID)
		if h.drag.rid == id {
			h.drag = gtkPointerDrag{}
		}
		delete(h.refs, id)
	}
	h.mainRefs = live
	return removed
}

func (h *gtkHost) applyGtkOps(ops []PatchOp, rn *ReconciledNode) {
	prevIn := h.inAction
	h.inAction = true
	defer func() { h.inAction = prevIn }()

	for _, widget := range h.detachRemoved(ops, rn) {
		gtk.widgetDestroy(widget)
	}
	restack := false
	for _, op := range ops {
		switch op.Op {
		case PatchMove:
			restack = true
		case PatchUpdate:
			if ref, ok := h.byNodeID[op.ID]; ok && op.Node != nil {
				h.patchGtkRef(ref, op.Node)
			}
		case PatchCreate:
			parentRef := h.byNodeID[op.ParentID]
			if parentRef == nil || parentRef.container == 0 {
				continue
			}
			sub := findGtkReconciledNode(rn, op.ID)
			if sub == nil {
				continue
			}
			h.mountReconciled(parentRef.container, sub, &h.mainRefs)
			gtk.widgetShowAll(parentRef.container)
			restack = true
		}
	}
	// A newly realized background button can otherwise steal input from
	// a retained overlay. Restore the layout's sibling order for hit testing.
	if restack && rn != nil {
		for _, c := range rn.Children {
			if c.Node == nil || c.Node.Overlay == "" {
				continue
			}
			if ref := h.byNodeID[c.ID]; ref != nil {
				if window := gtk.widgetGetWindow(ref.widget); window != 0 {
					gtk.windowRaise(window)
				}
			}
		}
	}
}

func (h *gtkHost) rerender() error {
	root, err := h.host.renderTree(h.dark)
	if err != nil {
		return err
	}
	if root != nil {
		layoutViewport(root, h.width, h.height, viewport{fontScale: h.fontScale})
		bg := root.Style.Bg
		if !bg.Set {
			if h.dark {
				bg = Color{0.059, 0.090, 0.165, 1, true}
			} else {
				bg = Color{0.973, 0.980, 0.988, 1, true}
			}
		}
		if bg != h.winBg {
			applyGtkCSS(h.mainWin, 0, "window", Style{Bg: bg}, &h.winCSS)
			h.winBg = bg
		}
		h.lists.project(root)
		ops, rn := h.rec.Reconcile(root)
		if len(ops) > 0 {
			if len(ops) == 1 && ops[0].Op == PatchReplace {
				focusOrd := 0
				cursorPos := int32(0)
				if focus := gtk.windowGetFocus(h.mainWin); focus != 0 {
					for _, id := range h.mainRefs {
						if ref := h.refs[id]; ref != nil && (ref.focusable == focus || ref.widget == focus) && ref.editOrd > 0 {
							focusOrd = ref.editOrd
							if ref.node.Tag == "input" {
								cursorPos = gtk.editableGetPos(focus)
							} else if ref.buf != 0 {
								var iter [16]uint64
								mark := gtk.textBufferGetInsert(ref.buf)
								gtk.textBufferGetIterMark(ref.buf, uintptr(unsafe.Pointer(&iter)), mark)
								cursorPos = gtk.textIterGetOffset(uintptr(unsafe.Pointer(&iter)))
							}
							break
						}
					}
				}

				clear(h.byNodeID)
				h.dropRefs(&h.mainRefs)
				h.editSeq = 0
				if h.fixed != 0 {
					gtk.widgetDestroy(h.fixed)
				}
				h.fixed = gtk.fixedNew()
				h.mountReconciled(h.fixed, rn, &h.mainRefs)
				gtk.signalConnectData(h.fixed, "size-allocate", h.cbResize, 0, 0, 0)
				gtk.boxPackStart(h.vbox, h.fixed, 1, 1, 0)
				gtk.widgetShowAll(h.fixed)

				if focusOrd > 0 {
					for _, id := range h.mainRefs {
						if ref := h.refs[id]; ref != nil && ref.editOrd == focusOrd && ref.focusable != 0 {
							gtk.widgetGrabFocus(ref.focusable)
							if ref.node.Tag == "input" {
								gtk.editableSetPos(ref.focusable, cursorPos)
							} else if ref.buf != 0 {
								var iter [16]uint64
								gtk.textBufferGetIterOff(ref.buf, uintptr(unsafe.Pointer(&iter)), cursorPos)
								gtk.textBufferPlaceCursor(ref.buf, uintptr(unsafe.Pointer(&iter)))
							}
							break
						}
					}
				}
			} else {
				h.applyGtkOps(ops, rn)
			}
			h.focusCommand()
		}
		h.syncGtkWindows(rn)
	}
	for _, sw := range h.subWins {
		h.renderSubWindow(sw)
	}
	return nil
}

// GtkEntry needs a realized parent. Consume the request exactly once
// after the new subtree has been mounted and shown.
func (h *gtkHost) focusCommand() {
	if h.cmdFocus != 0 {
		id := h.cmdFocus
		h.cmdFocus = 0
		if r := h.refs[id]; r != nil && r.focusable != 0 && !r.node.Disabled {
			gtk.widgetGrabFocus(r.focusable)
		}
	}
}

func (h *gtkHost) mountReconciled(parent uintptr, rn *ReconciledNode, owner *[]uintptr) {
	if rn == nil || rn.Node == nil || rn.Node.Style.Hidden {
		return
	}
	h.mountNode(parent, rn.Node, rn, owner)
}

func (h *gtkHost) mountTree(parent uintptr, n *Node, owner *[]uintptr) {
	h.mountNode(parent, n, nil, owner)
}

func (h *gtkHost) mountNode(parent uintptr, n *Node, rn *ReconciledNode, owner *[]uintptr) {
	if n == nil || n.Style.Hidden {
		return
	}
	ref := &gtkWidgetRef{node: n, events: n.Events}
	rid := h.allocRef(ref, owner)
	ref.rid = rid
	if rn != nil && owner == &h.mainRefs {
		ref.nodeID = rn.ID
		h.byNodeID[rn.ID] = ref
	}
	var w uintptr

	switch n.Tag {
	case "h1", "h2", "h3", "p", "span", "label":
		lbl := gtk.labelNew(n.Text)
		ref.label = lbl
		switch n.Style.Align {
		case 1:
			gtk.labelSetXAlign(lbl, 0.5)
			gtk.labelSetJustify(lbl, gtkJustifyCenter)
		case 2:
			gtk.labelSetXAlign(lbl, 1.0)
			gtk.labelSetJustify(lbl, gtkJustifyRight)
		default:
			gtk.labelSetXAlign(lbl, 0.0)
			gtk.labelSetJustify(lbl, gtkJustifyLeft)
		}
		if n.Style.Truncate {
			gtk.labelSetEllipsize(lbl, gtkEllipsizeEnd)
		} else if n.Style.WrapText {
			gtk.labelSetLineWrap(lbl, 1)
		}
		if n.Events["click"] != "" {
			eb := gtk.eventBoxNew()
			gtk.containerAdd(eb, lbl)
			gtk.signalConnectData(eb, "button-press-event", h.cbPress, rid, 0, 0)
			w = eb
		} else {
			w = lbl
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
		gtk.signalConnectData(w, "notify::active", h.cbSwitch, rid, 0, 0)
		if n.Disabled {
			gtk.widgetSetSensitive(w, 0)
		}
	case "input":
		w = gtk.entryNew()
		if n.Style.HasWidth {
			// An entry's default character width can exceed the requested width.
			gtk.entrySetWidthChars(w, 1)
		}
		if n.Value != "" {
			gtk.entrySetText(w, n.Value)
		}
		if n.Placeholder != "" {
			gtk.entrySetPlaceholder(w, n.Placeholder)
		}
		if n.Type == "password" {
			gtk.entrySetVisibility(w, 0)
		}
		if n.Disabled {
			gtk.widgetSetSensitive(w, 0)
		}
		if owner == &h.mainRefs {
			h.editSeq++
			ref.editOrd = h.editSeq
			if n.Type == "search-command" && !n.Disabled {
				h.cmdFocus = rid
			}
		}
		ref.focusable = w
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
		if n.Disabled {
			gtk.widgetSetSensitive(tv, 0)
		}
		if owner == &h.mainRefs {
			h.editSeq++
			ref.editOrd = h.editSeq
		}
		ref.buf = buf
		ref.focusable = tv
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
		if n.Disabled {
			gtk.widgetSetSensitive(w, 0)
		}
		gtk.signalConnectData(w, "changed", h.cbChange, rid, 0, 0)
	case "canvas":
		w = gtk.drawingAreaNew()
		ref.scene = gtkCanvas(n.Value)
		gtk.signalConnectData(w, "draw", h.cbDraw, rid, 0, 0)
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
			ref.container = inner
			if rn != nil {
				for _, rc := range rn.Children {
					h.mountReconciled(inner, rc, owner)
				}
			} else {
				for _, c := range n.Children {
					h.mountTree(inner, c, owner)
				}
			}
			gtk.containerAdd(sw, inner)
			if n.Disabled {
				gtk.widgetSetSensitive(sw, 0)
			}
			w = sw
		} else {
			f := gtk.fixedNew()
			ref.container = f
			if rn != nil {
				for _, rc := range rn.Children {
					h.mountReconciled(f, rc, owner)
				}
			} else {
				for _, c := range n.Children {
					h.mountTree(f, c, owner)
				}
			}
			// An overlay needs its own GDK window, even without an action.
			// Otherwise clicks on its background reach the controls below.
			if n.Overlay != "" || n.Events["click"] != "" || splitHandle(n) || dragSource(n) {
				eb := gtk.eventBoxNew()
				gtk.containerAdd(eb, f)
				if splitHandle(n) || dragSource(n) {
					if splitAxis(n) != "" || dropEnabled(n) {
						gtk.eventBoxSetAboveChild(eb, 1)
					}
					// Pointer motion, button press and release, leave.
					gtk.widgetAddEvents(eb, 1<<2|1<<8|1<<9|1<<13)
					for _, signal := range []string{"button-press-event", "motion-notify-event", "button-release-event", "leave-notify-event", "grab-broken-event"} {
						gtk.signalConnectData(eb, signal, h.cbPointer, rid, 0, 0)
					}
					gtk.signalConnectData(eb, "realize", h.cbCursor, rid, 0, 0)
				}
				gtk.signalConnectData(eb, "button-press-event", h.cbPress, rid, 0, 0)
				w = eb
			} else {
				w = f
			}
		}
	}

	if w != 0 {
		ref.widget = w
		gtk.widgetSetSizeRequest(w, int32(max(1, n.W)), int32(max(1, n.H)))
		h.configureWidget(ref)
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
	return gtkOwnedString(gtk.clipboardWaitForText(cb))
}

func (h *gtkHost) runDialog(dlg uintptr) int32 {
	prev := h.dialog
	h.dialog = dlg
	gtk.signalConnectData(dlg, "notify::is-active", h.cbLife, 0, 0, 0)
	resp := gtk.dialogRun(dlg)
	h.dialog = prev
	h.scheduleLifecycle()
	return resp
}

func (h *gtkHost) showAlert(title, msg string) {
	dlg := gtk.msgDialogNew(h.mainWin, 0, gtkMessageInfo, gtkButtonsOK, "%s", title+": "+msg)
	h.runDialog(dlg)
	gtk.widgetDestroy(dlg)
}

func (h *gtkHost) showConfirm(title, msg string) bool {
	dlg := gtk.msgDialogNew(h.mainWin, 0, gtkMessageQuestion, gtkButtonsOKCancel, "%s", title+": "+msg)
	resp := h.runDialog(dlg)
	gtk.widgetDestroy(dlg)
	return resp == gtkResponseOK
}

func (h *gtkHost) pickFile(title string, dir bool) string {
	action := gtkFileActionOpen
	if dir {
		action = gtkFileActionFolder
	}
	dlg := gtk.fileChooserNew(title, h.mainWin, action, "Cancel", -6, "Open", gtkResponseAccept, 0)
	resp := h.runDialog(dlg)
	var out string
	if resp == gtkResponseAccept {
		out = gtkOwnedString(gtk.fileChooserGetFilename(dlg))
	}
	gtk.widgetDestroy(dlg)
	return out
}

func (h *gtkHost) saveFile(title, defaultName string) string {
	dlg := gtk.fileChooserNew(title, h.mainWin, gtkFileActionSave, "Cancel", -6, "Save", gtkResponseAccept, 0)
	if defaultName != "" {
		gtk.fileChooserSetCurrName(dlg, defaultName)
	}
	resp := h.runDialog(dlg)
	var out string
	if resp == gtkResponseAccept {
		out = gtkOwnedString(gtk.fileChooserGetFilename(dlg))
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
	gtk.signalConnectData(win, "notify::scale-factor", h.cbMetrics, 0, 0, 0)
	gtk.signalConnectData(win, "notify::is-active", h.cbLife, 0, 0, 0)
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
	layoutViewport(root, sw.width, sw.height, viewport{fontScale: h.fontScale})
	h.dropRefs(&sw.refs)
	if sw.fixed != 0 {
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
	h.scheduleLifecycle()
	h.dropRefs(&sw.refs)
	for i, cur := range h.subWins {
		if cur == sw {
			h.subWins = slices.Delete(h.subWins, i, i+1)
			break
		}
	}
}

// A scroll container can retain its binding while only its children move.
func (h *gtkHost) syncGtkWindows(rn *ReconciledNode) {
	if rn.Node.Style.ScrollY {
		if ref := h.byNodeID[rn.ID]; ref != nil {
			ref.node = rn.Node
			if top, ok := h.lists.offset(rn.Node); ok {
				if ref.scrollAdj == 0 {
					h.configureWidget(ref)
				}
				if gtk.adjustmentValue(ref.scrollAdj) != top {
					// GtkFixed will report its new extent on the next allocation.
					// Publish it now so a prepend at the bottom is not clamped
					// to the old adjustment range.
					end := rn.Node.Children[len(rn.Node.Children)-1]
					gtk.adjustmentSetUpper(ref.scrollAdj, max(rn.Node.H, end.Y+end.H+rn.Node.Style.PadBottom))
					gtk.adjustmentSet(ref.scrollAdj, top)
				}
			}
		}
	}
	for _, c := range rn.Children {
		h.syncGtkWindows(c)
	}
}
