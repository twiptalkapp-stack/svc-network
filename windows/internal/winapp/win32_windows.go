//go:build windows

package winapp

import (
	"runtime"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user32   = windows.NewLazySystemDLL("user32.dll")
	kernel32 = windows.NewLazySystemDLL("kernel32.dll")
	gdi32    = windows.NewLazySystemDLL("gdi32.dll")

	procRegisterClassExW       = user32.NewProc("RegisterClassExW")
	procCreateWindowExW        = user32.NewProc("CreateWindowExW")
	procDefWindowProcW         = user32.NewProc("DefWindowProcW")
	procGetMessageW            = user32.NewProc("GetMessageW")
	procTranslateMessage       = user32.NewProc("TranslateMessage")
	procDispatchMessageW       = user32.NewProc("DispatchMessageW")
	procPostQuitMessage        = user32.NewProc("PostQuitMessage")
	procShowWindow             = user32.NewProc("ShowWindow")
	procUpdateWindow           = user32.NewProc("UpdateWindow")
	procSendMessageW           = user32.NewProc("SendMessageW")
	procPostMessageW           = user32.NewProc("PostMessageW")
	procSetWindowTextW         = user32.NewProc("SetWindowTextW")
	procGetWindowTextW         = user32.NewProc("GetWindowTextW")
	procEnableWindow           = user32.NewProc("EnableWindow")
	procSetTimer               = user32.NewProc("SetTimer")
	procKillTimer              = user32.NewProc("KillTimer")
	procMessageBoxW            = user32.NewProc("MessageBoxW")
	procLoadCursorW            = user32.NewProc("LoadCursorW")
	procGetClientRect          = user32.NewProc("GetClientRect")
	procMoveWindow             = user32.NewProc("MoveWindow")
	procSetWindowLongPtrW      = user32.NewProc("SetWindowLongPtrW")
	procGetWindowLongPtrW      = user32.NewProc("GetWindowLongPtrW")
	procSetProcessDPIAwareness = user32.NewProc("SetProcessDpiAwarenessContext")
	procGetModuleHandleW       = kernel32.NewProc("GetModuleHandleW")
	procCreateFontW            = gdi32.NewProc("CreateFontW")
)

const (
	wsOverlappedWindow = 0x00CF0000
	wsChild            = 0x40000000
	wsVisible          = 0x10000000
	wsTabStop          = 0x00010000
	wsBorder           = 0x00800000
	wsVScroll          = 0x00200000
	wsExClientEdge     = 0x00000200

	esMultiline   = 0x0004
	esAutovscroll = 0x0040
	esReadonly    = 0x0800

	cbsDropDownList = 0x0003
	bsPushButton    = 0x00000000
	bsAutoCheckbox  = 0x00000003

	ssLeft = 0x00000000

	wmDestroy = 0x0002
	wmSize    = 0x0005
	wmClose   = 0x0010
	wmCommand = 0x0111
	wmTimer   = 0x0113
	wmSetFont = 0x0030

	wmAppRefresh = 0x8001

	swShow = 5

	mbYesNo        = 0x00000004
	mbIconQuestion = 0x00000020
	mbIconError    = 0x00000010
	idYes          = 6

	cbAddString  = 0x0143
	cbSetCurSel  = 0x014E
	cbGetCurSel  = 0x0147
	cbnSelChange = 1

	bmSetCheck = 0x00F1
	bmGetCheck = 0x00F0
	bstChecked = 1

	emSetSel       = 0x00B1
	emSetLimitText = 0x00C5

	bnClicked = 0

	gwlpUserData = ^uintptr(19) // GWLP_USERDATA (-20)

	colorWindow = 5
	idcArrow    = 32512

	fwNormal = 400
	fwBold   = 700

	defaultCharset   = 1
	cleartypeQuality = 5
	defaultPitch     = 0
)

type wndClassEx struct {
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

type msgStruct struct {
	hwnd     uintptr
	message  uint32
	wParam   uintptr
	lParam   uintptr
	time     uint32
	pt       point
	lPrivate uint32
}

type point struct {
	x int32
	y int32
}

type rect struct {
	left, top, right, bottom int32
}

func utf16Ptr(s string) *uint16 {
	p, err := windows.UTF16PtrFromString(s)
	if err != nil {
		return nil
	}
	return p
}

func registerClass(className string, wndProc uintptr, hInstance uintptr) error {
	classPtr := utf16Ptr(className)
	cls := wndClassEx{
		cbSize:        uint32(unsafe.Sizeof(wndClassEx{})),
		style:         0x0002 | 0x0001, // CS_HREDRAW | CS_VREDRAW
		lpfnWndProc:   wndProc,
		hInstance:     hInstance,
		hCursor:       loadCursor(0, idcArrow),
		hbrBackground: colorWindow + 1,
		lpszClassName: classPtr,
	}
	r, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&cls)))
	runtime.KeepAlive(&cls)
	runtime.KeepAlive(classPtr)
	if r == 0 {
		return err
	}
	return nil
}

