//go:build windows && !tailnative_web

package tailnative

import (
	"bufio"
	"fmt"
	"os"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"unsafe"

	"github.com/akapril/tailnative/canvas"
)

var (
	modUser32   = syscall.NewLazyDLL("user32.dll")
	modGdi32    = syscall.NewLazyDLL("gdi32.dll")
	modKernel32 = syscall.NewLazyDLL("kernel32.dll")
	modComctl32 = syscall.NewLazyDLL("comctl32.dll")
	modComdlg32 = syscall.NewLazyDLL("comdlg32.dll")
	modShell32  = syscall.NewLazyDLL("shell32.dll")
	modDwmapi   = syscall.NewLazyDLL("dwmapi.dll")
	modGdiplus  = syscall.NewLazyDLL("gdiplus.dll")
	modAdvapi32 = syscall.NewLazyDLL("advapi32.dll")
	modImm32    = syscall.NewLazyDLL("imm32.dll")

	procImmGetContext            = modImm32.NewProc("ImmGetContext")
	procImmGetCompositionStringW = modImm32.NewProc("ImmGetCompositionStringW")
	procImmReleaseContext        = modImm32.NewProc("ImmReleaseContext")

	procSetProcessDpiAwarenessContext = modUser32.NewProc("SetProcessDpiAwarenessContext")
	procGetDpiForWindow               = modUser32.NewProc("GetDpiForWindow")
	procAdjustWindowRectExForDpi      = modUser32.NewProc("AdjustWindowRectExForDpi")

	procRegGetValueW          = modAdvapi32.NewProc("RegGetValueW")
	procRegisterClassExW      = modUser32.NewProc("RegisterClassExW")
	procCreateWindowExW       = modUser32.NewProc("CreateWindowExW")
	procDestroyWindow         = modUser32.NewProc("DestroyWindow")
	procShowWindow            = modUser32.NewProc("ShowWindow")
	procUpdateWindow          = modUser32.NewProc("UpdateWindow")
	procGetMessageW           = modUser32.NewProc("GetMessageW")
	procTranslateMessage      = modUser32.NewProc("TranslateMessage")
	procDispatchMessageW      = modUser32.NewProc("DispatchMessageW")
	procPostQuitMessage       = modUser32.NewProc("PostQuitMessage")
	procPostMessageW          = modUser32.NewProc("PostMessageW")
	procSendMessageW          = modUser32.NewProc("SendMessageW")
	procDefWindowProcW        = modUser32.NewProc("DefWindowProcW")
	procLoadCursorW           = modUser32.NewProc("LoadCursorW")
	procSetCursor             = modUser32.NewProc("SetCursor")
	procGetCursorPos          = modUser32.NewProc("GetCursorPos")
	procScreenToClient        = modUser32.NewProc("ScreenToClient")
	procSetCapture            = modUser32.NewProc("SetCapture")
	procGetCapture            = modUser32.NewProc("GetCapture")
	procReleaseCapture        = modUser32.NewProc("ReleaseCapture")
	procSetWindowTextW        = modUser32.NewProc("SetWindowTextW")
	procGetWindowTextLengthW  = modUser32.NewProc("GetWindowTextLengthW")
	procGetWindowTextW        = modUser32.NewProc("GetWindowTextW")
	procSetWindowPos          = modUser32.NewProc("SetWindowPos")
	procGetClientRect         = modUser32.NewProc("GetClientRect")
	procInvalidateRect        = modUser32.NewProc("InvalidateRect")
	procRedrawWindow          = modUser32.NewProc("RedrawWindow")
	procBeginPaint            = modUser32.NewProc("BeginPaint")
	procEndPaint              = modUser32.NewProc("EndPaint")
	procFillRect              = modUser32.NewProc("FillRect")
	procDrawTextW             = modUser32.NewProc("DrawTextW")
	procAdjustWindowRectEx    = modUser32.NewProc("AdjustWindowRectEx")
	procMessageBoxW           = modUser32.NewProc("MessageBoxW")
	procSetProcessDPIAware    = modUser32.NewProc("SetProcessDPIAware")
	procCreateMenu            = modUser32.NewProc("CreateMenu")
	procCreatePopupMenu       = modUser32.NewProc("CreatePopupMenu")
	procAppendMenuW           = modUser32.NewProc("AppendMenuW")
	procSetMenu               = modUser32.NewProc("SetMenu")
	procOpenClipboard         = modUser32.NewProc("OpenClipboard")
	procCloseClipboard        = modUser32.NewProc("CloseClipboard")
	procEmptyClipboard        = modUser32.NewProc("EmptyClipboard")
	procSetClipboardData      = modUser32.NewProc("SetClipboardData")
	procGetClipboardData      = modUser32.NewProc("GetClipboardData")
	procGetFocus              = modUser32.NewProc("GetFocus")
	procSetFocus              = modUser32.NewProc("SetFocus")
	procEnableWindow          = modUser32.NewProc("EnableWindow")
	procGetDC                 = modUser32.NewProc("GetDC")
	procReleaseDC             = modUser32.NewProc("ReleaseDC")
	procSetScrollInfo         = modUser32.NewProc("SetScrollInfo")
	procGetScrollInfo         = modUser32.NewProc("GetScrollInfo")
	procWindowFromPoint       = modUser32.NewProc("WindowFromPoint")
	procScrollWindow          = modUser32.NewProc("ScrollWindow")
	procGetKeyState           = modUser32.NewProc("GetKeyState")
	procCreateSolidBrush      = modGdi32.NewProc("CreateSolidBrush")
	procCreatePen             = modGdi32.NewProc("CreatePen")
	procCreateFontW           = modGdi32.NewProc("CreateFontW")
	procSelectObject          = modGdi32.NewProc("SelectObject")
	procDeleteObject          = modGdi32.NewProc("DeleteObject")
	procRoundRect             = modGdi32.NewProc("RoundRect")
	procSaveDC                = modGdi32.NewProc("SaveDC")
	procRestoreDC             = modGdi32.NewProc("RestoreDC")
	procGetStockObject        = modGdi32.NewProc("GetStockObject")
	procSetDCBrushColor       = modGdi32.NewProc("SetDCBrushColor")
	procEllipse               = modGdi32.NewProc("Ellipse")
	procMoveToEx              = modGdi32.NewProc("MoveToEx")
	procLineTo                = modGdi32.NewProc("LineTo")
	procSetBkMode             = modGdi32.NewProc("SetBkMode")
	procSetBkColor            = modGdi32.NewProc("SetBkColor")
	procSetTextColor          = modGdi32.NewProc("SetTextColor")
	procGetDeviceCaps         = modGdi32.NewProc("GetDeviceCaps")
	procCreateCompatibleDC    = modGdi32.NewProc("CreateCompatibleDC")
	procDeleteDC              = modGdi32.NewProc("DeleteDC")
	procSetStretchBltMode     = modGdi32.NewProc("SetStretchBltMode")
	procStretchBlt            = modGdi32.NewProc("StretchBlt")
	procGetModuleHandleW      = modKernel32.NewProc("GetModuleHandleW")
	procGlobalAlloc           = modKernel32.NewProc("GlobalAlloc")
	procGlobalLock            = modKernel32.NewProc("GlobalLock")
	procGlobalUnlock          = modKernel32.NewProc("GlobalUnlock")
	procGlobalSize            = modKernel32.NewProc("GlobalSize")
	procRtlMoveMemory         = modKernel32.NewProc("RtlMoveMemory")
	procInitCommonControlsEx  = modComctl32.NewProc("InitCommonControlsEx")
	procGetOpenFileNameW      = modComdlg32.NewProc("GetOpenFileNameW")
	procGetSaveFileNameW      = modComdlg32.NewProc("GetSaveFileNameW")
	procDragAcceptFiles       = modShell32.NewProc("DragAcceptFiles")
	procDragQueryFileW        = modShell32.NewProc("DragQueryFileW")
	procDragFinish            = modShell32.NewProc("DragFinish")
	procDwmSetWindowAttribute = modDwmapi.NewProc("DwmSetWindowAttribute")
	procGdiplusStartup        = modGdiplus.NewProc("GdiplusStartup")
	procGdiplusShutdown       = modGdiplus.NewProc("GdiplusShutdown")
	procGdipCreateBmpFromFile = modGdiplus.NewProc("GdipCreateBitmapFromFile")
	procGdipGetImageWidth     = modGdiplus.NewProc("GdipGetImageWidth")
	procGdipGetImageHeight    = modGdiplus.NewProc("GdipGetImageHeight")
	procGdipCreateHBITMAP     = modGdiplus.NewProc("GdipCreateHBITMAPFromBitmap")
	procGdipDisposeImage      = modGdiplus.NewProc("GdipDisposeImage")
)

const (
	winClassName    = "TailNativeWindow"
	winBoxClassName = "TailNativeBox"

	wmDestroy        = 0x0002
	wmSize           = 0x0005
	wmPaint          = 0x000F
	wmClose          = 0x0010
	wmEraseBkgnd     = 0x0014
	wmDPIChanged     = 0x02E0
	wmSettingChange  = 0x001A
	wmActivateApp    = 0x001C
	wmThemeChanged   = 0x031A
	wmSetFont        = 0x0030
	wmGetMinMaxInfo  = 0x0024
	wmDrawItem       = 0x002B
	wmContextMenu    = 0x007B
	wmCommand        = 0x0111
	wmVScroll        = 0x0115
	wmMouseWheel     = 0x020A
	wmKeyDown        = 0x0100
	wmSysKeyDown     = 0x0104
	wmSetCursor      = 0x0020
	wmCancelMode     = 0x001F
	wmMouseMove      = 0x0200
	wmLButtonDown    = 0x0201
	wmLButtonUp      = 0x0202
	wmCaptureChanged = 0x0215
	wmCtlColorEdit   = 0x0133
	wmCtlColorList   = 0x0134
	wmCtlColorBtn    = 0x0135
	wmCtlColorStatic = 0x0138
	wmDropFiles      = 0x0233
	wmWake           = 0x8001 // WM_APP + 1
	wmScrollEvent    = 0x8002

	wsOverlappedWindow = 0x00CF0000
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsClipChildren     = 0x02000000
	wsClipSiblings     = 0x04000000
	// Keep background controls from painting across a higher overlay HWND.
	winChildStyle  = wsChild | wsVisible | wsClipSiblings
	wsVScroll      = 0x00200000
	wsTabStop      = 0x00010000
	wsBorder       = 0x00800000
	wsExClientEdge = 0x00000200

	bsPushButton   = 0x00000000
	bsAutoCheckbox = 0x00000003
	bsOwnerDraw    = 0x0000000B
	odsSelected    = 0x0001
	odsDisabled    = 0x0004
	dtLeft         = 0x0000
	dtCenter       = 0x0001
	dtRight        = 0x0002
	dtVCenter      = 0x0004
	dtSingleLine   = 0x0020
	dtWordBreak    = 0x0010
	dtCalcRect     = 0x0400
	dtNoPrefix     = 0x0800
	dtEndEllipsis  = 0x8000
	bmGetCheck     = 0x00F0
	bmSetCheck     = 0x00F1
	bstChecked     = 1

	esMultiline   = 0x0004
	esAutoVScroll = 0x0040
	esAutoHScroll = 0x0080
	esPassword    = 0x0020
	esWantReturn  = 0x1000
	emGetSel      = 0x00B0
	emSetSel      = 0x00B1
	emSetCue      = 0x1501
	emSetMargins  = 0x00D3
	emSetReadOnly = 0x00CF
	ecLeftMargin  = 0x0001
	ecRightMargin = 0x0002

	dwmwaUseImmersiveDarkMode   = 20
	dwmwaUseImmersiveDarkMode19 = 19

	ssLeft        = 0x0000
	ssCenter      = 0x0001
	ssRight       = 0x0002
	ssNoPrefix    = 0x0080
	ssNotify      = 0x0100
	ssEndEllipsis = 0x4000
	ssCenterImage = 0x0200
	halftoneMode  = 4
	srccopy       = 0x00CC0020

	cbsDropdownList = 0x0003
	cbAddString     = 0x0143
	cbResetContent  = 0x014B
	cbSetCurSel     = 0x014E
	cbGetCurSel     = 0x0147
	cbGetLBTextLen  = 0x0149
	cbGetLBText     = 0x0148

	pbmSetPos = 0x0402

	bnClicked    = 0
	enChange     = 0x0300
	cbnSelChange = 1

	swShow          = 5
	swpNoSize       = 0x0001
	swpNoMove       = 0x0002
	swpNoZOrder     = 0x0004
	swpNoActivate   = 0x0010
	cwUseDefault    = 0x80000000
	idcArrow        = 32512
	idcSizeWE       = 32644
	idcSizeNS       = 32645
	idcSizeAll      = 32646
	colorWindow     = 5
	transparentMode = 1
	psSolid         = 0
	psNull          = 5
	logPixelSY      = 90
	cfUnicodeText   = 13
	gmemMoveable    = 0x0002
	mbOK            = 0x00000000
	mbOKCancel      = 0x00000001
	mbIconInfo      = 0x00000040
	mbIconQuestion  = 0x00000020
	idOK            = 1
	mfString        = 0x0000
	mfPopup         = 0x0010
	mfSeparator     = 0x0800
	vkEscape        = 0x1B
	vkReturn        = 0x0D
	vkSpace         = 0x20
	vkUp            = 0x26
	vkDown          = 0x28
	vkControl       = 0x11
	vkMenu          = 0x12
	vkShift         = 0x10

	sbLineUp        = 0
	sbLineDown      = 1
	sbPageUp        = 2
	sbPageDown      = 3
	sbThumbPosition = 4
	sbThumbTrack    = 5
	sbTop           = 6
	sbBottom        = 7
	sbVert          = 1
	sifRange        = 0x0001
	sifPage         = 0x0002
	sifPos          = 0x0004
	sifTrackPos     = 0x0010
	sifAll          = sifRange | sifPage | sifPos | sifTrackPos

	ofnFileMustExist = 0x00001000
	ofnPathMustExist = 0x00000800
	ofnOverwrite     = 0x00000002
)

