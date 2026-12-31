//go:build windows

// OLED is a small, offline Windows utility that protects one selected monitor
// with a black background and a few dim, moving ambient comets.
// It uses the Windows display and input APIs directly; no external modules,
// network access, telemetry, services, or registry writes are required.

package main

import (
	"os"
	"runtime"
	"strconv"
	"syscall"
	"time"
	"unsafe"
)

const (
	appName             = "OLED"
	windowClass         = "SUDOCLAP.OLED.Controller.1"
	pickerWindowClass   = "SUDOCLAP.OLED.Picker.1"
	windowTitle         = "OLED - Background Controller"
	identifyWindowTitle = "OLED - Display Identification"

	idleThresholdMs     uint64 = 120_000
	checkIntervalMs     uint32 = 1_000
	animationIntervalMs uint32 = 66 // approximately 15 FPS

	wmClose         = 0x0010
	wmDestroy       = 0x0002
	wmTimer         = 0x0113
	wmPaint         = 0x000F
	wmInput         = 0x00FF
	wmDisplayChange = 0x007E
	wmSetCursor     = 0x0020
	wmCommand       = 0x0111
	wmEraseBkgnd    = 0x0014

	wsPopup          = 0x80000000
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExNoActivate   = 0x08000000
	wsExAppWindow    = 0x00040000
	wsCaption        = 0x00C00000
	wsSysMenu        = 0x00080000
	wsVisible        = 0x10000000
	wsChild          = 0x40000000
	wsTabStop        = 0x00010000
	swShowNoActivate = 4
	swHide           = 0
	hwndTopmost      = ^uintptr(0)
	swpNoActivate    = 0x0010
	swpShowWindow    = 0x0040

	rawInputTypeMouse     = 0
	rawInputTypeKeyboard  = 1
	rawInputDevicePage    = 0x01
	rawInputUsageMouse    = 0x02
	rawInputUsageKeyboard = 0x06
	rawInputSink          = 0x00000100
	ridInput              = 0x10000003

	wmKeyDown    = 0x0100
	wmKeyUp      = 0x0101
	wmSysKeyDown = 0x0104
	wmSysKeyUp   = 0x0105

	wmAppDismissOverlay = 0x8001
	wmAppReleaseHook    = 0x8002
	wmAppTray           = 0x8014
	whKeyboardLL        = 13

	idcArrow = 32512

	mbOK            = 0x00000000
	mbIconError     = 0x00000010
	mbIconInfo      = 0x00000040
	mbIconQuestion  = 0x00000020
	mbDefaultNo     = 0x100
	mbYesNo         = 0x00000004
	mbSetForeground = 0x00010000
	idYes           = 6

	timerController    = 1
	timerAnimation     = 2
	timerIdentify      = 3
	timerTrayRestore   = 4
	identifyDuration   = 1_800
	pickerIdentifyBase = 1000
	bnClicked          = 0

	dtCenter     = 0x00000001
	dtVCenter    = 0x00000004
	dtWordBreak  = 0x00000010
	transparent  = 1
	stockDCBrush = 18
	stockDCPen   = 19
	csHRedraw    = 0x0002
	csVRedraw    = 0x0001
	colorBtnFace = 15
)

type monitorInfoEx struct {
	CbSize  uint32
	Monitor rect
	Work    rect
	Flags   uint32
	Device  [32]uint16
}

type msg struct {
	Hwnd    uintptr
	Message uint32
	WParam  uintptr
	LParam  uintptr
	Time    uint32
	Pt      point
	Private uint32
}

type wndClassEx struct {
	CbSize     uint32
	Style      uint32
	WndProc    uintptr
	ClsExtra   int32
	WndExtra   int32
	Instance   uintptr
	Icon       uintptr
	Cursor     uintptr
	Background uintptr
	MenuName   *uint16
	ClassName  *uint16
	SmallIcon  uintptr
}

type paintStruct struct {
	Hdc       uintptr
	Erase     int32
	Paint     rect
	Restore   int32
	IncUpdate int32
	Reserved  [32]byte
}

type appState struct {
	session            sessionState
	sessionRegistered  bool
	exiting            bool
	controller         uintptr
	overlay            uintptr
	ready              bool
	trayAdded          bool
	overlayOn          bool
	picker             uintptr
	identifyWindow     uintptr
	identifyText       *uint16
	keyboardHook       uintptr
	monitoringPaused   bool
	suppressedKeys     [256]bool
	altDown            bool
	ctrlDown           bool
	winDown            bool
	rawInputReady      bool
	lastTargetInputMs  uint64
	instance           uintptr
	instanceMutex      uintptr
	instanceMutexOwned bool
	taskbarCreatedMsg  uint32
	blackBrush         uintptr
	identifyBrush      uintptr
	target             monitorCandidate
	targetMonitor      uintptr
	targetRect         rect
	lastCursor         point
	cursorKnown        bool
	previousCursor     uintptr
	animation          *cometAnimator
	rawBuffer          [128]byte
	candidates         []monitorCandidate
}

