//go:build windows

// Package winapp is the native Windows dashboard. It only speaks the local
// named-pipe protocol; it never starts processes, reads key files or writes
// node configuration directly.
package winapp

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"

	"github.com/twiptalkapp-stack/svc-network/windows/internal/dashboard"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/ipc"
	"github.com/twiptalkapp-stack/svc-network/windows/internal/protocol"
)

const (
	idProfile   = 1001
	idApply     = 1002
	idStart     = 1003
	idStop      = 1004
	idRefresh   = 1005
	idLogs      = 1006
	idDiag      = 1007
	idConsent   = 1008
	idProvision = 1009

	idSummary   = 1100
	idService   = 1101
	idNode      = 1102
	idProfileL  = 1103
	idChain     = 1104
	idHeight    = 1105
	idSync      = 1106
	idPeers     = 1107
	idBlock     = 1108
	idValidator = 1109
	idSigning   = 1110
	idVault     = 1111
	idDisk      = 1112
	idAuto      = 1113
	idMainnet   = 1114
	idError     = 1115

	idLogLabel = 1200
	idLogEdit  = 1201
)

const statusRowCount = 15

var (
	globalWndProc uintptr
	globalWindow  *window
)

type window struct {
	hwnd    uintptr
	version string
	client  client

	font     uintptr
	boldFont uintptr

	controls map[int]uintptr
	labels   map[int]uintptr

	mu              sync.Mutex
	model           dashboard.Model
	busy            bool
	showDiagnostics bool
	profileDirty    bool
}

// Run creates the dashboard window and blocks in the Win32 message loop.
func Run(opts Options) error {
	setDPIAware()
	name := opts.PipeName
	if name == "" {
		name = ipc.PipeName
	}
	w := &window{
		version:  opts.Version,
		client:   ipcClient{name: name},
		controls: map[int]uintptr{},
		labels:   map[int]uintptr{},
	}
	globalWindow = w
	globalWndProc = windows.NewCallback(w.wndProc)

	className := "SVCValidatorDashboard"
	if err := registerClass(className, globalWndProc, moduleHandle()); err != nil {
		return fmt.Errorf("register window class: %w", err)
	}
	w.hwnd = createWindowEx(
		0,
		className,
		"SVC Validator",
		wsOverlappedWindow,
		120, 80, 1020, 800,
		0, 0, moduleHandle(),
	)
	if w.hwnd == 0 {
		return fmt.Errorf("create window failed")
	}
	setWindowLongPtr(w.hwnd, gwlpUserData, uintptr(unsafe.Pointer(w)))
	w.createControls()
	procShowWindow.Call(w.hwnd, swShow)
	procUpdateWindow.Call(w.hwnd)
	setTimer(w.hwnd, 1, 2000)
	w.refreshAsync()

	var msg msgStruct
	for {
		r, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&msg)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&msg)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&msg)))
	}
	return nil
}

func (w *window) wndProc(hwnd, msg, wparam, lparam uintptr) uintptr {
	switch msg {
	case wmSize:
		w.layout()
		return 0
	case wmTimer:
		w.refreshAsync()
		return 0
	case wmCommand:
		id := int(wparam & 0xffff)
		code := int((wparam >> 16) & 0xffff)
		w.onCommand(id, code)
		return 0
	case wmAppRefresh:
		w.applyModel()
		return 0
	case wmDestroy:
		killTimer(hwnd, 1)
		procPostQuitMessage.Call(0)
		return 0
	}
	return defWindowProc(hwnd, msg, wparam, lparam)
}