type winDriver struct{}

func newPlatformDriver() platformDriver { return winDriver{} }

type wndClassExW struct {
	cbSize        uint32
	style         uint32
	lpfnWndProc   uintptr
	cbClsExtra    int32
	cbWndExtra    int32
	hInstance     uintptr
	hIcon         uintptr
	hCursor       uintptr
	hbrBackground uintptr
	lpszMenuName  *uint16
	lpszClassName *uint16
	hIconSm       uintptr
}

type winPoint struct{ x, y int32 }
type winRect struct{ left, top, right, bottom int32 }
type winMinMaxInfo struct {
	reserved     winPoint
	maxSize      winPoint
	maxPosition  winPoint
	minTrackSize winPoint
	maxTrackSize winPoint
}

type winMsg struct {
	hwnd    uintptr
	message uint32
	wParam  uintptr
	lParam  uintptr
	time    uint32
	pt      winPoint
}

type paintStruct struct {
	hdc         uintptr
	fErase      int32
	rcPaint     winRect
	fRestore    int32
	fIncUpdate  int32
	rgbReserved [32]byte
}

type scrollInfo struct {
	cbSize    uint32
	fMask     uint32
	nMin      int32
	nMax      int32
	nPage     uint32
	nPos      int32
	nTrackPos int32
}

type initCommonControlsEx struct {
	dwSize uint32
	dwICC  uint32
}

type openFileNameW struct {
	lStructSize       uint32
	hwndOwner         uintptr
	hInstance         uintptr
	lpstrFilter       *uint16
	lpstrCustomFilter *uint16
	nMaxCustFilter    uint32
	nFilterIndex      uint32
	lpstrFile         *uint16
	nMaxFile          uint32
	lpstrFileTitle    *uint16
	nMaxFileTitle     uint32
	lpstrInitialDir   *uint16
	lpstrTitle        *uint16
	flags             uint32
	nFileOffset       uint16
	nFileExtension    uint16
	lpstrDefExt       *uint16
	lCustData         uintptr
	lpfnHook          uintptr
	lpTemplateName    *uint16
	pvReserved        uintptr
	dwReserved        uint32
	flagsEx           uint32
}

type winFontKey struct {
	size   int32
	weight int32
	mono   bool
}

type drawItemStruct struct {
	ctlType    uint32
	ctlID      uint32
	itemID     uint32
	itemAction uint32
	itemState  uint32
	hwndItem   uintptr
	hDC        uintptr
	rcItem     winRect
	itemData   uintptr
}

type gdiplusStartupInput struct {
	gdiplusVersion           uint32
	debugEventCallback       uintptr
	suppressBackgroundThread int32
	suppressExternalCodecs   int32
}

type winCachedBitmap struct {
	hbmp uintptr
	w, h int32
}

type winControl struct {
	hwnd       uintptr
	id         uint16
	nodeID     uint32
	node       *Node
	events     map[string]string
	parent     *winControl
	font       uintptr // HFONT held by this native child
	scrollY    int32   // device pixels
	docH       int32
	pageH      int32
	boxStyle   Style
	parentBg   Color
	isBadge    bool
	isOwner    bool
	isProgress bool
	scene      *canvas.Scene
	isImage    bool
	imgPath    string
	editOrd    int
	textRGB    uintptr
	bgBrush    uintptr
	subWin     *winSubWindow

	scrollTop     int // last emitted logical offset
	scrollPending bool
}

type winSubWindow struct {
	handle    *Window
	dpi       winDPI
	hwnd      uintptr
	width     float64
	height    float64
	tpl       string
	rendered  string
	dark      bool
	fontScale float64
	data      any
	root      *Node
	ctrls     []*winControl
}

type winHost struct {
	host      hostController
	life      hostLifecycle
	cfg       windowConfig
	hInst     uintptr
	mainHwnd  uintptr
	dark      bool
	width     float64
	height    float64
	root      *Node
	dpi       winDPI
	fontScale float64
	sizing    uintptr // suppress synchronous WM_SIZE from our own SetWindowPos
	wndProcCB uintptr

	mu          sync.Mutex
	inAction    bool
	closed      bool
	settingsDue bool
	nextID      uint16
	ctrls       []*winControl
	byHwnd      map[uintptr]*winControl
	byID        map[uint16]*winControl
	byNodeID    map[uint32]*winControl
	rec         Reconciler
	lists       scrollWindows
	menuActions map[uint16]func()
	subWins     []*winSubWindow
	fontMu      sync.Mutex
	fontCache   map[winFontKey]uintptr
	brushCache  map[uint32]uintptr
	bitmapCache map[string]winCachedBitmap
	gdipToken   uintptr
	editSeq     int
	cmdFocus    uintptr
	drag        winPointerDrag
}

var activeWinHost *winHost

func rgbRef(c Color) uintptr {
	r := uint32(c.R*255 + 0.5)
	g := uint32(c.G*255 + 0.5)
	b := uint32(c.B*255 + 0.5)
	return uintptr(r | (g << 8) | (b << 16))
}

func u16(s string) *uint16 {
	p, err := syscall.UTF16PtrFromString(s)
	if err != nil {
		p, _ = syscall.UTF16PtrFromString("")
	}
	return p
}

func winCRLF(s string) string {
	s = strings.ReplaceAll(s, "\r\n", "\n")
	return strings.ReplaceAll(s, "\n", "\r\n")
}

func readHwndText(hwnd uintptr) string {
	n, _, _ := procGetWindowTextLengthW.Call(hwnd)
	if n == 0 {
		return ""
	}
	buf := make([]uint16, n+1)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	return strings.ReplaceAll(syscall.UTF16ToString(buf), "\r\n", "\n")
}

func detectWinDark(mode string) bool {
	switch mode {
	case "dark":
		return true
	case "light":
		return false
	}
	return winPreference(`Software\Microsoft\Windows\CurrentVersion\Themes\Personalize`, "AppsUseLightTheme", 1) == 0
}

func winPreference(key, name string, fallback uint32) uint32 {
	const rrfRegDWORD = 0x10
	var value uint32
	size := uint32(unsafe.Sizeof(value))
	result, _, _ := procRegGetValueW.Call(syscall.HKEY_CURRENT_USER,
		uintptr(unsafe.Pointer(u16(key))), uintptr(unsafe.Pointer(u16(name))),
		rrfRegDWORD, 0, uintptr(unsafe.Pointer(&value)), uintptr(unsafe.Pointer(&size)))
	if result != 0 || size != 4 {
		return fallback
	}
	return value
}

func winTextScale() float64 {
	percent := winPreference(`Software\Microsoft\Accessibility`, "TextScaleFactor", 100)
	if percent < 100 || percent > 225 {
		return 1
	}
	return float64(percent) / 100
}

func enableWinDPI() {
	// Per-monitor v2 (Creators Update) or v1. Older systems still use
	// the system DPI. An existing manifest can already own this choice.
	if procSetProcessDpiAwarenessContext.Find() == nil {
		for _, context := range []uintptr{^uintptr(3), ^uintptr(2)} {
			if ok, _, _ := procSetProcessDpiAwarenessContext.Call(context); ok != 0 {
				return
			}
		}
	}
	procSetProcessDPIAware.Call()
}

type winDPI int32

func (dpi winDPI) scale(pt float64) float64 { return pt * float64(dpi) / 96 }

func (h *winHost) windowDPI(sw *winSubWindow) winDPI {
	if sw != nil && sw.dpi > 0 {
		return sw.dpi
	}
	return h.dpi
}

func (dpi winDPI) outerSize(width, height float64, menu bool) (uintptr, uintptr) {
	wr := winRect{right: int32(dpi.scale(width)), bottom: int32(dpi.scale(height))}
	hasMenu := uintptr(0)
	if menu {
		hasMenu = 1
	}
	const style = wsOverlappedWindow | wsClipChildren
	var ok uintptr
	if procAdjustWindowRectExForDpi.Find() == nil {
		ok, _, _ = procAdjustWindowRectExForDpi.Call(uintptr(unsafe.Pointer(&wr)), style, hasMenu, 0, uintptr(dpi))
	}
	if ok == 0 {
		procAdjustWindowRectEx.Call(uintptr(unsafe.Pointer(&wr)), style, hasMenu, 0)
	}
	return uintptr(wr.right - wr.left), uintptr(wr.bottom - wr.top)
}

// CW_USEDEFAULT may place this window on a different monitor than the
// primary display or the window which opened it.
func (dpi winDPI) initialDPI(hwnd uintptr, width, height float64, menu bool) winDPI {
	if procGetDpiForWindow.Find() == nil {
		if d, _, _ := procGetDpiForWindow.Call(hwnd); d > 0 && winDPI(d) != dpi {
			dpi = winDPI(d)
			w, h := dpi.outerSize(width, height, menu)
			procSetWindowPos.Call(hwnd, 0, 0, 0, w, h, swpNoMove|swpNoZOrder|swpNoActivate)
		}
	}
	return dpi
}

func (winDriver) run(host hostController) error {
	runtime.LockOSThread()
	enableWinDPI()
	icc := initCommonControlsEx{dwSize: uint32(unsafe.Sizeof(initCommonControlsEx{})), dwICC: 0x00004020} // ICC_STANDARD_CLASSES | ICC_PROGRESS_CLASS
	procInitCommonControlsEx.Call(uintptr(unsafe.Pointer(&icc)))

	cfg := host.windowConfig()
	hInst, _, _ := procGetModuleHandleW.Call(0)
	dpi := winDPI(96)
	if hdc, _, _ := procGetDC.Call(0); hdc != 0 {
		d, _, _ := procGetDeviceCaps.Call(hdc, logPixelSY)
		if d > 0 {
			dpi = winDPI(d)
		}
		procReleaseDC.Call(0, hdc)
	}

	h := &winHost{
		host:        host,
		cfg:         cfg,
		hInst:       hInst,
		dark:        detectWinDark(cfg.darkMode),
		width:       cfg.width,
		height:      cfg.height,
		dpi:         dpi,
		fontScale:   winTextScale(),
		nextID:      100,
		byHwnd:      map[uintptr]*winControl{},
		byID:        map[uint16]*winControl{},
		byNodeID:    map[uint32]*winControl{},
		menuActions: map[uint16]func(){},
		fontCache:   map[winFontKey]uintptr{},
		brushCache:  map[uint32]uintptr{},
		bitmapCache: map[string]winCachedBitmap{},
	}
	h.life.setTheme(host, h.dark)
	h.wndProcCB = syscall.NewCallback(winWndProc)
	activeWinHost = h
	defer func() {
		SetTextMeasurer(nil)
		h.cleanupGDI()
		if h.gdipToken != 0 {
			procGdiplusShutdown.Call(h.gdipToken)
			h.gdipToken = 0
		}
		activeWinHost = nil
	}()

	if err := h.registerClasses(); err != nil {
		return err
	}

	w, ht := h.dpi.outerSize(h.width, h.height, len(cfg.menus) > 0)
	hwnd, _, err := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(u16(winClassName))),
		uintptr(unsafe.Pointer(u16(cfg.title))),
		wsOverlappedWindow|wsClipChildren,
		cwUseDefault, cwUseDefault, w, ht,
		0, 0, hInst, 0,
	)
	if hwnd == 0 {
		return fmt.Errorf("CreateWindowExW failed: %w", err)
	}
	h.dpi = h.dpi.initialDPI(hwnd, h.width, h.height, len(cfg.menus) > 0)
	SetTextMeasurer(winTextMeasurer{h, h.dpi})
	h.mainHwnd = hwnd
	h.applyDarkTitleBar(hwnd)
	if len(cfg.menus) > 0 {
		h.installMenu(hwnd, cfg.menus)
	}
	if host.hasDropHandler() {
		procDragAcceptFiles.Call(hwnd, 1)
	}

	host.attachCallbacks(hostCallbacks{
		wake:     h.wake,
		pick:     h.pickFile,
		save:     h.saveFile,
		mbTitle:  func(string) {},
		winTitle: h.setWindowTitle,
		resize:   h.resizeWindow,
		copyText: h.copyText,
		paste:    h.pasteText,
		alert:    h.showAlert,
		confirm:  h.showConfirm,
		openWin:  h.openSubWindow,
		closeWin: h.closeSubWindow,
		subTitle: h.setSubWindowTitle,
		quit:     func() { procPostMessageW.Call(h.mainHwnd, wmClose, 0, 0) },
	})

	if err := h.rerender(); err != nil {
		return err
	}
	for _, spec := range host.takePendingWins() {
		h.openSubWindow(spec)
	}

	procShowWindow.Call(hwnd, swShow)
	procUpdateWindow.Call(hwnd)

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
			procPostMessageW.Call(h.mainHwnd, wmClose, 0, 0)
		}()
	}

	var msg winMsg
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		if !h.handleKeyMsg(&msg) {
			procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
			procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
		}
	}
	return nil
}