func loadCursor(instance uintptr, name uintptr) uintptr {
	r, _, _ := procLoadCursorW.Call(instance, name)
	return r
}

func moduleHandle() uintptr {
	r, _, _ := procGetModuleHandleW.Call(0)
	return r
}

func createWindowEx(exStyle uint32, className, title string, style uint32, x, y, w, h int32, parent, menu, instance uintptr) uintptr {
	cn := utf16Ptr(className)
	tt := utf16Ptr(title)
	r, _, _ := procCreateWindowExW.Call(
		uintptr(exStyle),
		uintptr(unsafe.Pointer(cn)),
		uintptr(unsafe.Pointer(tt)),
		uintptr(style),
		uintptr(x), uintptr(y), uintptr(w), uintptr(h),
		parent, menu, instance, 0,
	)
	runtime.KeepAlive(cn)
	runtime.KeepAlive(tt)
	return r
}

func defWindowProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	r, _, _ := procDefWindowProcW.Call(hwnd, msg, wparam, lparam)
	return r
}

func sendMessage(hwnd, msg, wparam, lparam uintptr) uintptr {
	r, _, _ := procSendMessageW.Call(hwnd, msg, wparam, lparam)
	return r
}

func postMessage(hwnd, msg, wparam, lparam uintptr) {
	procPostMessageW.Call(hwnd, msg, wparam, lparam)
}

func setWindowText(hwnd uintptr, s string) {
	p := utf16Ptr(s)
	procSetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}

func getWindowText(hwnd uintptr) string {
	buf := make([]uint16, 2048)
	procGetWindowTextW.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	runtime.KeepAlive(buf)
	return windows.UTF16ToString(buf)
}

func enableWindow(hwnd uintptr, enabled bool) {
	v := uintptr(0)
	if enabled {
		v = 1
	}
	procEnableWindow.Call(hwnd, v)
}

func setTimer(hwnd uintptr, id uintptr, ms uint32) {
	procSetTimer.Call(hwnd, id, uintptr(ms), 0)
}

func killTimer(hwnd uintptr, id uintptr) {
	procKillTimer.Call(hwnd, id)
}

func messageBox(hwnd uintptr, text, caption string, flags uint32) int32 {
	tp := utf16Ptr(text)
	cp := utf16Ptr(caption)
	r, _, _ := procMessageBoxW.Call(
		hwnd,
		uintptr(unsafe.Pointer(tp)),
		uintptr(unsafe.Pointer(cp)),
		uintptr(flags),
	)
	runtime.KeepAlive(tp)
	runtime.KeepAlive(cp)
	return int32(r)
}

func getClientRect(hwnd uintptr) rect {
	var r rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&r)))
	return r
}

func moveWindow(hwnd uintptr, x, y, w, h int32) {
	procMoveWindow.Call(hwnd, uintptr(x), uintptr(y), uintptr(w), uintptr(h), 1)
}

func setWindowLongPtr(hwnd uintptr, index uintptr, value uintptr) uintptr {
	r, _, _ := procSetWindowLongPtrW.Call(hwnd, index, value)
	return r
}

func getWindowLongPtr(hwnd uintptr, index uintptr) uintptr {
	r, _, _ := procGetWindowLongPtrW.Call(hwnd, index)
	return r
}

func createFont(height int32, weight int32) uintptr {
	face := utf16Ptr("Segoe UI")
	r, _, _ := procCreateFontW.Call(
		uintptr(height), 0, 0, 0,
		uintptr(weight),
		0, 0, 0,
		defaultCharset,
		0, 0,
		cleartypeQuality,
		defaultPitch,
		uintptr(unsafe.Pointer(face)),
	)
	runtime.KeepAlive(face)
	return r
}

func setDPIAware() {
	// DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 is -4.
	procSetProcessDPIAwareness.Call(^uintptr(3))
}