var state appState
var classNamePtr *uint16
var titlePtr *uint16
var staticClassPtr *uint16
var buttonClassPtr *uint16
var pickerClassPtr *uint16
var windowProcCallback uintptr
var keyboardHookCallback uintptr

var (
	user32 = systemDLL("user32.dll")
	gdi32  = systemDLL("gdi32.dll")

	procSetThreadDpiAwarenessContext = user32.NewProc("SetThreadDpiAwarenessContext")
	procFindWindowW                  = user32.NewProc("FindWindowW")
	procPostMessageW                 = user32.NewProc("PostMessageW")
	procRegisterClassExW             = user32.NewProc("RegisterClassExW")
	procCreateWindowExW              = user32.NewProc("CreateWindowExW")
	procDefWindowProcW               = user32.NewProc("DefWindowProcW")
	procGetMessageW                  = user32.NewProc("GetMessageW")
	procTranslateMessage             = user32.NewProc("TranslateMessage")
	procDispatchMessageW             = user32.NewProc("DispatchMessageW")
	procGetModuleHandleW             = kernel32.NewProc("GetModuleHandleW")
	procGetTickCount64               = kernel32.NewProc("GetTickCount64")
	procLoadCursorW                  = user32.NewProc("LoadCursorW")
	procGetSysColorBrush             = user32.NewProc("GetSysColorBrush")
	procCreateSolidBrush             = gdi32.NewProc("CreateSolidBrush")
	procDeleteObject                 = gdi32.NewProc("DeleteObject")
	procSetTimer                     = user32.NewProc("SetTimer")
	procKillTimer                    = user32.NewProc("KillTimer")
	procSetWindowPos                 = user32.NewProc("SetWindowPos")
	procShowWindow                   = user32.NewProc("ShowWindow")
	procBeginPaint                   = user32.NewProc("BeginPaint")
	procEndPaint                     = user32.NewProc("EndPaint")
	procMessageBoxW                  = user32.NewProc("MessageBoxW")
	procSetWindowsHookExW            = user32.NewProc("SetWindowsHookExW")
	procUnhookWindowsHookEx          = user32.NewProc("UnhookWindowsHookEx")
	procCallNextHookEx               = user32.NewProc("CallNextHookEx")
	procGetWindowRect                = user32.NewProc("GetWindowRect")
	procGetForegroundWindow          = user32.NewProc("GetForegroundWindow")
	procFillRect                     = user32.NewProc("FillRect")
	procGetClientRect                = user32.NewProc("GetClientRect")
	procDestroyWindow                = user32.NewProc("DestroyWindow")
	procPostQuitMessage              = user32.NewProc("PostQuitMessage")
	procRegisterRawInputDevices      = user32.NewProc("RegisterRawInputDevices")
	procGetRawInputData              = user32.NewProc("GetRawInputData")
	procGetCursorPos                 = user32.NewProc("GetCursorPos")
	procGetCursor                    = user32.NewProc("GetCursor")
	procSetCursor                    = user32.NewProc("SetCursor")
	procEnumDisplayMonitors          = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW              = user32.NewProc("GetMonitorInfoW")
	procInvalidateRect               = user32.NewProc("InvalidateRect")
	procUpdateWindow                 = user32.NewProc("UpdateWindow")
	procGetStockObject               = gdi32.NewProc("GetStockObject")
	procSelectObject                 = gdi32.NewProc("SelectObject")
	procSetDCBrushColor              = gdi32.NewProc("SetDCBrushColor")
	procSetDCPenColor                = gdi32.NewProc("SetDCPenColor")
	procEllipse                      = gdi32.NewProc("Ellipse")
	procMoveToEx                     = gdi32.NewProc("MoveToEx")
	procLineTo                       = gdi32.NewProc("LineTo")
	procSetTextColor                 = gdi32.NewProc("SetTextColor")
	procSetBkMode                    = gdi32.NewProc("SetBkMode")
	procDrawTextW                    = user32.NewProc("DrawTextW")
	procRegisterWindowMessageW       = user32.NewProc("RegisterWindowMessageW")
	procCreateMutexW                 = kernel32.NewProc("CreateMutexW")
	procReleaseMutex                 = kernel32.NewProc("ReleaseMutex")
	procSleep                        = kernel32.NewProc("Sleep")
)