type winTextMeasurer struct {
	h   *winHost
	dpi winDPI
}

func (m winTextMeasurer) MeasureText(text string, fontSize float64, weight int, mono bool, maxWidth float64) TextMetrics {
	if text == "" {
		return TextMetrics{Height: fontSize * 1.42}
	}
	hdc, _, _ := procGetDC.Call(0)
	if hdc == 0 {
		return TextMetrics{}
	}
	defer procReleaseDC.Call(0, hdc)
	m.h.fontMu.Lock()
	defer m.h.fontMu.Unlock()
	font := m.h.cachedFont(m.dpi, fontSize, weight, mono)
	if font == 0 {
		return TextMetrics{}
	}
	oldF, _, _ := procSelectObject.Call(hdc, font)
	defer procSelectObject.Call(hdc, oldF)
	rc := winRect{}
	flags := uintptr(dtCalcRect | dtNoPrefix)
	if maxWidth > 0 {
		rc.right = int32(m.dpi.scale(maxWidth))
		flags |= dtWordBreak
	} else {
		flags |= dtSingleLine
	}
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(u16(text))), ^uintptr(0), uintptr(unsafe.Pointer(&rc)), flags)
	inv := 96.0 / float64(m.dpi)
	w := float64(rc.right-rc.left) * inv
	h := float64(rc.bottom-rc.top) * inv
	if h < fontSize*1.2 {
		h = fontSize * 1.42
	}
	return TextMetrics{Width: w, Height: h}
}

func (h *winHost) registerClasses() error {
	cur, _, _ := procLoadCursorW.Call(0, idcArrow)
	for _, name := range []string{winClassName, winBoxClassName} {
		bg := uintptr(0)
		if name == winClassName {
			bg = colorWindow + 1
		}
		wc := wndClassExW{
			cbSize:        uint32(unsafe.Sizeof(wndClassExW{})),
			lpfnWndProc:   h.wndProcCB,
			hInstance:     h.hInst,
			hCursor:       cur,
			hbrBackground: bg,
			lpszClassName: u16(name),
		}
		atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
		if atom == 0 && err != syscall.Errno(1410) { // ERROR_CLASS_ALREADY_EXISTS
			return fmt.Errorf("RegisterClassExW(%s): %w", name, err)
		}
	}
	return nil
}

func (h *winHost) wake() {
	if h.mainHwnd != 0 {
		procPostMessageW.Call(h.mainHwnd, wmWake, 0, 0)
	}
}

func (h *winHost) processPending() {
	themeChanged, textChanged := false, false
	if h.settingsDue {
		h.settingsDue = false
		if scale := winTextScale(); scale != h.fontScale {
			h.fontScale = scale
			SetTextMeasurer(winTextMeasurer{h, h.dpi})
			textChanged = true
		}
		if dark := detectWinDark(h.cfg.darkMode); dark != h.dark {
			h.dark = dark
			h.clearBitmaps() // Transparent pixels were composited over the previous theme.
			h.applyDarkTitleBar(h.mainHwnd)
			for _, sw := range h.subWins {
				h.applyDarkTitleBar(sw.hwnd)
			}
			h.life.setTheme(h.host, dark)
			themeChanged = true
		}
	}
	dirty := h.host.drainQueue() || themeChanged
	if nextTpl, ok := h.host.takePendingTpl(); ok {
		wp := h.host.watchFilePath()
		if _, err := h.host.tryReloadTemplate(nextTpl, h.dark); err != nil {
			fmt.Fprintf(os.Stderr, "[tailnative] reload error (%s): %v\n", wp, err)
		} else {
			dirty = true
		}
	}
	if dirty || textChanged {
		_ = h.rerender()
	}
	if textChanged {
		h.pruneFonts()
	}
	if themeChanged {
		// Inherited colors can change even when a node has no patch.
		h.refreshWinColors(h.rec.Prev(), h.defaultBg())
		procRedrawWindow.Call(h.mainHwnd, 0, 0, 0x0085) // INVALIDATE | ERASE | ALLCHILDREN
	}
}

func (h *winHost) installMenu(hwnd uintptr, menus []Menu) {
	menubar, _, _ := procCreateMenu.Call()
	for _, m := range menus {
		popup, _, _ := procCreatePopupMenu.Call()
		for _, item := range m.Items {
			if item.Title == "" {
				procAppendMenuW.Call(popup, mfSeparator, 0, 0)
				continue
			}
			id := h.allocID()
			if id == 0 {
				continue
			}
			label := item.Title
			if item.Shortcut != "" {
				label += "\tCtrl+" + strings.ToUpper(item.Shortcut)
			}
			procAppendMenuW.Call(popup, mfString, uintptr(id), uintptr(unsafe.Pointer(u16(label))))
			h.menuActions[id] = item.OnClick
		}
		procAppendMenuW.Call(menubar, mfPopup, popup, uintptr(unsafe.Pointer(u16(m.Title))))
	}
	procSetMenu.Call(hwnd, menubar)
}

func (h *winHost) allocID() uint16 {
	// WM_COMMAND carries only 16 bits. A long paging session can wrap
	// while the header, editor, menus and secondary windows remain live.
	for range 1 << 16 {
		h.nextID++
		if h.nextID == 0 || h.byID[h.nextID] != nil {
			continue
		}
		if _, reserved := h.menuActions[h.nextID]; !reserved {
			return h.nextID
		}
	}
	fmt.Fprintln(os.Stderr, "tailnative: Windows control IDs exhausted")
	return 0
}

func (h *winHost) getBrush(c Color) uintptr {
	key := uint32(rgbRef(c))
	if b, ok := h.brushCache[key]; ok {
		return b
	}
	b, _, _ := procCreateSolidBrush.Call(uintptr(key))
	if b != 0 {
		h.brushCache[key] = b
	}
	return b
}

func (h *winHost) getFont(dpi winDPI, size float64, weight int, mono bool) uintptr {
	h.fontMu.Lock()
	defer h.fontMu.Unlock()
	return h.cachedFont(dpi, size, weight, mono)
}

func (h *winHost) cachedFont(dpi winDPI, size float64, weight int, mono bool) uintptr {
	px := -int32(dpi.scale(size))
	w := int32(400)
	if weight >= 700 {
		w = 700
	} else if weight >= 600 {
		w = 600
	} else if weight >= 500 {
		w = 500
	}
	key := winFontKey{size: px, weight: w, mono: mono}
	if f, ok := h.fontCache[key]; ok {
		return f
	}
	face := "Segoe UI"
	if mono {
		face = "Consolas"
	}
	f, _, _ := procCreateFontW.Call(
		uintptr(int64(px)), 0, 0, 0, uintptr(w),
		0, 0, 0, 1, 0, 0, 5, 0, // DEFAULT_CHARSET, CLEARTYPE_QUALITY
		uintptr(unsafe.Pointer(u16(face))),
	)
	if f != 0 {
		h.fontCache[key] = f
	}
	return f
}

func (h *winHost) getBitmap(path string, bg Color) winCachedBitmap {
	if path == "" || strings.HasPrefix(path, "sf:") {
		return winCachedBitmap{}
	}
	if bm, ok := h.bitmapCache[path]; ok {
		return bm
	}
	if h.gdipToken == 0 {
		if err := modGdiplus.Load(); err != nil {
			h.bitmapCache[path] = winCachedBitmap{}
			return winCachedBitmap{}
		}
		in := gdiplusStartupInput{gdiplusVersion: 1}
		var tok uintptr
		if st, _, _ := procGdiplusStartup.Call(uintptr(unsafe.Pointer(&tok)), uintptr(unsafe.Pointer(&in)), 0); st != 0 {
			h.bitmapCache[path] = winCachedBitmap{}
			return winCachedBitmap{}
		}
		h.gdipToken = tok
	}
	var img uintptr
	if st, _, _ := procGdipCreateBmpFromFile.Call(uintptr(unsafe.Pointer(u16(path))), uintptr(unsafe.Pointer(&img))); st != 0 || img == 0 {
		h.bitmapCache[path] = winCachedBitmap{}
		return winCachedBitmap{}
	}
	defer procGdipDisposeImage.Call(img)
	var w, ht uint32
	procGdipGetImageWidth.Call(img, uintptr(unsafe.Pointer(&w)))
	procGdipGetImageHeight.Call(img, uintptr(unsafe.Pointer(&ht)))
	argbBg := uintptr(uint32(0xFF000000) | (uint32(bg.R*255+0.5) << 16) | (uint32(bg.G*255+0.5) << 8) | uint32(bg.B*255+0.5))
	var hbmp uintptr
	if st, _, _ := procGdipCreateHBITMAP.Call(img, uintptr(unsafe.Pointer(&hbmp)), argbBg); st != 0 || hbmp == 0 {
		h.bitmapCache[path] = winCachedBitmap{}
		return winCachedBitmap{}
	}
	bm := winCachedBitmap{hbmp: hbmp, w: int32(w), h: int32(ht)}
	h.bitmapCache[path] = bm
	return bm
}

// Several windows may still reference the old pixel size. Retire only
// handles which are no longer selected by native children or a measurer.
func (h *winHost) pruneFonts() {
	live := make(map[uintptr]bool)
	for _, c := range h.byHwnd {
		live[c.font] = true
	}
	h.fontMu.Lock()
	defer h.fontMu.Unlock()
	for key, f := range h.fontCache {
		if !live[f] {
			procDeleteObject.Call(f)
			delete(h.fontCache, key)
		}
	}
}

func (h *winHost) cleanupGDI() {
	h.fontMu.Lock()
	defer h.fontMu.Unlock()
	for _, f := range h.fontCache {
		procDeleteObject.Call(f)
	}
	for _, b := range h.brushCache {
		procDeleteObject.Call(b)
	}
	clear(h.fontCache)
	clear(h.brushCache)
	h.clearBitmaps()
}

func (h *winHost) clearBitmaps() {
	for _, bm := range h.bitmapCache {
		if bm.hbmp != 0 {
			procDeleteObject.Call(bm.hbmp)
		}
	}
	clear(h.bitmapCache)
}

func (h *winHost) clearControls(list []*winControl) {
	h.forgetControls(list)
	// DestroyWindow recursively destroys children. Never call it again
	// on a child handle that the OS could already have recycled.
	for _, c := range list {
		if c.parent == nil && c.hwnd != 0 {
			procDestroyWindow.Call(c.hwnd)
		}
	}
}

func (h *winHost) forgetControls(list []*winControl) {
	for _, c := range list {
		if h.drag.control == c {
			h.releasePointer()
		}
		delete(h.byHwnd, c.hwnd)
		delete(h.byID, c.id)
		if c.nodeID > 0 {
			delete(h.byNodeID, c.nodeID)
		}
	}
}

func findReconciledNode(root *ReconciledNode, id uint32) *ReconciledNode {
	if root == nil {
		return nil
	}
	if root.ID == id {
		return root
	}
	for _, c := range root.Children {
		if got := findReconciledNode(c, id); got != nil {
			return got
		}
	}
	return nil
}

// DestroyWindow destroys all child HWNDs. Detach the whole subtree before
// invoking native code but return only the removed roots for destruction.
func (h *winHost) detachRemoved(ops []PatchOp, root *ReconciledNode) []uintptr {
	keep := retainedNodeIDs(ops, root)
	if keep == nil {
		return nil
	}
	var removed []uintptr
	for _, op := range ops {
		if op.Op == PatchRemove {
			if c := h.byNodeID[op.ID]; c != nil && c.hwnd != 0 {
				removed = append(removed, c.hwnd)
			}
		}
	}
	live := h.ctrls[:0]
	for _, c := range h.ctrls {
		if keep[c.nodeID] {
			live = append(live, c)
			continue
		}
		if h.drag.control == c {
			h.releasePointer()
		}
		delete(h.byNodeID, c.nodeID)
		if h.byHwnd[c.hwnd] == c {
			delete(h.byHwnd, c.hwnd)
		}
		if h.byID[c.id] == c {
			delete(h.byID, c.id)
		}
	}
	clear(h.ctrls[len(live):])
	h.ctrls = live
	return removed
}

func (h *winHost) positionControl(c *winControl) {
	dpi, n := h.windowDPI(c.subWin), c.node
	x := int32(dpi.scale(n.X))
	y := dpi.childY(c.parent, n.Y)
	w := int32(max(1, dpi.scale(n.W)))
	ht := int32(max(1, dpi.scale(n.H)))
	if n.Tag == "select" {
		ht = max(ht, int32(dpi.scale(200)))
	}
	procSetWindowPos.Call(c.hwnd, 0, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), swpNoZOrder|swpNoActivate)
}