func (w *window) createControls() {
	w.font = createFont(-15, fwNormal)
	w.boldFont = createFont(-22, fwBold)
	h := w.hwnd
	inst := moduleHandle()

	w.labels[idSummary] = w.label(idSummary, "Connecting to the SVC Validator service...", 20, 14, 520, 26, true)
	combo := createWindowEx(0, "COMBOBOX", "", wsChild|wsVisible|wsTabStop|wsVScroll|cbsDropDownList, 560, 12, 270, 220, h, idProfile, inst)
	w.controls[idProfile] = combo
	addComboItem(combo, "Local test network (devnet)")
	addComboItem(combo, "Test network (testnet)")
	addComboItem(combo, "Main network - unavailable")
	sendMessage(combo, cbSetCurSel, 0, 0)
	setFont(combo, w.font)

	w.controls[idApply] = w.button(idApply, "Apply profile", 840, 12, 150, 28)
	w.controls[idStart] = w.button(idStart, "Start", 20, 48, 100, 32)
	w.controls[idStop] = w.button(idStop, "Stop", 130, 48, 100, 32)
	w.controls[idRefresh] = w.button(idRefresh, "Refresh", 240, 48, 100, 32)
	w.controls[idLogs] = w.button(idLogs, "View logs", 350, 48, 110, 32)
	w.controls[idDiag] = w.button(idDiag, "Diagnostics", 470, 48, 130, 32)
	w.controls[idProvision] = w.button(idProvision, "Initialize local devnet", 610, 48, 180, 32)

	w.controls[idConsent] = createWindowEx(0, "BUTTON", "Allow background service auto-start (records consent; an administrator applies it)",
		wsChild|wsVisible|wsTabStop|bsAutoCheckbox, 20, 88, 700, 24, h, idConsent, inst)
	setFont(w.controls[idConsent], w.font)

	rows := []struct {
		id   int
		text string
	}{
		{idService, "Service: unknown"},
		{idNode, "Node: unknown"},
		{idProfileL, "Profile: unknown"},
		{idChain, "Chain: unknown"},
		{idHeight, "Height: unknown"},
		{idSync, "Sync: unknown"},
		{idPeers, "Peers: unknown"},
		{idBlock, "Latest block time: unknown"},
		{idValidator, "Validator: unknown"},
		{idSigning, "Signing: unknown"},
		{idVault, "Vault: not managed by this dashboard"},
		{idDisk, "Disk: unknown"},
		{idAuto, "Auto-start: off (consent not granted)"},
		{idMainnet, "Main network: unavailable - fail-closed"},
		{idError, ""},
	}
	for i, row := range rows {
		w.labels[row.id] = w.label(row.id, row.text, 20, int32(120+i*24), 960, 22, false)
	}

	w.labels[idLogLabel] = w.label(idLogLabel, "Logs / diagnostics", 20, int32(120+statusRowCount*24+8), 300, 20, true)
	w.controls[idLogEdit] = createWindowEx(wsExClientEdge, "EDIT", "No log lines loaded.",
		wsChild|wsVisible|wsBorder|wsVScroll|esMultiline|esAutovscroll|esReadonly,
		20, int32(120+statusRowCount*24+32), 960, 280, h, idLogEdit, inst)
	setFont(w.controls[idLogEdit], w.font)
	sendMessage(w.controls[idLogEdit], emSetLimitText, 256<<10, 0)

	w.applyModel()
}

func (w *window) label(id int, text string, x, y, width, height int32, bold bool) uintptr {
	h := createWindowEx(0, "STATIC", text, wsChild|wsVisible|ssLeft, x, y, width, height, w.hwnd, uintptr(id), moduleHandle())
	if bold {
		setFont(h, w.boldFont)
	} else {
		setFont(h, w.font)
	}
	return h
}

func (w *window) button(id int, text string, x, y, width, height int32) uintptr {
	h := createWindowEx(0, "BUTTON", text, wsChild|wsVisible|wsTabStop|bsPushButton, x, y, width, height, w.hwnd, uintptr(id), moduleHandle())
	setFont(h, w.font)
	return h
}

func setFont(hwnd, font uintptr) {
	if hwnd != 0 && font != 0 {
		sendMessage(hwnd, wmSetFont, font, 1)
	}
}

func addComboItem(combo uintptr, text string) {
	p := utf16Ptr(text)
	sendMessage(combo, cbAddString, 0, uintptr(unsafe.Pointer(p)))
	runtime.KeepAlive(p)
}

func (w *window) layout() {
	r := getClientRect(w.hwnd)
	width := r.right - r.left
	height := r.bottom - r.top
	if width < 800 || height < 600 {
		return
	}
	if h, ok := w.controls[idProfile]; ok {
		moveWindow(h, width-460, 12, 270, 220)
	}
	if h, ok := w.controls[idApply]; ok {
		moveWindow(h, width-180, 12, 160, 28)
	}
	if h, ok := w.labels[idSummary]; ok {
		moveWindow(h, 20, 14, width-500, 26)
	}
	for i := 0; i < statusRowCount; i++ {
		if h, ok := w.labels[idService+i]; ok {
			moveWindow(h, 20, int32(120+i*24), width-40, 22)
		}
	}
	if h, ok := w.labels[idLogLabel]; ok {
		moveWindow(h, 20, int32(120+statusRowCount*24+8), 300, 20)
	}
	if h, ok := w.controls[idLogEdit]; ok {
		logY := int32(120 + statusRowCount*24 + 32)
		moveWindow(h, 20, logY, width-40, height-logY-20)
	}
}

func (w *window) onCommand(id, code int) {
	switch id {
	case idApply:
		if code == bnClicked {
			w.applyProfile()
		}
	case idStart:
		if code == bnClicked {
			w.start()
		}
	case idStop:
		if code == bnClicked {
			w.stop()
		}
	case idRefresh:
		if code == bnClicked {
			w.refreshAsync()
		}
	case idLogs:
		if code == bnClicked {
			w.loadLogs()
		}
	case idDiag:
		if code == bnClicked {
			w.loadDiagnostics()
		}
	case idConsent:
		if code == bnClicked {
			w.toggleConsent()
		}
	case idProvision:
		if code == bnClicked {
			w.provisionDevnet()
		}
	case idProfile:
		if code == cbnSelChange {
			w.mu.Lock()
			w.profileDirty = true
			w.mu.Unlock()
		}
	}
}

func (w *window) currentView() dashboard.View {
	w.mu.Lock()
	m := w.model
	w.mu.Unlock()
	return dashboard.Build(m)
}

// ShowError displays a fatal error without a console window.
func ShowError(title, msg string) {
	messageBox(0, msg, title, mbIconError)
}

var _ = protocol.Version