func main() {
	if len(os.Args) > 1 {
		if len(os.Args) != 3 || os.Args[1] != "--confirm-exit" {
			showError("Start OLED without command-line arguments.", nil)
			return
		}
		pid, err := strconv.ParseUint(os.Args[2], 10, 32)
		if err != nil || pid == 0 {
			showError("The exit confirmation helper received an invalid process ID.", err)
			return
		}
		runExitConfirmationHelper(uint32(pid))
		return
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	classNamePtr, _ = syscall.UTF16PtrFromString(windowClass)
	titlePtr, _ = syscall.UTF16PtrFromString(windowTitle)
	staticClassPtr, _ = syscall.UTF16PtrFromString("STATIC")
	buttonClassPtr, _ = syscall.UTF16PtrFromString("BUTTON")
	pickerClassPtr, _ = syscall.UTF16PtrFromString(pickerWindowClass)
	windowProcCallback = syscall.NewCallback(windowProc)
	keyboardHookCallback = syscall.NewCallback(lowLevelKeyboardProc)

	taskbarMessageName, _ := syscall.UTF16PtrFromString("TaskbarCreated")
	taskbarMessage, _, taskbarErr := procRegisterWindowMessageW.Call(uintptr(unsafe.Pointer(taskbarMessageName)))
	runtime.KeepAlive(taskbarMessageName)
	if taskbarMessage == 0 {
		showError("Could not register the Windows taskbar restart notification.", taskbarErr)
		return
	}
	state.taskbarCreatedMsg = uint32(taskbarMessage)

	const perMonitorAwareV2 = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2
	if oldContext, _, callErr := procSetThreadDpiAwarenessContext.Call(perMonitorAwareV2); oldContext == 0 {
		showError("Could not enable per-monitor DPI awareness. OLED stopped to avoid covering the wrong display.", callErr)
		return
	}

	ownsMutex, mutexErr := acquireSingleInstanceMutex()
	if mutexErr != nil {
		showError("Could not establish the OLED single-instance lock.", mutexErr)
		return
	}
	if !ownsMutex {
		controller := waitForControllerWindow()
		if controller == 0 {
			closeInstanceMutexHandle()
			showError("Another OLED instance owns the application lock, but its controller window could not be found. No second instance was started.", nil)
			return
		}
		handleExistingInstance(controller)
		closeInstanceMutexHandle()
		return
	}
	defer releaseInstanceMutex()

	instance, _, _ := procGetModuleHandleW.Call(0)
	state.instance = instance

	blackBrush, _, brushErr := procCreateSolidBrush.Call(0)
	if blackBrush == 0 {
		showError("Could not create the black drawing brush.", brushErr)
		return
	}
	state.blackBrush = blackBrush

	identifyBrush, _, brushErr := procCreateSolidBrush.Call(colorRef(colorRGB{R: 20, G: 49, B: 66}))
	if identifyBrush == 0 {
		showError("Could not create the display identification brush.", brushErr)
		cleanup()
		return
	}
	state.identifyBrush = identifyBrush

	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	wc := wndClassEx{
		CbSize:     uint32(unsafe.Sizeof(wndClassEx{})),
		Style:      csHRedraw | csVRedraw,
		WndProc:    windowProcCallback,
		Instance:   instance,
		Cursor:     cursor,
		Background: blackBrush,
		ClassName:  classNamePtr,
	}
	atom, _, callErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc)))
	runtime.KeepAlive(&wc)
	if atom == 0 {
		if errno, ok := callErr.(syscall.Errno); !ok || errno != 1410 {
			showError("Could not register the OLED window class.", callErr)
			cleanup()
			return
		}
	}

	pickerBackground, _, _ := procGetSysColorBrush.Call(colorBtnFace)
	pickerClass := wndClassEx{
		CbSize:     uint32(unsafe.Sizeof(wndClassEx{})),
		WndProc:    windowProcCallback,
		Instance:   instance,
		Cursor:     cursor,
		Background: pickerBackground,
		ClassName:  pickerClassPtr,
	}
	pickerAtom, _, pickerErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&pickerClass)))
	runtime.KeepAlive(&pickerClass)
	if pickerAtom == 0 {
		if errno, ok := pickerErr.(syscall.Errno); !ok || errno != 1410 {
			showError("Could not register the display selector window class.", pickerErr)
			cleanup()
			return
		}
	}

	controller, _, callErr := procCreateWindowExW.Call(
		wsExToolWindow,
		uintptr(unsafe.Pointer(classNamePtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		wsPopup,
		0, 0, 0, 0,
		0, 0, instance, 0,
	)
	if controller == 0 {
		showError("Could not create the background controller.", callErr)
		cleanup()
		return
	}
	state.controller = controller

	// NOTIFY_FOR_THIS_SESSION restricts notifications to our own session.
	if ok, _, err := registerSession.Call(controller, 0); ok == 0 {
		showError("Could not watch session changes. OLED did not start.", err)
		cleanup()
		return
	}
	state.sessionRegistered = true

	candidates, err := enumerateActiveDisplays()
	if err != nil {
		showError("Could not enumerate active Windows displays.\n\n"+err.Error(), nil)
		cleanup()
		return
	}
	state.candidates = candidates

	cfg, cfgErr := loadAppConfig()
	if cfgErr != nil {
		showError("Could not read the OLED configuration. No existing configuration was changed. Check or remove %LOCALAPPDATA%\\OLED\\config.json, then start OLED again.\n\n"+cfgErr.Error(), nil)
		cleanup()
		return
	}
	if cfg.MonitorIdentity != "" {
		if candidate, found := findCandidateByIdentity(candidates, cfg.MonitorIdentity); found {
			setTarget(candidate)
			activateMonitoringUX()
		} else if !showDisplayPicker() {
			showError("The saved OLED monitor is not connected, and the display selector could not be opened.", nil)
			cleanup()
			return
		}
	} else if !showDisplayPicker() {
		showError("The display selector could not be opened.", nil)
		cleanup()
		return
	}

	var message msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&message)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&message)))
	}
	cleanup()
}

func windowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if state.ready && state.taskbarCreatedMsg != 0 && message == state.taskbarCreatedMsg && hwnd == state.controller {
		state.trayAdded = false
		if !addTrayIcon() {
			procSetTimer.Call(state.controller, timerTrayRestore, 1_000, 0)
		} else {
			updateTrayStatus()
		}
		return 0
	}
	switch message {
	case wmSessionChange, wmPowerBroadcast:
		if hwnd == state.controller {
			handleSessionEvent(message, wParam)
			if message == wmPowerBroadcast {
				return 1
			}
			return 0
		}
	case wmTimer:
		if hwnd == state.controller && wParam == timerController {
			checkTargetInactivity()
			return 0
		}
		if hwnd == state.controller && wParam == timerTrayRestore {
			if addTrayIcon() {
				procKillTimer.Call(state.controller, timerTrayRestore)
				updateTrayStatus()
			}
			return 0
		}
		if hwnd == state.overlay && wParam == timerAnimation && state.overlayOn {
			if state.animation != nil {
				dirty := state.animation.advance(time.Duration(animationIntervalMs) * time.Millisecond)
				for i := range dirty {
					region := &dirty[i]
					if region.Right > region.Left && region.Bottom > region.Top {
						procInvalidateRect.Call(hwnd, uintptr(unsafe.Pointer(region)), 0)
					}
				}
				runtime.KeepAlive(dirty)
			}
			return 0
		}
		if hwnd == state.identifyWindow && wParam == timerIdentify {
			procKillTimer.Call(hwnd, timerIdentify)
			procDestroyWindow.Call(hwnd)
			return 0
		}
	case wmInput:
		if hwnd == state.controller {
			handleRawInput(lParam)
			ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
			return ret
		}
	case wmCommand:
		if hwnd == state.picker && uint16((wParam>>16)&0xFFFF) == bnClicked {
			handlePickerCommand(uint16(wParam & 0xFFFF))
			return 0
		}
	case wmAppDismissOverlay:
		if hwnd == state.controller && state.overlayOn {
			state.lastTargetInputMs = tickNow()
			hideOverlay()
			return 0
		}
	case wmAppReleaseHook:
		if hwnd == state.controller && !state.overlayOn && !hasSuppressedKeys() {
			removeKeyboardHook()
			return 0
		}
	case wmAppTray:
		if hwnd == state.controller {
			switch uint32(lParam) {
			case wmRButtonUp:
				showTrayMenu()
			case wmLButtonDblClk:
				showStatusDialog()
			}
			return 0
		}
	case wmDisplayChange:
		if hwnd == state.controller && !state.session.paused() && !state.exiting {
			handleDisplayChange()
			return 0
		}
	case wmSetCursor:
		if hwnd == state.overlay && state.overlayOn {
			procSetCursor.Call(0)
			return 1
		}
	case wmPaint:
		if hwnd == state.overlay {
			paintOverlay(hwnd)
			return 0
		}
		if hwnd == state.identifyWindow {
			paintIdentifyWindow(hwnd)
			return 0
		}
	case wmEraseBkgnd:
		if hwnd == state.overlay || hwnd == state.identifyWindow {
			return 1
		}
	case wmClose:
		if hwnd == state.picker {
			requestQuit()
			return 0
		}
		if hwnd == state.identifyWindow {
			procDestroyWindow.Call(hwnd)
			return 0
		}
		if hwnd == state.controller {
			requestQuit()
			return 0
		}
	case wmDestroy:
		if hwnd == state.identifyWindow {
			state.identifyWindow = 0
			return 0
		}
		if hwnd == state.picker {
			state.picker = 0
			return 0
		}
		if hwnd == state.overlay {
			state.overlay = 0
			return 0
		}
		if hwnd == state.controller {
			removeTrayIcon()
			state.controller = 0
			procPostQuitMessage.Call(0)
			return 0
		}
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return ret
}