func (h *winHost) setControlFont(c *winControl) {
	dpi, s := h.windowDPI(c.subWin), c.node.Style
	c.font = h.getFont(dpi, s.FontSize, s.FontWeight, s.Mono)
	procSendMessageW.Call(c.hwnd, wmSetFont, c.font, 1)
	if c.node.Tag == "input" || c.node.Tag == "textarea" {
		m := uintptr(dpi.scale(6))
		procSendMessageW.Call(c.hwnd, emSetMargins, ecLeftMargin|ecRightMargin, m<<16|m)
	}
}

func (h *winHost) patchWinControl(c *winControl, n *Node) {
	old := c.node
	c.node = n
	c.events = n.Events
	c.boxStyle = n.Style
	if h.drag.control == c {
		if dragSource(n) {
			h.drag.drop.rebind(n)
		} else if splitAxis(n) != h.drag.axis || c.events["drag"] != h.drag.name {
			h.releasePointer()
		}
	}

	c.textRGB = h.textColor(n.Style)
	if n.Style.Bg.Set && n.Style.Bg.A > 0.01 {
		c.bgBrush = h.getBrush(n.Style.Bg)
	} else {
		c.bgBrush = 0
	}

	if old.X != n.X || old.Y != n.Y || old.W != n.W || old.H != n.H {
		h.positionControl(c)
	}
	if c.font != 0 && (old.Style.FontSize != n.Style.FontSize || old.Style.FontWeight != n.Style.FontWeight || old.Style.Mono != n.Style.Mono) {
		h.setControlFont(c)
	}

	switch n.Tag {
	case "h1", "h2", "h3", "p", "span", "label":
		if c.isBadge {
			procInvalidateRect.Call(c.hwnd, 0, 0)
		} else if old.Text != n.Text {
			procSetWindowTextW.Call(c.hwnd, uintptr(unsafe.Pointer(u16(n.Text))))
		} else {
			procInvalidateRect.Call(c.hwnd, 0, 0)
		}
	case "button":
		if old.Text != n.Text {
			procSetWindowTextW.Call(c.hwnd, uintptr(unsafe.Pointer(u16(n.Text))))
		}
		if old.Disabled != n.Disabled {
			if n.Disabled {
				procEnableWindow.Call(c.hwnd, 0)
			} else {
				procEnableWindow.Call(c.hwnd, 1)
			}
		}
		procInvalidateRect.Call(c.hwnd, 0, 0)
	case "checkbox", "toggle":
		if old.Text != n.Text {
			procSetWindowTextW.Call(c.hwnd, uintptr(unsafe.Pointer(u16(n.Text))))
		}
		if old.Checked != n.Checked {
			chk := uintptr(0)
			if n.Checked {
				chk = bstChecked
			}
			procSendMessageW.Call(c.hwnd, bmSetCheck, chk, 0)
		}
		if old.Disabled != n.Disabled {
			if n.Disabled {
				procEnableWindow.Call(c.hwnd, 0)
			} else {
				procEnableWindow.Call(c.hwnd, 1)
			}
		}
	case "input":
		// A style-only patch must not erase an unbound native draft.
		if (old.Value != n.Value || n.Events["change"] != "") && readHwndText(c.hwnd) != n.Value {
			procSetWindowTextW.Call(c.hwnd, uintptr(unsafe.Pointer(u16(n.Value))))
		}
		if old.Disabled != n.Disabled {
			if n.Disabled {
				procEnableWindow.Call(c.hwnd, 0)
			} else {
				procEnableWindow.Call(c.hwnd, 1)
			}
		}
	case "textarea":
		if (old.Value != n.Value || n.Events["change"] != "") && readHwndText(c.hwnd) != n.Value {
			procSetWindowTextW.Call(c.hwnd, uintptr(unsafe.Pointer(u16(winCRLF(n.Value)))))
		}
		if old.Disabled != n.Disabled {
			readOnly := uintptr(0)
			if n.Disabled {
				readOnly = 1
			}
			procSendMessageW.Call(c.hwnd, emSetReadOnly, readOnly, 0)
		}
	case "select":
		if old.Options != n.Options {
			procSendMessageW.Call(c.hwnd, cbResetContent, 0, 0)
			selIdx := -1
			for i, opt := range splitSelectOptions(n.Options) {
				procSendMessageW.Call(c.hwnd, cbAddString, 0, uintptr(unsafe.Pointer(u16(opt))))
				if opt == n.Value {
					selIdx = i
				}
			}
			if selIdx >= 0 {
				procSendMessageW.Call(c.hwnd, cbSetCurSel, uintptr(selIdx), 0)
			}
		} else if old.Value != n.Value {
			for i, opt := range splitSelectOptions(n.Options) {
				if opt == n.Value {
					procSendMessageW.Call(c.hwnd, cbSetCurSel, uintptr(i), 0)
					break
				}
			}
		}
		if old.Disabled != n.Disabled {
			if n.Disabled {
				procEnableWindow.Call(c.hwnd, 0)
			} else {
				procEnableWindow.Call(c.hwnd, 1)
			}
		}
	case "canvas":
		if old.Value != n.Value {
			c.scene = winCanvas(n.Value)
		}
		procInvalidateRect.Call(c.hwnd, 0, 0)
	case "progress":
		procInvalidateRect.Call(c.hwnd, 0, 0)
	case "img":
		if old.Src != n.Src {
			c.imgPath = n.Src
			procInvalidateRect.Call(c.hwnd, 0, 0)
		}
	default:
		procInvalidateRect.Call(c.hwnd, 0, 0)
	}
}

func (h *winHost) applyWinOps(ops []PatchOp, rn *ReconciledNode) {
	for _, hwnd := range h.detachRemoved(ops, rn) {
		procDestroyWindow.Call(hwnd)
	}
	refreshColors, restack, scrollRanges := false, false, len(h.lists.byNode) != 0
	for _, op := range ops {
		if parent := h.byNodeID[op.ParentID]; parent != nil && parent.node.Style.ScrollY || op.Node != nil && op.Node.Style.ScrollY {
			scrollRanges = true
		}
		switch op.Op {
		case PatchMove:
			restack = restack || op.ParentID == rn.ID
		case PatchUpdate:
			if c, ok := h.byNodeID[op.ID]; ok && op.Node != nil {
				if len(op.Node.Children) != 0 && c.boxStyle.Bg != op.Node.Style.Bg {
					refreshColors = true
				}
				h.patchWinControl(c, op.Node)
			}
		case PatchCreate:
			parent := h.byNodeID[op.ParentID]
			if parent == nil {
				continue
			}
			sub := findReconciledNode(rn, op.ID)
			if sub == nil {
				continue
			}
			pbg := parent.parentBg
			if parent.boxStyle.Bg.Set && parent.boxStyle.Bg.A > 0.5 {
				pbg = parent.boxStyle.Bg
			}
			h.mountReconciled(parent.hwnd, nil, sub, pbg, &h.ctrls)
			lowerWinStageCanvas(parent, h.ctrls)
			restack = restack || sub.Node.Overlay != ""
		}
	}
	if scrollRanges {
		h.refreshScrollRanges(rn)
	}
	if restack {
		h.stackWinOverlays(rn)
	}
	if refreshColors {
		// A row's selection can change without any cell receiving a patch.
		h.refreshWinColors(rn, h.defaultBg())
	}
}

func (h *winHost) defaultBg() Color {
	if h.dark {
		return Color{0.059, 0.090, 0.165, 1, true}
	}
	return Color{0.973, 0.980, 0.988, 1, true}
}

func (h *winHost) textColor(s Style) uintptr {
	if s.TextColor.Set {
		return rgbRef(s.TextColor)
	}
	if h.dark {
		return rgbRef(Color{0.945, 0.961, 0.976, 1, true})
	}
	return rgbRef(Color{0.059, 0.090, 0.165, 1, true})
}

func (h *winHost) refreshWinColors(rn *ReconciledNode, bg Color) {
	if rn == nil {
		return
	}
	s := rn.Node.Style
	if c := h.byNodeID[rn.ID]; c != nil {
		if c.parentBg != bg && c.hwnd != 0 {
			procInvalidateRect.Call(c.hwnd, 0, 0)
		}
		c.parentBg = bg
		c.textRGB = h.textColor(s)
	}
	if s.Bg.Set && s.Bg.A > 0.5 {
		bg = s.Bg
	}
	for _, child := range rn.Children {
		h.refreshWinColors(child, bg)
	}
}

func (h *winHost) rerender() error {
	if err := h.renderMain(); err != nil {
		return err
	}
	for _, sw := range h.subWins {
		h.renderSubWindow(sw)
	}
	return nil
}

func (h *winHost) renderMain() error {
	root, err := h.host.renderTree(h.dark)
	if err != nil {
		return err
	}
	if root != nil {
		layoutViewport(root, h.width, h.height, viewport{fontScale: h.fontScale})
		h.lists.project(root)
		ops, rn := h.rec.Reconcile(root)
		h.root = root
		if len(ops) > 0 || len(h.lists.byNode) != 0 {
			if len(ops) == 1 && ops[0].Op == PatchReplace {
				focusOrd := 0
				var selStart, selEnd uint32
				if focus, _, _ := procGetFocus.Call(); focus != 0 {
					if fc, ok := h.byHwnd[focus]; ok && fc.subWin == nil && fc.editOrd > 0 {
						focusOrd = fc.editOrd
						procSendMessageW.Call(focus, emGetSel, uintptr(unsafe.Pointer(&selStart)), uintptr(unsafe.Pointer(&selEnd)))
					}
				}
				h.clearControls(h.ctrls)
				h.ctrls = nil
				h.editSeq = 0
				baseBg := h.defaultBg()
				if root.Style.Bg.Set && root.Style.Bg.A > 0.5 {
					baseBg = root.Style.Bg
				}
				h.mountReconciled(h.mainHwnd, nil, rn, baseBg, &h.ctrls)
				h.stackWinOverlays(rn)
				if focusOrd > 0 {
					for _, c := range h.ctrls {
						if c.editOrd == focusOrd && c.hwnd != 0 {
							procSetFocus.Call(c.hwnd)
							procSendMessageW.Call(c.hwnd, emSetSel, uintptr(selStart), uintptr(selEnd))
							break
						}
					}
				}
				// RDW_INVALIDATE | RDW_ERASE | RDW_ALLCHILDREN | RDW_UPDATENOW
				procRedrawWindow.Call(h.mainHwnd, 0, 0, 0x0185)
			} else {
				h.applyWinOps(ops, rn)
			}
			// A new command overlay takes focus after native stacking and old
			// selection restoration. Patching results leaves editing focus alone.
			if hwnd := h.cmdFocus; hwnd != 0 {
				h.cmdFocus = 0
				if c := h.byHwnd[hwnd]; c != nil && !c.node.Disabled {
					procSetFocus.Call(hwnd)
				}
			}
		}
	}
	return nil
}

// Win32 inserts child HWNDs at the bottom. Restore layout order on
// structural changes only, so keyboard navigation never shuffles the stack.
func (h *winHost) stackWinOverlays(root *ReconciledNode) {
	for _, child := range root.Children {
		if child.Node.Overlay != "" {
			if c := h.byNodeID[child.ID]; c != nil {
				raiseWinOverlay(c.hwnd)
			}
		}
	}
}

// Child HWNDs start below older siblings. After mounting the stage or
// appending a new control, lower only the stage's own drawing surface.
func lowerWinStageCanvas(parent *winControl, controls []*winControl) {
	if !parent.node.isStage() || parent.node.backdrop() == nil {
		return
	}
	for _, c := range controls {
		if c.parent == parent && c.node.Tag == "canvas" && c.hwnd != 0 {
			const hwndBottom = 1
			procSetWindowPos.Call(c.hwnd, hwndBottom, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
			return
		}
	}
}

func raiseWinOverlay(hwnd uintptr) {
	// HWND_TOP, preserving size, position and the currently active window.
	procSetWindowPos.Call(hwnd, 0, 0, 0, 0, 0, swpNoMove|swpNoSize|swpNoActivate)
}

func (h *winHost) mountReconciled(parent uintptr, sw *winSubWindow, rn *ReconciledNode, parentBg Color, dst *[]*winControl) {
	if rn == nil || rn.Node == nil || rn.Node.Style.Hidden {
		return
	}
	h.mountNode(parent, sw, rn.Node, rn, parentBg, dst)
}

func (h *winHost) mountTree(parent uintptr, sw *winSubWindow, n *Node, parentBg Color, dst *[]*winControl) {
	h.mountNode(parent, sw, n, nil, parentBg, dst)
}

func winStaticStyle(n *Node) uintptr {
	style := uintptr(winChildStyle | ssNoPrefix)
	switch n.Style.Align {
	case 1:
		style |= ssCenter
	case 2:
		style |= ssRight
	default:
		style |= ssLeft
	}
	if n.Style.Truncate {
		// SS_ENDELLIPSIS already implies single-line text. SS_LEFTNOWORDWRAP
		// is a different control type that corrupts centered and right labels.
		style |= ssEndEllipsis
	}
	if n.Events["click"] != "" {
		style |= ssNotify
	}
	return style
}

func (h *winHost) mountNode(parent uintptr, sw *winSubWindow, n *Node, rn *ReconciledNode, parentBg Color, dst *[]*winControl) {
	if n == nil || n.Style.Hidden {
		return
	}
	dpi := h.windowDPI(sw)
	x := int32(dpi.scale(n.X))
	y := dpi.childY(h.byHwnd[parent], n.Y)
	w := int32(max(1, dpi.scale(n.W)))
	ht := int32(max(1, dpi.scale(n.H)))
	cid := h.allocID()
	if cid == 0 {
		return
	}

	var hwnd uintptr
	ctrl := &winControl{id: cid, node: n, events: n.Events, subWin: sw, boxStyle: n.Style, parentBg: parentBg, parent: h.byHwnd[parent]}
	if rn != nil && sw == nil {
		ctrl.nodeID = rn.ID
	}
	ctrl.textRGB = h.textColor(n.Style)
	if n.Style.Bg.Set && n.Style.Bg.A > 0.01 {
		ctrl.bgBrush = h.getBrush(n.Style.Bg)
	}

	childBg := parentBg
	if n.Style.Bg.Set && n.Style.Bg.A > 0.5 {
		childBg = n.Style.Bg
	}

	switch n.Tag {
	case "h1", "h2", "h3", "p", "span", "label":
		if n.Style.Bg.Set || n.Style.Radius > 0 || n.Style.BorderWidth > 0 {
			ctrl.isBadge = true
			hwnd, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(winBoxClassName))), uintptr(unsafe.Pointer(u16(n.Text))),
				winChildStyle, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), parent, uintptr(cid), h.hInst, 0)
			ctrl.hwnd = hwnd
			*dst = append(*dst, ctrl)
			h.byHwnd[hwnd] = ctrl
			h.byID[cid] = ctrl
			if ctrl.nodeID > 0 {
				h.byNodeID[ctrl.nodeID] = ctrl
			}
			return
		}
		hwnd, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("STATIC"))), uintptr(unsafe.Pointer(u16(n.Text))),
			winStaticStyle(n), uintptr(x), uintptr(y), uintptr(w), uintptr(ht), parent, uintptr(cid), h.hInst, 0)
	case "button":
		style := uintptr(winChildStyle | wsTabStop | bsPushButton)
		if n.Style.Bg.Set {
			style = winChildStyle | wsTabStop | bsOwnerDraw
			ctrl.isOwner = true
		}
		hwnd, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("BUTTON"))), uintptr(unsafe.Pointer(u16(n.Text))),
			style, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), parent, uintptr(cid), h.hInst, 0)
		if n.Disabled {
			procEnableWindow.Call(hwnd, 0)
		}
	case "checkbox", "toggle":
		hwnd, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("BUTTON"))), uintptr(unsafe.Pointer(u16(n.Text))),
			winChildStyle|wsTabStop|bsAutoCheckbox, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), parent, uintptr(cid), h.hInst, 0)
		if n.Checked {
			procSendMessageW.Call(hwnd, bmSetCheck, bstChecked, 0)
		}
		if n.Disabled {
			procEnableWindow.Call(hwnd, 0)
		}
	case "input":
		style := uintptr(winChildStyle | wsTabStop | wsBorder | esAutoHScroll)
		if n.Type == "password" {
			style |= esPassword
		}
		hwnd, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("EDIT"))), uintptr(unsafe.Pointer(u16(n.Value))),
			style, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), parent, uintptr(cid), h.hInst, 0)
		if n.Placeholder != "" {
			procSendMessageW.Call(hwnd, emSetCue, 1, uintptr(unsafe.Pointer(u16(n.Placeholder))))
		}
		if n.Disabled {
			procEnableWindow.Call(hwnd, 0)
		}
		if sw == nil {
			h.editSeq++
			ctrl.editOrd = h.editSeq
			if n.Type == "search-command" && !n.Disabled {
				h.cmdFocus = hwnd
			}
		}
	case "img":
		if strings.HasPrefix(n.Src, "sf:") || n.Src == "" {
			return
		}
		ctrl.isImage = true
		ctrl.imgPath = n.Src
		hwnd, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(winBoxClassName))), 0,
			winChildStyle, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), parent, uintptr(cid), h.hInst, 0)
		ctrl.hwnd = hwnd
		*dst = append(*dst, ctrl)
		h.byHwnd[hwnd] = ctrl
		h.byID[cid] = ctrl
		if ctrl.nodeID > 0 {
			h.byNodeID[ctrl.nodeID] = ctrl
		}
		return
	case "textarea":
		hwnd, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("EDIT"))), uintptr(unsafe.Pointer(u16(winCRLF(n.Value)))),
			winChildStyle|wsTabStop|wsBorder|wsVScroll|esMultiline|esAutoVScroll|esWantReturn,
			uintptr(x), uintptr(y), uintptr(w), uintptr(ht), parent, uintptr(cid), h.hInst, 0)
		// A read-only multiline field must still allow scrolling and copying.
		if n.Disabled {
			procSendMessageW.Call(hwnd, emSetReadOnly, 1, 0)
		}
		if sw == nil {
			h.editSeq++
			ctrl.editOrd = h.editSeq
		}
	case "select":
		hwnd, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16("COMBOBOX"))), 0,
			winChildStyle|wsTabStop|wsVScroll|cbsDropdownList,
			uintptr(x), uintptr(y), uintptr(w), uintptr(max(ht, int32(dpi.scale(200)))), parent, uintptr(cid), h.hInst, 0)
		selIdx := -1
		for i, opt := range splitSelectOptions(n.Options) {
			procSendMessageW.Call(hwnd, cbAddString, 0, uintptr(unsafe.Pointer(u16(opt))))
			if opt == n.Value {
				selIdx = i
			}
		}
		if selIdx >= 0 {
			procSendMessageW.Call(hwnd, cbSetCurSel, uintptr(selIdx), 0)
		}
		if n.Disabled {
			procEnableWindow.Call(hwnd, 0)
		}
	case "progress", "canvas":
		ctrl.isProgress = n.Tag == "progress"
		if n.Tag == "canvas" {
			ctrl.scene = winCanvas(n.Value)
		}
		hwnd, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(winBoxClassName))), 0,
			winChildStyle, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), parent, uintptr(cid), h.hInst, 0)
		ctrl.hwnd = hwnd
		*dst = append(*dst, ctrl)
		h.byHwnd[hwnd] = ctrl
		h.byID[cid] = ctrl
		if ctrl.nodeID > 0 {
			h.byNodeID[ctrl.nodeID] = ctrl
		}
		return
	default:
		style := uintptr(winChildStyle | wsClipChildren)
		if n.Style.ScrollY {
			style |= wsVScroll
		}
		hwnd, _, _ = procCreateWindowExW.Call(0, uintptr(unsafe.Pointer(u16(winBoxClassName))), 0,
			style, uintptr(x), uintptr(y), uintptr(w), uintptr(ht), parent, uintptr(cid), h.hInst, 0)
		ctrl.hwnd = hwnd
		*dst = append(*dst, ctrl)
		h.byHwnd[hwnd] = ctrl
		h.byID[cid] = ctrl
		if ctrl.nodeID > 0 {
			h.byNodeID[ctrl.nodeID] = ctrl
		}
		// Secondary windows use a full mount in document order.
		if sw != nil && n.Overlay != "" {
			raiseWinOverlay(hwnd)
		}
		if rn != nil {
			for _, rc := range rn.Children {
				h.mountReconciled(hwnd, sw, rc, childBg, dst)
			}
		} else {
			for _, child := range n.Children {
				h.mountTree(hwnd, sw, child, childBg, dst)
			}
		}
		lowerWinStageCanvas(ctrl, *dst)
		if n.Style.ScrollY {
			h.setScrollRange(ctrl, n)
		}
		return
	}

	if hwnd != 0 {
		ctrl.hwnd = hwnd
		h.setControlFont(ctrl)
		*dst = append(*dst, ctrl)
		h.byHwnd[hwnd] = ctrl
		h.byID[cid] = ctrl
		if ctrl.nodeID > 0 {
			h.byNodeID[ctrl.nodeID] = ctrl
		}
	}
}

func winKeyName(vk uintptr) string {
	switch vk {
	case vkUp:
		return "up"
	case vkDown:
		return "down"
	case vkEscape:
		return "escape"
	case vkSpace:
		return "space"
	case vkReturn:
		return "enter"
	}
	if vk >= 'A' && vk <= 'Z' {
		return strings.ToLower(string(rune(vk)))
	}
	if vk >= '0' && vk <= '9' {
		return string(rune(vk))
	}
	return ""
}

func (c *winControl) inputAction(vk uintptr, modified bool) string {
	if c.node.Disabled || c.node.Tag != "input" {
		return ""
	}
	if vk == vkReturn {
		return c.events["submit"]
	}
	if !modified && (vk == vkUp || vk == vkDown || vk == vkEscape) {
		return c.events[winKeyName(vk)]
	}
	return ""
}

// Most IME keystrokes already arrive as VK_PROCESSKEY. A plain Return,
// arrow or Escape can still belong to the active composition.
func winComposing(hwnd uintptr) bool {
	const gcsCompStr = 0x0008
	ctx, _, _ := procImmGetContext.Call(hwnd)
	if ctx == 0 {
		return false
	}
	size, _, _ := procImmGetCompositionStringW.Call(ctx, gcsCompStr, 0, 0)
	procImmReleaseContext.Call(hwnd, ctx)
	return int32(size) > 0
}

func (h *winHost) handleKeyMsg(msg *winMsg) bool {
	if msg.message != wmKeyDown && msg.message != wmSysKeyDown {
		return false
	}
	// Field bindings apply even when there are no window shortcuts.
	inputKey := msg.wParam == vkReturn || msg.wParam == vkUp || msg.wParam == vkDown || msg.wParam == vkEscape
	if !inputKey && !h.host.hasKeyHandlers() {
		return false
	}
	focus, _, _ := procGetFocus.Call()
	if c := h.byHwnd[focus]; c != nil && (c.node.Tag == "input" || c.node.Tag == "textarea") {
		if !inputKey {
			return false
		}
		modified := msg.message == wmSysKeyDown || isDown(vkControl) || isDown(vkMenu) || isDown(vkShift)
		name := c.inputAction(msg.wParam, modified)
		if name == "" || h.inAction || winComposing(focus) {
			return false
		}
		h.inAction = true
		defer func() { h.inAction = false }()
		if !h.host.emitEvent(name, Event{Name: name, Value: readHwndText(focus)}) {
			return false
		}
		_ = h.rerender()
		return true
	}
	key := winKeyName(msg.wParam)
	if key == "" {
		return false
	}
	var mods []string
	if isDown(vkControl) {
		mods = append(mods, "ctrl")
	}
	if isDown(vkMenu) {
		mods = append(mods, "alt")
	}
	if isDown(vkShift) {
		mods = append(mods, "shift")
	}
	if len(mods) > 0 {
		key = strings.Join(mods, "+") + "+" + key
	}
	if !h.host.emitKey(key) {
		return false
	}
	_ = h.rerender()
	return true
}

func isDown(vk uintptr) bool {
	r, _, _ := procGetKeyState.Call(vk)
	return r&0x8000 != 0
}

func (h *winHost) setWindowTitle(title string) {
	if h.mainHwnd != 0 {
		procSetWindowTextW.Call(h.mainHwnd, uintptr(unsafe.Pointer(u16(title))))
	}
}

func (h *winHost) resizeWindow(w, ht float64) {
	h.width, h.height = w, ht
	if h.mainHwnd != 0 {
		width, height := h.dpi.outerSize(w, ht, len(h.cfg.menus) > 0)
		procSetWindowPos.Call(h.mainHwnd, 0, 0, 0, width, height, swpNoMove|swpNoZOrder|swpNoActivate)
		procRedrawWindow.Call(h.mainHwnd, 0, 0, 0x0185)
	}
}

func (h *winHost) copyText(text string) {
	r, _, _ := procOpenClipboard.Call(h.mainHwnd)
	if r == 0 {
		return
	}
	defer procCloseClipboard.Call()
	procEmptyClipboard.Call()
	u, err := syscall.UTF16FromString(text)
	if err != nil {
		return
	}
	size := uintptr(len(u) * 2)
	hMem, _, _ := procGlobalAlloc.Call(gmemMoveable, size)
	if hMem == 0 {
		return
	}
	ptr, _, _ := procGlobalLock.Call(hMem)
	if ptr == 0 {
		return
	}
	procRtlMoveMemory.Call(ptr, uintptr(unsafe.Pointer(&u[0])), size)
	procGlobalUnlock.Call(hMem)
	procSetClipboardData.Call(cfUnicodeText, hMem)
}