func requestQuit() {
	beginExit()
	if state.controller != 0 {
		procDestroyWindow.Call(state.controller)
	}
}

func tickNow() uint64 {
	now, _, _ := procGetTickCount64.Call()
	return uint64(now)
}

func setTarget(candidate monitorCandidate) {
	state.target = candidate
	state.monitoringPaused = false
	state.targetMonitor = candidate.Monitor
	state.targetRect = candidate.Rect
	state.lastTargetInputMs = tickNow()
	primeCursorBaseline()
	startMonitoring()
	updateTrayStatus()
}

func checkTargetInactivity() {
	if state.session.paused() || state.exiting || state.targetMonitor == 0 {
		return
	}
	trackCursorMovement()
	if state.overlayOn || state.monitoringPaused {
		return
	}
	if tickNow()-state.lastTargetInputMs < idleThresholdMs {
		return
	}
	// Check again before covering a desktop surface, even if Windows missed
	// a display-change notification while the controller was idle.
	displays, err := enumerateActiveDisplays()
	if err != nil {
		pauseMonitoring("Could not verify the selected display.", err)
		return
	}
	for _, d := range displays {
		if d.IdentityKey == state.target.IdentityKey && d.Monitor == state.targetMonitor && d.Rect == state.targetRect {
			showOverlay()
			return
		}
	}
	handleDisplayChange()
}

func handleDisplayChange() {
	state.targetMonitor = 0
	state.targetRect = rect{}
	stopMonitoring()
	updateTrayStatus()
	if state.identifyWindow != 0 {
		procDestroyWindow.Call(state.identifyWindow)
		state.identifyWindow = 0
	}
	candidates, err := enumerateActiveDisplays()
	if err != nil {
		showError("Windows display configuration changed, but OLED could not refresh the display list.\n\n"+err.Error(), nil)
		requestQuit()
		return
	}
	state.candidates = candidates
	candidate, found := findCandidateByIdentity(candidates, state.target.IdentityKey)
	if found {
		if state.picker != 0 {
			procDestroyWindow.Call(state.picker)
			state.picker = 0
		}
		setTarget(candidate)
		return
	}
	if !showDisplayPicker() {
		showError("The selected OLED monitor is no longer available. Restart OLED after reconnecting the display.", nil)
		requestQuit()
	}
}

func cleanup() {
	beginExit()
	removeTrayIcon()
	if state.controller != 0 {
		procKillTimer.Call(state.controller, timerController)
		procKillTimer.Call(state.controller, timerTrayRestore)
	}
	if state.overlay != 0 {
		procKillTimer.Call(state.overlay, timerAnimation)
	}
	if state.identifyWindow != 0 {
		procKillTimer.Call(state.identifyWindow, timerIdentify)
	}
	for _, hwnd := range []uintptr{state.identifyWindow, state.picker, state.overlay, state.controller} {
		if hwnd != 0 {
			procDestroyWindow.Call(hwnd)
		}
	}
	state.identifyWindow, state.picker, state.overlay, state.controller = 0, 0, 0, 0
	for _, brush := range []uintptr{state.identifyBrush, state.blackBrush} {
		if brush != 0 {
			procDeleteObject.Call(brush)
		}
	}
	state.identifyBrush, state.blackBrush = 0, 0
}

func showError(message string, err error) {
	if err != nil && err != syscall.Errno(0) {
		message += "\n\nWindows error: " + err.Error()
	}
	text, _ := syscall.UTF16PtrFromString(message)
	caption, _ := syscall.UTF16PtrFromString(appName)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(caption)), mbOK|mbIconError|mbSetForeground)
	runtime.KeepAlive(text)
	runtime.KeepAlive(caption)
}