func (h *winHost) pasteText() string {
	r, _, _ := procOpenClipboard.Call(h.mainHwnd)
	if r == 0 {
		return ""
	}
	defer procCloseClipboard.Call()
	hData, _, _ := procGetClipboardData.Call(cfUnicodeText)
	if hData == 0 {
		return ""
	}
	bytesLen, _, _ := procGlobalSize.Call(hData)
	if bytesLen < 2 {
		return ""
	}
	if bytesLen > 4<<20 {
		bytesLen = 4 << 20
	}
	ptr, _, _ := procGlobalLock.Call(hData)
	if ptr == 0 {
		return ""
	}
	defer procGlobalUnlock.Call(hData)
	buf := make([]uint16, bytesLen/2)
	procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&buf[0])), ptr, uintptr(len(buf)*2))
	return syscall.UTF16ToString(buf)
}

func (h *winHost) showAlert(title, msg string) {
	procMessageBoxW.Call(h.mainHwnd, uintptr(unsafe.Pointer(u16(msg))), uintptr(unsafe.Pointer(u16(title))), mbOK|mbIconInfo)
}

func (h *winHost) showConfirm(title, msg string) bool {
	r, _, _ := procMessageBoxW.Call(h.mainHwnd, uintptr(unsafe.Pointer(u16(msg))), uintptr(unsafe.Pointer(u16(title))), mbOKCancel|mbIconQuestion)
	return int32(r) == idOK
}

func (h *winHost) pickFile(title string, _ bool) string {
	buf := make([]uint16, 4096)
	ofn := openFileNameW{
		lStructSize: uint32(unsafe.Sizeof(openFileNameW{})),
		hwndOwner:   h.mainHwnd,
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  u16(title),
		flags:       ofnFileMustExist | ofnPathMustExist,
	}
	r, _, _ := procGetOpenFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func (h *winHost) saveFile(title, defaultName string) string {
	buf := make([]uint16, 4096)
	if def, err := syscall.UTF16FromString(defaultName); err == nil && len(def) < len(buf) {
		copy(buf, def)
	}
	ofn := openFileNameW{
		lStructSize: uint32(unsafe.Sizeof(openFileNameW{})),
		hwndOwner:   h.mainHwnd,
		lpstrFile:   &buf[0],
		nMaxFile:    uint32(len(buf)),
		lpstrTitle:  u16(title),
		flags:       ofnOverwrite | ofnPathMustExist,
	}
	r, _, _ := procGetSaveFileNameW.Call(uintptr(unsafe.Pointer(&ofn)))
	if r == 0 {
		return ""
	}
	return syscall.UTF16ToString(buf)
}

func (h *winHost) applyDarkTitleBar(hwnd uintptr) {
	if hwnd == 0 {
		return
	}
	var val int32
	if h.dark {
		val = 1
	}
	r, _, _ := procDwmSetWindowAttribute.Call(hwnd, dwmwaUseImmersiveDarkMode, uintptr(unsafe.Pointer(&val)), unsafe.Sizeof(val))
	if r != 0 {
		procDwmSetWindowAttribute.Call(hwnd, dwmwaUseImmersiveDarkMode19, uintptr(unsafe.Pointer(&val)), unsafe.Sizeof(val))
	}
}

func (h *winHost) openSubWindow(spec *subWindowSpec) {
	if spec == nil || spec.width <= 0 || spec.height <= 0 {
		return
	}
	w, ht := h.dpi.outerSize(spec.width, spec.height, false)
	hwnd, _, _ := procCreateWindowExW.Call(
		0, uintptr(unsafe.Pointer(u16(winClassName))), uintptr(unsafe.Pointer(u16(spec.title))),
		wsOverlappedWindow|wsClipChildren, cwUseDefault, cwUseDefault,
		w, ht,
		0, 0, h.hInst, 0,
	)
	if hwnd == 0 {
		return
	}
	h.applyDarkTitleBar(hwnd)
	sw := &winSubWindow{handle: spec.handle, hwnd: hwnd, width: spec.width, height: spec.height, tpl: spec.tpl, data: spec.data}
	sw.dpi = h.dpi.initialDPI(hwnd, sw.width, sw.height, false)
	h.subWins = append(h.subWins, sw)
	h.renderSubWindow(sw)
	procShowWindow.Call(hwnd, swShow)
}

func (h *winHost) renderSubWindow(sw *winSubWindow) {
	rendered, err := renderTemplate(sw.tpl, sw.data)
	if err != nil {
		return
	}
	// An app update can share the same wake as a settings broadcast.
	// Reflow unchanged content without destroying native edit state.
	if sw.root != nil && sw.rendered == rendered && sw.dark == h.dark {
		if sw.fontScale != h.fontScale {
			h.reflowSubWindow(sw)
		}
		return
	}
	root, err := ParseHTML(rendered, h.dark)
	if err != nil || root == nil {
		return
	}
	sw.root, sw.rendered, sw.dark = root, rendered, h.dark
	h.layoutSubWindow(sw)
	h.clearControls(sw.ctrls)
	sw.ctrls = nil
	baseBg := h.defaultBg()
	if root.Style.Bg.Set && root.Style.Bg.A > 0.5 {
		baseBg = root.Style.Bg
	}
	h.mountTree(sw.hwnd, sw, root, baseBg, &sw.ctrls)
	procRedrawWindow.Call(sw.hwnd, 0, 0, 0x0185)
}

func (h *winHost) layoutSubWindow(sw *winSubWindow) {
	// GDI rounds to whole pixels. Never share cached logical measurements
	// between different monitor scales, even when the text is identical.
	if dpi := h.windowDPI(sw); dpi != h.dpi {
		SetTextMeasurer(winTextMeasurer{h, dpi})
		defer SetTextMeasurer(winTextMeasurer{h, h.dpi})
	}
	sw.fontScale = h.fontScale
	layoutViewport(sw.root, sw.width, sw.height, viewport{fontScale: h.fontScale})
}

func (h *winHost) reflowSubWindow(sw *winSubWindow) {
	// The mounted controls reference the nodes in sw.root. A viewport
	// change alone must not replace the native edits or their selection.
	h.layoutSubWindow(sw)
	h.refreshGeometry(sw.hwnd, sw.ctrls)
}

func (h *winHost) refreshGeometry(hwnd uintptr, controls []*winControl) {
	for _, c := range controls {
		h.positionControl(c)
		c.boxStyle = c.node.Style
		if c.font != 0 {
			h.setControlFont(c)
		}
		if c.node.Style.ScrollY {
			h.setScrollRange(c, c.node)
		}
	}
	procRedrawWindow.Call(hwnd, 0, 0, 0x0085) // INVALIDATE | ERASE | ALLCHILDREN
}

func (h *winHost) findSubByHwnd(hwnd uintptr) *winSubWindow {
	for _, sw := range h.subWins {
		if sw.hwnd == hwnd {
			return sw
		}
	}
	return nil
}

func (h *winHost) closeSubWindow(handle *Window) {
	for _, sw := range h.subWins {
		if sw.handle == handle && sw.hwnd != 0 {
			procDestroyWindow.Call(sw.hwnd)
			return
		}
	}
}

func (h *winHost) setSubWindowTitle(handle *Window, title string) {
	for _, sw := range h.subWins {
		if sw.handle == handle && sw.hwnd != 0 {
			procSetWindowTextW.Call(sw.hwnd, uintptr(unsafe.Pointer(u16(title))))
			return
		}
	}
}

func (h *winHost) detachSubWindow(sw *winSubWindow) {
	h.forgetControls(sw.ctrls)
	sw.ctrls = nil
	for i, cur := range h.subWins {
		if cur == sw {
			h.subWins = slices.Delete(h.subWins, i, i+1)
			break
		}
	}
}

func (h *winHost) handleCommand(wParam, lParam uintptr) {
	if h.inAction {
		return
	}
	id := uint16(wParam & 0xFFFF)
	code := uint16((wParam >> 16) & 0xFFFF)
	if lParam == 0 {
		if fn := h.menuActions[id]; fn != nil {
			h.inAction = true
			fn()
			_ = h.rerender()
			h.inAction = false
		}
		return
	}
	// Control notifications identify their sending HWND in lParam.
	c := h.byHwnd[lParam]
	if c == nil || c.id != id || c.node.Disabled {
		return
	}
	h.inAction = true
	defer func() { h.inAction = false }()
	switch c.node.Tag {
	case "button", "h1", "h2", "h3", "p", "span", "label":
		if code == bnClicked {
			if name, exists := c.events["click"]; exists {
				if h.host.emitEvent(name, Event{Name: name, Value: c.node.Value}) {
					_ = h.rerender()
				}
			}
		}
	case "checkbox", "toggle":
		if code == bnClicked {
			chk, _, _ := procSendMessageW.Call(lParam, bmGetCheck, 0, 0)
			for _, k := range []string{"toggle", "change"} {
				if name, exists := c.events[k]; exists {
					if h.host.emitEvent(name, Event{Name: name, Checked: chk == bstChecked}) {
						_ = h.rerender()
					}
				}
			}
		}
	case "input", "textarea":
		if code == enChange {
			if name, exists := c.events["change"]; exists {
				h.host.emitEvent(name, Event{Name: name, Value: readHwndText(lParam)})
			}
		}
	case "select":
		if code == cbnSelChange {
			idx, _, _ := procSendMessageW.Call(lParam, cbGetCurSel, 0, 0)
			if int32(idx) >= 0 {
				n, _, _ := procSendMessageW.Call(lParam, cbGetLBTextLen, idx, 0)
				buf := make([]uint16, n+1)
				procSendMessageW.Call(lParam, cbGetLBText, idx, uintptr(unsafe.Pointer(&buf[0])))
				if name, exists := c.events["change"]; exists {
					if h.host.emitEvent(name, Event{Name: name, Value: syscall.UTF16ToString(buf)}) {
						_ = h.rerender()
					}
				}
			}
		}
	}
}

// ScrollWindow moves existing child HWNDs. New and repositioned children
// still receive document coordinates from layout, so apply the same offset.
func (dpi winDPI) childY(parent *winControl, y float64) int32 {
	py := int32(dpi.scale(y))
	if parent != nil {
		py -= parent.scrollY
	}
	return py
}

func (h *winHost) scrollAncestor(hwnd uintptr) *winControl {
	for c := h.byHwnd[hwnd]; c != nil; c = c.parent {
		if c.node.Style.ScrollY {
			return c
		}
	}
	return nil
}

// Wheel messages may go to the focused window or bubble up from a child.
// WindowFromPoint takes a POINT by value, with signed screen coordinates.
func winWheelTarget(lParam uintptr) uintptr {
	x, y := uint32(int16(lParam)), uint32(int16(lParam>>16))
	if unsafe.Sizeof(uintptr(0)) == 4 {
		hwnd, _, _ := procWindowFromPoint.Call(uintptr(x), uintptr(y))
		return hwnd
	}
	hwnd, _, _ := procWindowFromPoint.Call(uintptr(uint64(x) | uint64(y)<<32))
	return hwnd
}

// The projector indexes each new tree by node pointer, even on a no-op diff.
// A child or anchor can also move without a patch to the container itself.
func (h *winHost) refreshScrollRanges(rn *ReconciledNode) {
	if rn.Node.Style.ScrollY {
		if c := h.byNodeID[rn.ID]; c != nil {
			c.node = rn.Node
			h.setScrollRange(c, rn.Node)
		}
	}
	for _, child := range rn.Children {
		h.refreshScrollRanges(child)
	}
}

func (h *winHost) setScrollRange(c *winControl, n *Node) {
	var end float64
	for _, child := range n.Children {
		if child != nil && !child.Style.Hidden {
			end = max(end, child.Y+child.H)
		}
	}
	dpi := h.windowDPI(c.subWin)
	docH, pageH := int32(dpi.scale(end+n.Style.PadBottom)), max(1, int32(dpi.scale(n.H)))
	pos := c.scrollY
	if top, ok := h.lists.offset(n); ok {
		pos = int32(dpi.scale(top) + 0.5)
	}
	if docH == c.docH && pageH == c.pageH && pos == c.scrollY {
		return
	}
	c.docH, c.pageH = docH, pageH
	si := scrollInfo{fMask: sifRange | sifPage | sifPos, nMax: max(0, docH-1), nPage: uint32(pageH), nPos: pos}
	h.applyScroll(c, si)
}

func (h *winHost) handleVScroll(c *winControl, code uint16, wheelDelta int16) {
	if c == nil || c.node.Disabled || !c.node.Style.ScrollY {
		return
	}
	si := scrollInfo{cbSize: uint32(unsafe.Sizeof(scrollInfo{})), fMask: sifAll}
	procGetScrollInfo.Call(c.hwnd, sbVert, uintptr(unsafe.Pointer(&si)))
	if wheelDelta != 0 {
		si.nPos -= int32(wheelDelta) / 2
	} else {
		switch code {
		case sbLineUp:
			si.nPos -= 30
		case sbLineDown:
			si.nPos += 30
		case sbPageUp:
			si.nPos -= int32(si.nPage)
		case sbPageDown:
			si.nPos += int32(si.nPage)
		case sbThumbPosition, sbThumbTrack:
			si.nPos = si.nTrackPos
		case sbTop:
			si.nPos = 0
		case sbBottom:
			si.nPos = si.nMax
		default:
			return
		}
	}
	si.fMask = sifPos
	h.applyScroll(c, si)
}

func (h *winHost) applyScroll(c *winControl, si scrollInfo) {
	si.cbSize = uint32(unsafe.Sizeof(si))
	si.nPos = max(0, min(si.nPos, si.nMax-int32(si.nPage)+1))
	procSetScrollInfo.Call(c.hwnd, sbVert, uintptr(unsafe.Pointer(&si)), 1)
	dy := c.scrollY - si.nPos
	if dy == 0 {
		return
	}
	c.scrollY = si.nPos
	procScrollWindow.Call(c.hwnd, 0, uintptr(int64(dy)), 0, 0)
	// Record every offset, including wheel input arriving before our message.
	changed := h.lists.scroll(c.node, float64(c.scrollY)*96/float64(h.windowDPI(c.subWin)))
	if (changed || c.events["scroll"] != "") && !c.scrollPending {
		// Defer reconciliation until the native scroll or range update completes.
		ok, _, _ := procPostMessageW.Call(c.hwnd, wmScrollEvent, 0, 0)
		c.scrollPending = ok != 0
	}
}

func (h *winHost) deliverScroll(hwnd uintptr) {
	c := h.byHwnd[hwnd]
	if c == nil || !c.scrollPending {
		return
	}
	c.scrollPending = false
	if c.node.Disabled || h.inAction {
		return
	}
	if h.lists.managed(c.node) {
		// Reuse layout and leave unrelated secondary windows untouched.
		prev := h.rec.Prev()
		if prev == nil {
			return
		}
		root := h.lists.reproject(prev.Node)
		if root == prev.Node { // Another list's pending message already updated this one.
			return
		}
		h.inAction = true
		defer func() { h.inAction = false }()
		ops, rn := h.rec.Reconcile(root)
		h.root = root
		h.applyWinOps(ops, rn)
		return
	}
	name := c.events["scroll"]
	if name == "" {
		return
	}
	top := int(int64(c.scrollY) * 96 / int64(h.windowDPI(c.subWin)))
	if c.scrollTop == top {
		return
	}
	c.scrollTop = top
	h.inAction = true
	defer func() { h.inAction = false }()
	if h.host.emitEvent(name, Event{Name: name, Value: strconv.Itoa(top)}) {
		_ = h.rerender()
	}
}

type winPointerDrag struct {
	drop             dropGesture
	control          *winControl
	axis, name, last string
	origin           float64
	start            int32
}

// A grip may have a child HWND that paints the decorative line.
func (h *winHost) pointerTarget(hwnd uintptr) *winControl {
	for c := h.byHwnd[hwnd]; c != nil; c = c.parent {
		if splitAxis(c.node) != "" || c.subWin == nil && dropEnabled(c.node) {
			return c
		}
	}
	return nil
}

func (h *winHost) logicalPoint(pos winPoint) (float64, float64) {
	return float64(pos.x) * 96 / float64(h.dpi), float64(pos.y) * 96 / float64(h.dpi)
}

func (h *winHost) startPointer(c *winControl, pos winPoint) {
	if dropEnabled(c.node) {
		h.drag = winPointerDrag{control: c}
		x, y := h.logicalPoint(pos)
		h.drag.drop.begin(c.node, x, y)
		return
	}
	axis := splitAxis(c.node)
	origin, start := c.node.X, pos.x
	if axis == "y" {
		origin, start = c.node.Y, pos.y
	}
	h.drag = winPointerDrag{control: c, axis: axis, name: c.events["drag"], origin: origin, start: start, last: dragValue(origin, 0)}
}

func (h *winHost) movePointer(pos winPoint, release bool) {
	d := &h.drag
	c := d.control
	if c == nil || h.inAction || h.byHwnd[c.hwnd] != c {
		return
	}
	if dragSource(c.node) {
		x, y := h.logicalPoint(pos)
		h.sendPointer(d.drop.update(h.root, c.node, x, y, release))
		return
	}
	if splitAxis(c.node) != d.axis || c.events["drag"] != d.name {
		return
	}
	screen := pos.x
	if d.axis == "y" {
		screen = pos.y
	}
	value := dragValue(d.origin, (float64(screen)-float64(d.start))*96/float64(h.windowDPI(c.subWin)))
	if d.last == value {
		return
	}
	d.last = value
	h.sendPointer(Event{Name: d.name, Value: value})
}

func (h *winHost) sendPointer(ev Event) {
	if h.inAction || h.closed || ev.Name == "" {
		return
	}
	h.inAction = true
	defer func() { h.inAction = false }()
	if h.host.emitEvent(ev.Name, ev) {
		_ = h.rerender()
	}
}

func (h *winHost) releasePointer() {
	c := h.drag.control
	if c == nil {
		return
	}
	h.drag = winPointerDrag{}
	// Capture may have been transferred to a menu or another control.
	if owner, _, _ := procGetCapture.Call(); owner == c.hwnd {
		procReleaseCapture.Call()
	}
}

func (h *winHost) cancelPointer() {
	ev := h.drag.drop.cancel()
	h.releasePointer()
	h.sendPointer(ev)
}

// Split uses stable screen deltas. Drops need coordinates relative to
// the client area of the main window, excluding the native title and menu.
func (h *winHost) cursorPosition(c *winControl) (winPoint, bool) {
	var p winPoint
	ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&p)))
	if ok != 0 && dragSource(c.node) {
		ok, _, _ = procScreenToClient.Call(h.mainHwnd, uintptr(unsafe.Pointer(&p)))
	}
	return p, ok != 0
}

func winCanvas(value string) *canvas.Scene {
	scene, err := canvas.Decode(value)
	if err != nil {
		return nil
	}
	return &scene
}

// The client rect is in device pixels, so Fit already includes DPI scaling.
// Use a DC brush for arbitrary scene colors to avoid growing the host cache.
func drawWinCanvas(dc uintptr, scene *canvas.Scene, w, h float64) {
	scale, ox, oy := scene.Fit(w, h)
	if scale <= 0 || len(scene.Ops) == 0 {
		return
	}
	state, _, _ := procSaveDC.Call(dc)
	if state == 0 {
		return
	}
	defer procRestoreDC.Call(dc, state)
	const dcBrush, nullPen = 18, 8
	brush, _, _ := procGetStockObject.Call(dcBrush)
	noOutline, _, _ := procGetStockObject.Call(nullPen)
	procSelectObject.Call(dc, brush)
	procSelectObject.Call(dc, noOutline)
	px := func(x int) int32 { return int32(ox + float64(x)*scale + 0.5) }
	py := func(y int) int32 { return int32(oy + float64(y)*scale + 0.5) }
	for _, op := range scene.Ops {
		color := uintptr(op.RGB>>16 | op.RGB&0xff00 | (op.RGB&0xff)<<16)
		x, y := px(op.X), py(op.Y)
		if op.Kind == 'L' {
			width := max(1, int(scale*float64(op.Width)+0.5))
			pen, _, _ := procCreatePen.Call(psSolid, uintptr(width), color)
			if pen == 0 {
				continue
			}
			procSelectObject.Call(dc, pen)
			procMoveToEx.Call(dc, uintptr(x), uintptr(y), 0)
			procLineTo.Call(dc, uintptr(px(op.A)), uintptr(py(op.B)))
			procSelectObject.Call(dc, noOutline)
			procDeleteObject.Call(pen)
			continue
		}
		procSetDCBrushColor.Call(dc, color)
		right, bottom := max(x+1, px(op.X+op.A)), max(y+1, py(op.Y+op.B))
		if op.Kind == 'R' {
			rect := winRect{left: x, top: y, right: right, bottom: bottom}
			procFillRect.Call(dc, uintptr(unsafe.Pointer(&rect)), brush)
		} else {
			procEllipse.Call(dc, uintptr(x), uintptr(y), uintptr(right), uintptr(bottom))
		}
	}
}

func (h *winHost) changeDPI(hwnd uintptr, dpi winDPI, rect winRect) {
	sw := h.findSubByHwnd(hwnd)
	if dpi <= 0 || (hwnd != h.mainHwnd && sw == nil) {
		return
	}
	old := h.windowDPI(sw)
	controls := h.ctrls
	if sw == nil {
		h.dpi = dpi
	} else {
		sw.dpi = dpi
		controls = sw.ctrls
	}
	// ScrollWindow stores physical offsets. Convert these before any patch
	// positions children, and force a native range refresh even if the
	// physical document and page sizes happen to remain unchanged.
	for _, c := range controls {
		if c.node.Style.ScrollY && old > 0 {
			c.scrollY = int32((int64(c.scrollY)*int64(dpi) + int64(old)/2) / int64(old))
			c.pageH = -1
		}
	}
	SetTextMeasurer(winTextMeasurer{h, h.dpi})
	if rect.right > rect.left && rect.bottom > rect.top {
		h.sizing = hwnd
		procSetWindowPos.Call(hwnd, 0, uintptr(rect.left), uintptr(rect.top),
			uintptr(rect.right-rect.left), uintptr(rect.bottom-rect.top), swpNoZOrder|swpNoActivate)
		h.sizing = 0
	}
	// SetWindowPos need not issue WM_SIZE if the pixel size was unchanged.
	h.sizeChanged(hwnd, true)
	h.pruneFonts()
}

func (h *winHost) sizeChanged(hwnd uintptr, dpiChanged bool) {
	sw := h.findSubByHwnd(hwnd)
	if hwnd != h.mainHwnd && sw == nil {
		return
	}
	var rc winRect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
	dpi := float64(h.windowDPI(sw))
	w, ht := float64(rc.right-rc.left)*96/dpi, float64(rc.bottom-rc.top)*96/dpi
	// Minimized windows have no client rect. Keep their logical size but
	// still update DPI-dependent child state for a later restore.
	if w > 0 && ht > 0 {
		if sw != nil {
			sw.width, sw.height = w, ht
		} else {
			h.width, h.height = w, ht
		}
	} else if !dpiChanged {
		return
	}
	if sw != nil {
		h.reflowSubWindow(sw)
		return
	}
	_ = h.renderMain()
	if dpiChanged {
		// A DPI-only change can produce zero logical patches.
		h.refreshGeometry(hwnd, h.ctrls)
	}
}

func winWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	h := activeWinHost
	if h == nil {
		r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
		return r
	}
	switch msg {
	case wmSetCursor:
		if c := h.pointerTarget(hwnd); c != nil {
			cursor := uintptr(idcSizeWE)
			if splitAxis(c.node) == "y" {
				cursor = idcSizeNS
			} else if dropEnabled(c.node) {
				cursor = idcSizeAll
			}
			if handle, _, _ := procLoadCursorW.Call(0, cursor); handle != 0 {
				procSetCursor.Call(handle)
				return 1
			}
		}
	case wmLButtonDown:
		if c := h.pointerTarget(hwnd); c != nil && !h.inAction {
			if pos, ok := h.cursorPosition(c); ok {
				procSetCapture.Call(c.hwnd)
				if owner, _, _ := procGetCapture.Call(); owner == c.hwnd {
					h.startPointer(c, pos)
				}
			}
			return 0
		}
	case wmMouseMove:
		if c := h.drag.control; c != nil && c.hwnd == hwnd {
			const mkLButton = 1
			if wParam&mkLButton == 0 {
				h.cancelPointer()
			} else if pos, ok := h.cursorPosition(c); ok {
				h.movePointer(pos, false)
			} else {
				h.cancelPointer()
			}
			return 0
		}
	case wmCaptureChanged:
		if c := h.drag.control; c != nil && c.hwnd == hwnd {
			h.cancelPointer()
		}
	case wmCancelMode:
		h.cancelPointer()
	case wmActivateApp:
		if wParam == 0 {
			h.cancelPointer()
		}
		// Windows broadcasts to each top-level window on the UI thread.
		if hwnd == h.mainHwnd && !h.closed {
			h.life.setActive(h.host, wParam != 0)
		}
		return 0
	case wmSettingChange, wmThemeChanged:
		// Avoid re-entering layout during synchronous system broadcasts.
		if hwnd == h.mainHwnd && !h.closed && !h.settingsDue {
			h.settingsDue = true
			h.wake()
		}
	case wmWake:
		h.processPending()
		return 0
	case wmContextMenu:
		// BUTTON forwards both right clicks and keyboard requests to its
		// parent. wParam identifies the original control, not the container.
		c := h.byHwnd[wParam]
		if c != nil && c.node.Tag == "button" && !c.node.Disabled && !h.inAction {
			if name := c.events["contextmenu"]; name != "" {
				h.inAction = true
				// Leave the previous editor so Escape can dismiss the menu.
				procSetFocus.Call(wParam)
				if h.host.emitEvent(name, Event{Name: name, Value: c.node.Value}) {
					_ = h.rerender()
				}
				h.inAction = false
				return 0
			}
		}
	case wmCommand:
		h.handleCommand(wParam, lParam)
		return 0
	case wmVScroll:
		if lParam == 0 {
			h.handleVScroll(h.byHwnd[hwnd], uint16(wParam), 0)
		}
		return 0
	case wmMouseWheel:
		if delta := int16(wParam >> 16); delta != 0 {
			h.handleVScroll(h.scrollAncestor(winWheelTarget(lParam)), 0, delta)
		}
		return 0
	case wmScrollEvent:
		h.deliverScroll(hwnd)
		return 0
	case wmGetMinMaxInfo:
		if hwnd == h.mainHwnd && (h.cfg.minWidth > 0 || h.cfg.minHeight > 0) {
			var mmi winMinMaxInfo
			procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&mmi)), lParam, unsafe.Sizeof(mmi))
			mmi.minTrackSize.x = int32(h.dpi.scale(h.cfg.minWidth))
			mmi.minTrackSize.y = int32(h.dpi.scale(h.cfg.minHeight))
			procRtlMoveMemory.Call(lParam, uintptr(unsafe.Pointer(&mmi)), unsafe.Sizeof(mmi))
			return 0
		}
	case wmDPIChanged:
		if !h.closed && lParam != 0 {
			var rect winRect
			procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&rect)), lParam, unsafe.Sizeof(rect))
			h.changeDPI(hwnd, winDPI(uint16(wParam)), rect)
		}
		return 0
	case wmSize:
		if hwnd != h.sizing && !h.closed {
			h.sizeChanged(hwnd, false)
		}
		return 0
	case wmEraseBkgnd:
		if hwnd == h.mainHwnd || h.findSubByHwnd(hwnd) != nil {
			var rc winRect
			procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
			bg := h.defaultBg()
			if hwnd == h.mainHwnd && h.root != nil && h.root.Style.Bg.Set && h.root.Style.Bg.A > 0.5 {
				bg = h.root.Style.Bg
			}
			procFillRect.Call(wParam, uintptr(unsafe.Pointer(&rc)), h.getBrush(bg))
			return 1
		}
		if _, ok := h.byHwnd[hwnd]; ok {
			return 1
		}
	case wmDrawItem:
		var dis drawItemStruct
		procRtlMoveMemory.Call(uintptr(unsafe.Pointer(&dis)), lParam, unsafe.Sizeof(dis))
		if c, ok := h.byHwnd[dis.hwndItem]; ok && c.isOwner {
			// Fill parent background behind rounded button corners.
			procFillRect.Call(dis.hDC, uintptr(unsafe.Pointer(&dis.rcItem)), h.getBrush(c.parentBg))
			dpi := h.windowDPI(c.subWin)
			s := c.boxStyle
			bg := s.Bg
			if dis.itemState&odsSelected != 0 {
				bg.R *= 0.85
				bg.G *= 0.85
				bg.B *= 0.85
			} else if dis.itemState&odsDisabled != 0 {
				bg.R = bg.R*0.6 + c.parentBg.R*0.4
				bg.G = bg.G*0.6 + c.parentBg.G*0.4
				bg.B = bg.B*0.6 + c.parentBg.B*0.4
			}
			brush := h.getBrush(bg)
			var pen uintptr
			if s.BorderWidth > 0 {
				bc := s.BorderColor
				if !bc.Set {
					bc = Color{0.886, 0.910, 0.941, 1, true}
				}
				pen, _, _ = procCreatePen.Call(psSolid, uintptr(int32(max(1, dpi.scale(s.BorderWidth)))), rgbRef(bc))
			} else {
				pen, _, _ = procCreatePen.Call(psNull, 0, 0)
			}
			oldB, _, _ := procSelectObject.Call(dis.hDC, brush)
			oldP, _, _ := procSelectObject.Call(dis.hDC, pen)
			r := s.Radius
			if r == 0 {
				r = 6
			}
			rad := uintptr(int32(dpi.scale(r) * 2))
			procRoundRect.Call(dis.hDC, uintptr(dis.rcItem.left), uintptr(dis.rcItem.top), uintptr(dis.rcItem.right), uintptr(dis.rcItem.bottom), rad, rad)
			procSelectObject.Call(dis.hDC, oldB)
			procSelectObject.Call(dis.hDC, oldP)
			procDeleteObject.Call(pen)

			fg := s.TextColor
			if !fg.Set {
				fg = Color{1, 1, 1, 1, true}
			}
			font := h.getFont(dpi, s.FontSize, s.FontWeight, s.Mono)
			oldF, _, _ := procSelectObject.Call(dis.hDC, font)
			procSetBkMode.Call(dis.hDC, transparentMode)
			procSetTextColor.Call(dis.hDC, rgbRef(fg))
			procDrawTextW.Call(dis.hDC, uintptr(unsafe.Pointer(u16(c.node.Text))), ^uintptr(0),
				uintptr(unsafe.Pointer(&dis.rcItem)), dtCenter|dtVCenter|dtSingleLine)
			procSelectObject.Call(dis.hDC, oldF)
			return 1
		}
	case wmLButtonUp:
		if c := h.drag.control; c != nil && c.hwnd == hwnd {
			if pos, ok := h.cursorPosition(c); ok {
				h.movePointer(pos, true)
				h.releasePointer()
			} else {
				h.cancelPointer()
			}
			return 0
		}
		if c, ok := h.byHwnd[hwnd]; ok && !c.node.Disabled && !h.inAction {
			if name, exists := c.events["click"]; exists && name != "" {
				h.inAction = true
				if h.host.emitEvent(name, Event{Name: name, Value: c.node.Value}) {
					_ = h.rerender()
				}
				h.inAction = false
				return 0
			}
		}
	case wmPaint:
		if c, ok := h.byHwnd[hwnd]; ok {
			var ps paintStruct
			hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
			var rc winRect
			procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&rc)))
			// Always fill parent background first so rounded corners blend cleanly.
			procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), h.getBrush(c.parentBg))
			dpi := h.windowDPI(c.subWin)
			s := c.boxStyle
			if c.isProgress {
				track := s.Bg
				if !track.Set {
					if h.dark {
						track = Color{0.200, 0.255, 0.333, 1, true}
					} else {
						track = Color{0.886, 0.910, 0.941, 1, true}
					}
				}
				fill := s.TextColor
				if !fill.Set {
					fill = Color{0.145, 0.388, 0.922, 1, true}
				}
				rad := uintptr(max(0, rc.bottom-rc.top))
				nullPen, _, _ := procCreatePen.Call(psNull, 0, 0)
				oldP, _, _ := procSelectObject.Call(hdc, nullPen)
				oldB, _, _ := procSelectObject.Call(hdc, h.getBrush(track))
				procRoundRect.Call(hdc, uintptr(rc.left), uintptr(rc.top), uintptr(rc.right), uintptr(rc.bottom), rad, rad)
				frac := max(0, min(1, c.node.Progress/100.0))
				fillW := int32(float64(rc.right-rc.left) * frac)
				if fillW > 0 {
					procSelectObject.Call(hdc, h.getBrush(fill))
					procRoundRect.Call(hdc, uintptr(rc.left), uintptr(rc.top), uintptr(rc.left+fillW), uintptr(rc.bottom), rad, rad)
				}
				procSelectObject.Call(hdc, oldB)
				procSelectObject.Call(hdc, oldP)
				procDeleteObject.Call(nullPen)
				procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
				return 0
			}
			if c.isImage {
				bm := h.getBitmap(c.imgPath, c.parentBg)
				if bm.hbmp != 0 && bm.w > 0 && bm.h > 0 {
					dstW := float64(rc.right - rc.left)
					dstH := float64(rc.bottom - rc.top)
					scale := min(dstW/float64(bm.w), dstH/float64(bm.h))
					drawW := int32(float64(bm.w) * scale)
					drawH := int32(float64(bm.h) * scale)
					drawX := rc.left + (rc.right-rc.left-drawW)/2
					drawY := rc.top + (rc.bottom-rc.top-drawH)/2
					memDC, _, _ := procCreateCompatibleDC.Call(hdc)
					oldBmp, _, _ := procSelectObject.Call(memDC, bm.hbmp)
					procSetStretchBltMode.Call(hdc, halftoneMode)
					procStretchBlt.Call(hdc, uintptr(drawX), uintptr(drawY), uintptr(drawW), uintptr(drawH),
						memDC, 0, 0, uintptr(bm.w), uintptr(bm.h), srccopy)
					procSelectObject.Call(memDC, oldBmp)
					procDeleteDC.Call(memDC)
				}
				procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
				return 0
			}
			if s.Bg.Set || s.BorderWidth > 0 {
				var brush, pen uintptr
				if s.Bg.Set && s.Bg.A > 0.01 {
					brush = h.getBrush(s.Bg)
				} else {
					brush = h.getBrush(c.parentBg)
				}
				if s.BorderWidth > 0 {
					bc := s.BorderColor
					if !bc.Set {
						bc = Color{0.886, 0.910, 0.941, 1, true}
					}
					pen, _, _ = procCreatePen.Call(psSolid, uintptr(int32(max(1, dpi.scale(s.BorderWidth)))), rgbRef(bc))
				} else {
					pen, _, _ = procCreatePen.Call(psNull, 0, 0)
				}
				oldB, _, _ := procSelectObject.Call(hdc, brush)
				oldP, _, _ := procSelectObject.Call(hdc, pen)
				if s.Radius > 0 {
					r := s.Radius
					maxR := float64(rc.bottom-rc.top) / 2
					if dpi.scale(r) > maxR {
						r = maxR * 96.0 / float64(dpi)
					}
					rad := uintptr(int32(dpi.scale(r) * 2))
					procRoundRect.Call(hdc, uintptr(rc.left), uintptr(rc.top), uintptr(rc.right), uintptr(rc.bottom), rad, rad)
				} else {
					procFillRect.Call(hdc, uintptr(unsafe.Pointer(&rc)), brush)
				}
				procSelectObject.Call(hdc, oldB)
				procSelectObject.Call(hdc, oldP)
				procDeleteObject.Call(pen)
			}
			if c.scene != nil {
				drawWinCanvas(hdc, c.scene, float64(rc.right), float64(rc.bottom))
			}
			if c.isBadge && c.node.Text != "" {
				font := h.getFont(dpi, s.FontSize, s.FontWeight, s.Mono)
				oldF, _, _ := procSelectObject.Call(hdc, font)
				procSetBkMode.Call(hdc, transparentMode)
				procSetTextColor.Call(hdc, c.textRGB)
				procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(u16(c.node.Text))), ^uintptr(0),
					uintptr(unsafe.Pointer(&rc)), dtCenter|dtVCenter|dtSingleLine)
				procSelectObject.Call(hdc, oldF)
			}
			procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
			return 0
		}
	case wmCtlColorStatic, wmCtlColorBtn:
		if c, ok := h.byHwnd[lParam]; ok {
			procSetTextColor.Call(wParam, c.textRGB)
			procSetBkMode.Call(wParam, transparentMode)
			if c.bgBrush != 0 && c.boxStyle.Bg.Set {
				procSetBkColor.Call(wParam, rgbRef(c.boxStyle.Bg))
				return c.bgBrush
			}
			procSetBkColor.Call(wParam, rgbRef(c.parentBg))
			return h.getBrush(c.parentBg)
		}
	case wmCtlColorEdit, wmCtlColorList:
		if c, ok := h.byHwnd[lParam]; ok {
			procSetTextColor.Call(wParam, c.textRGB)
			if c.bgBrush != 0 && c.boxStyle.Bg.Set {
				procSetBkColor.Call(wParam, rgbRef(c.boxStyle.Bg))
				return c.bgBrush
			}
			if h.dark {
				bg := Color{0.118, 0.161, 0.231, 1, true}
				procSetBkColor.Call(wParam, rgbRef(bg))
				return h.getBrush(bg)
			}
		}
		if msg == wmCtlColorList && h.dark {
			fg := Color{0.945, 0.961, 0.976, 1, true}
			bg := Color{0.118, 0.161, 0.231, 1, true}
			procSetTextColor.Call(wParam, rgbRef(fg))
			procSetBkColor.Call(wParam, rgbRef(bg))
			return h.getBrush(bg)
		}
	case wmDropFiles:
		if h.host.hasDropHandler() {
			count, _, _ := procDragQueryFileW.Call(wParam, 0xFFFFFFFF, 0, 0)
			paths := make([]string, 0, count)
			for i := uintptr(0); i < count; i++ {
				n, _, _ := procDragQueryFileW.Call(wParam, i, 0, 0)
				buf := make([]uint16, n+1)
				procDragQueryFileW.Call(wParam, i, uintptr(unsafe.Pointer(&buf[0])), n+1)
				if p := syscall.UTF16ToString(buf); p != "" {
					paths = append(paths, p)
				}
			}
			procDragFinish.Call(wParam)
			if h.host.emitDrop(paths) {
				_ = h.rerender()
			}
			return 0
		}
	case wmClose:
		procDestroyWindow.Call(hwnd)
		return 0
	case wmDestroy:
		// Both WM_CLOSE and a programmatic Window.Close reach WM_DESTROY.
		if sw := h.findSubByHwnd(hwnd); sw != nil {
			h.detachSubWindow(sw)
		}
		if c := h.drag.control; c != nil && c.hwnd == hwnd {
			h.releasePointer()
		}
		if hwnd == h.mainHwnd {
			h.closed = true
			procPostQuitMessage.Call(0)
			return 0
		}
	}
	r, _, _ := procDefWindowProcW.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}
