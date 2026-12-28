//go:build windows

// OLED Idle Saver: a small, offline Windows 11 OLED blanker.
// It targets only the exact Windows display device \\.\DISPLAY1.
// No network APIs, telemetry, registry writes, services, or external modules are used.

package main

import (
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

const (
	appName       = "OLED Idle Saver"
	windowClass   = "OpenAI.OledIdleSaver.Controller.1"
	windowTitle   = "OLED Idle Saver - Controller"
	targetDisplay = `\\.\DISPLAY1`

	idleThresholdMs uint64 = 120_000 // 2 minutes of DISPLAY1-specific inactivity
	checkIntervalMs uint32 = 1_000   // low-frequency timer; no busy polling

	// Window messages.
	wmClose         = 0x0010
	wmDestroy       = 0x0002
	wmTimer         = 0x0113
	wmPaint         = 0x000F
	wmInput         = 0x00FF
	wmDisplayChange = 0x007E
	wmHotkey        = 0x0312
	wmSetCursor     = 0x0020

	// Window styles and positioning flags.
	wsPopup          = 0x80000000
	wsExTopmost      = 0x00000008
	wsExToolWindow   = 0x00000080
	wsExNoActivate   = 0x08000000
	swShowNoActivate = 4
	swHide           = 0
	hwndTopmost      = ^uintptr(0)
	swpNoActivate    = 0x0010
	swpShowWindow    = 0x0040

	// Raw Input constants.
	rawInputTypeMouse     = 0
	rawInputTypeKeyboard  = 1
	rawInputDevicePage    = 0x01       // HID_USAGE_PAGE_GENERIC
	rawInputUsageMouse    = 0x02       // HID_USAGE_GENERIC_MOUSE
	rawInputUsageKeyboard = 0x06       // HID_USAGE_GENERIC_KEYBOARD
	rawInputSink          = 0x00000100 // RIDEV_INPUTSINK
	ridInput              = 0x10000003 // RID_INPUT

	// Raw keyboard message / virtual-key constants.
	wmKeyDown    = 0x0100
	wmSysKeyDown = 0x0104
	vkSpace      = 0x20
	vkEscape     = 0x1B

	// Deliberate application-exit hotkey: Ctrl+Alt+Shift+Q.
	hotkeyQuitID = 3
	modAlt       = 0x0001
	modControl   = 0x0002
	modShift     = 0x0004
	modNoRepeat  = 0x4000
	vkQ          = 0x51

	// Monitor and window constants.
	monitorDefaultToNull = 0
	gwlStyle             = ^uintptr(15) // -16 (GWL_STYLE)
	csHRedraw            = 0x0002
	csVRedraw            = 0x0001
	idcArrow             = 32512

	// Error / UI constants.
	mbOK            = 0x00000000
	mbIconError     = 0x00000010
	mbSetForeground = 0x00010000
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
	controller        uintptr
	overlay           uintptr
	overlayOn         bool
	quitHotkeyActive  bool
	rawInputReady     bool
	lastTargetInputMs uint64
	instance          uintptr
	blackBrush        uintptr
	arrowCursor       uintptr
	targetMonitor     uintptr
	targetRect        rect
	lastCursor        point
	cursorKnown       bool
	rawBuffer         [128]byte // reusable buffer avoids per-input allocations
}

var state appState
var enumMonitorCallback uintptr
var classNamePtr *uint16
var titlePtr *uint16

var (
	user32   = syscall.NewLazyDLL("user32.dll")
	kernel32 = syscall.NewLazyDLL("kernel32.dll")
	gdi32    = syscall.NewLazyDLL("gdi32.dll")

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
	procCreateSolidBrush             = gdi32.NewProc("CreateSolidBrush")
	procDeleteObject                 = gdi32.NewProc("DeleteObject")
	procSetTimer                     = user32.NewProc("SetTimer")
	procKillTimer                    = user32.NewProc("KillTimer")
	procEnumDisplayMonitors          = user32.NewProc("EnumDisplayMonitors")
	procGetMonitorInfoW              = user32.NewProc("GetMonitorInfoW")
	procSetWindowPos                 = user32.NewProc("SetWindowPos")
	procShowWindow                   = user32.NewProc("ShowWindow")
	procBeginPaint                   = user32.NewProc("BeginPaint")
	procEndPaint                     = user32.NewProc("EndPaint")
	procMessageBoxW                  = user32.NewProc("MessageBoxW")
	procRegisterHotKey               = user32.NewProc("RegisterHotKey")
	procUnregisterHotKey             = user32.NewProc("UnregisterHotKey")
	procGetWindowRect                = user32.NewProc("GetWindowRect")
	procGetForegroundWindow          = user32.NewProc("GetForegroundWindow")
	procFillRect                     = user32.NewProc("FillRect")
	procGetClientRect                = user32.NewProc("GetClientRect")
	procDestroyWindow                = user32.NewProc("DestroyWindow")
	procPostQuitMessage              = user32.NewProc("PostQuitMessage")
	procRegisterRawInputDevices      = user32.NewProc("RegisterRawInputDevices")
	procGetRawInputData              = user32.NewProc("GetRawInputData")
	procGetCursorPos                 = user32.NewProc("GetCursorPos")
	procMonitorFromWindow            = user32.NewProc("MonitorFromWindow")
	procSetCursor                    = user32.NewProc("SetCursor")
)

func main() {
	// Keep all Win32 windowing, timer, and raw-input messages on one OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	classNamePtr, _ = syscall.UTF16PtrFromString(windowClass)
	titlePtr, _ = syscall.UTF16PtrFromString(windowTitle)

	// Use physical-pixel monitor coordinates even with mixed-DPI displays.
	// Thread-only awareness avoids changing process-wide DPI policy.
	const perMonitorAwareV2 = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2 = (HANDLE)-4
	if oldContext, _, callErr := procSetThreadDpiAwarenessContext.Call(perMonitorAwareV2); oldContext == 0 {
		showError("Could not enable per-monitor DPI awareness. The program stopped rather than risk covering the wrong display.", callErr)
		return
	}

	// Launching a second copy toggles the already-running program off.
	if existing, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(classNamePtr)), uintptr(unsafe.Pointer(titlePtr))); existing != 0 {
		procPostMessageW.Call(existing, wmClose, 0, 0)
		return
	}

	instance, _, _ := procGetModuleHandleW.Call(0)
	state.instance = instance

	brush, _, brushErr := procCreateSolidBrush.Call(0) // RGB(0,0,0)
	if brush == 0 {
		showError("Could not create the pure-black drawing brush.", brushErr)
		return
	}
	state.blackBrush = brush

	cursor, _, _ := procLoadCursorW.Call(0, idcArrow)
	state.arrowCursor = cursor
	wc := wndClassEx{
		CbSize:     uint32(unsafe.Sizeof(wndClassEx{})),
		Style:      csHRedraw | csVRedraw,
		WndProc:    syscall.NewCallback(windowProc),
		Instance:   instance,
		Cursor:     cursor,
		Background: brush,
		ClassName:  classNamePtr,
	}
	if atom, _, callErr := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 {
		if errno, ok := callErr.(syscall.Errno); !ok || errno != 1410 { // ERROR_CLASS_ALREADY_EXISTS
			showError("Could not register the application window class.", callErr)
			return
		}
	}

	// Hidden controller receives timer, raw-input and quit-hotkey messages.
	controller, _, callErr := procCreateWindowExW.Call(
		wsExToolWindow,
		uintptr(unsafe.Pointer(classNamePtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		wsPopup,
		0, 0, 0, 0,
		0, 0, instance, 0,
	)
	if controller == 0 {
		showError("Could not create the background controller window.", callErr)
		return
	}
	state.controller = controller

	if !findTargetMonitor() {
		showError(`Windows display \\.\DISPLAY1 was not found. No other display will be used as a fallback. Check Windows Display Settings.`, nil)
		cleanup()
		return
	}

	if !registerRawInput() {
		showError("Could not register background mouse and keyboard monitoring. The black screen was not enabled, to avoid leaving it stuck.", syscall.GetLastError())
		cleanup()
		return
	}

	// Start the target monitor's idle clock at launch. Input on other displays
	// does not reset this clock; input targeted at DISPLAY1 does.
	state.lastTargetInputMs = tickNow()
	primeCursorBaseline()

	if timer, _, callErr := procSetTimer.Call(controller, 1, uintptr(checkIntervalMs), 0); timer == 0 {
		showError("Could not start the inactivity timer.", callErr)
		cleanup()
		return
	}

	var m msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(ret) <= 0 {
			break
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&m)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&m)))
	}

	cleanup()
}

func windowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	switch message {
	case wmTimer:
		if hwnd == state.controller {
			checkTargetInactivity()
			return 0
		}
	case wmInput:
		if hwnd == state.controller {
			handleRawInput(lParam)
			// Required by Win32 for RIM_INPUT cleanup; harmless for RIM_INPUTSINK.
			ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
			return ret
		}
	case wmHotkey:
		if hwnd == state.controller && wParam == hotkeyQuitID {
			procPostMessageW.Call(state.controller, wmClose, 0, 0)
			return 0
		}
	case wmDisplayChange:
		if hwnd == state.controller {
			hideOverlay()
			findTargetMonitor() // refresh the exact DISPLAY1 geometry/handle
			state.lastTargetInputMs = tickNow()
			return 0
		}
	case wmSetCursor:
		if hwnd == state.overlay && state.overlayOn {
			procSetCursor.Call(0) // hide pointer while it is over the pure-black overlay
			return 1
		}
	case wmPaint:
		if hwnd == state.overlay {
			var ps paintStruct
			hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
			if hdc != 0 {
				var client rect
				procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
				procFillRect.Call(hdc, uintptr(unsafe.Pointer(&client)), state.blackBrush)
			}
			procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
			return 0
		}
	case wmClose:
		if hwnd == state.controller {
			procKillTimer.Call(hwnd, 1)
			hideOverlay()
			procDestroyWindow.Call(hwnd)
			return 0
		}
	case wmDestroy:
		if hwnd == state.controller {
			state.controller = 0
			procPostQuitMessage.Call(0)
			return 0
		}
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return ret
}

func tickNow() uint64 {
	now, _, _ := procGetTickCount64.Call()
	return uint64(now)
}

func checkTargetInactivity() {
	// One low-cost cursor sample per second is a fallback for touchpads or
	// pointing devices that do not emit conventional Raw Input mouse packets.
	trackCursorMovement()
	if state.overlayOn {
		return
	}
	if tickNow()-state.lastTargetInputMs < idleThresholdMs {
		return
	}
	if state.targetMonitor == 0 && !findTargetMonitor() {
		return // Never fall back to DISPLAY2 or the primary display.
	}
	showOverlay()
}

func registerRawInput() bool {
	devices := [2]rawInputDevice{
		{UsagePage: rawInputDevicePage, Usage: rawInputUsageMouse, Flags: rawInputSink, Target: state.controller},
		{UsagePage: rawInputDevicePage, Usage: rawInputUsageKeyboard, Flags: rawInputSink, Target: state.controller},
	}
	ok, _, _ := procRegisterRawInputDevices.Call(
		uintptr(unsafe.Pointer(&devices[0])),
		uintptr(len(devices)),
		unsafe.Sizeof(devices[0]),
	)
	state.rawInputReady = ok != 0
	return state.rawInputReady
}

func handleRawInput(handle uintptr) {
	if !state.rawInputReady || handle == 0 {
		return
	}

	headerSize := uint32(unsafe.Sizeof(rawInputHeader{}))
	readSize := uint32(len(state.rawBuffer))
	read, _, _ := procGetRawInputData.Call(
		handle,
		ridInput,
		uintptr(unsafe.Pointer(&state.rawBuffer[0])),
		uintptr(unsafe.Pointer(&readSize)),
		uintptr(headerSize),
	)
	if read == uintptr(0xFFFFFFFF) || read < uintptr(headerSize) {
		return
	}

	buffer := state.rawBuffer[:]
	header := (*rawInputHeader)(unsafe.Pointer(&buffer[0]))
	if header.Size < headerSize || header.Size > uint32(read) {
		return
	}
	unionOffset := uintptr(unsafe.Sizeof(rawInputHeader{}))

	switch header.Type {
	case rawInputTypeMouse:
		if header.Size < uint32(unionOffset+unsafe.Sizeof(rawMouse{})) {
			return
		}
		mouse := (*rawMouse)(unsafe.Pointer(&buffer[unionOffset]))
		if mouse.LastX != 0 || mouse.LastY != 0 || uint16(mouse.Buttons) != 0 {
			handleTargetMouseActivity()
		}
	case rawInputTypeKeyboard:
		if header.Size < uint32(unionOffset+unsafe.Sizeof(rawKeyboard{})) {
			return
		}
		keyboard := (*rawKeyboard)(unsafe.Pointer(&buffer[unionOffset]))
		if keyboard.Message != wmKeyDown && keyboard.Message != wmSysKeyDown {
			return
		}
		handleTargetKeyboardActivity(keyboard.VKey)
	}
}

func handleTargetMouseActivity() {
	var cursor point
	if ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok == 0 {
		return
	}
	state.lastCursor = cursor
	state.cursorKnown = true
	if !pointInsideRect(cursor, state.targetRect) {
		return // Mouse activity on DISPLAY2 (or elsewhere) is irrelevant to OLED.
	}
	state.lastTargetInputMs = tickNow()
	if state.overlayOn {
		hideOverlay()
	}
}

func primeCursorBaseline() {
	var cursor point
	if ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok != 0 {
		state.lastCursor = cursor
		state.cursorKnown = true
	}
}

func trackCursorMovement() {
	var cursor point
	if ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok == 0 {
		return
	}
	if !state.cursorKnown {
		state.lastCursor = cursor
		state.cursorKnown = true
		return
	}
	moved := cursor != state.lastCursor
	state.lastCursor = cursor
	if !moved || !pointInsideRect(cursor, state.targetRect) {
		return // movement on DISPLAY2 does not affect DISPLAY1
	}
	state.lastTargetInputMs = tickNow()
	if state.overlayOn {
		hideOverlay()
	}
}

func handleTargetKeyboardActivity(vk uint16) {
	if !foregroundInputTargetsDisplay() {
		return // Keyboard activity directed to DISPLAY2 does not affect DISPLAY1.
	}

	state.lastTargetInputMs = tickNow()
	if state.overlayOn && isWakeKey(vk) {
		hideOverlay()
	}
}

// foregroundInputTargetsDisplay attributes keyboard input to the foreground
// app's monitor. If a window spans multiple displays, cursor position breaks
// the tie so work on DISPLAY2 does not accidentally wake or reset DISPLAY1.
func foregroundInputTargetsDisplay() bool {
	foreground, _, _ := procGetForegroundWindow.Call()
	if foreground == 0 {
		return false
	}
	foregroundMonitor, _, _ := procMonitorFromWindow.Call(foreground, monitorDefaultToNull)
	if foregroundMonitor != state.targetMonitor {
		return false
	}

	var windowRect rect
	if ok, _, _ := procGetWindowRect.Call(foreground, uintptr(unsafe.Pointer(&windowRect))); ok != 0 {
		spansBeyondTarget := windowRect.Left < state.targetRect.Left ||
			windowRect.Top < state.targetRect.Top ||
			windowRect.Right > state.targetRect.Right ||
			windowRect.Bottom > state.targetRect.Bottom
		if spansBeyondTarget {
			var cursor point
			if ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok != 0 && !pointInsideRect(cursor, state.targetRect) {
				return false
			}
		}
	}
	return true
}

func findTargetMonitor() bool {
	state.targetMonitor = 0
	state.targetRect = rect{}
	if enumMonitorCallback == 0 {
		enumMonitorCallback = syscall.NewCallback(monitorEnumProc)
	}
	ok, _, _ := procEnumDisplayMonitors.Call(0, 0, enumMonitorCallback, 0)
	return ok != 0 && state.targetMonitor != 0
}

func monitorEnumProc(hMonitor, _ uintptr, _ uintptr, _ uintptr) uintptr {
	var info monitorInfoEx
	info.CbSize = uint32(unsafe.Sizeof(info))
	ok, _, _ := procGetMonitorInfoW.Call(hMonitor, uintptr(unsafe.Pointer(&info)))
	if ok == 0 {
		return 1
	}
	device := syscall.UTF16ToString(info.Device[:])
	if strings.EqualFold(device, targetDisplay) {
		state.targetMonitor = hMonitor
		state.targetRect = info.Monitor
		return 0
	}
	return 1
}

func showOverlay() {
	if state.overlayOn {
		return
	}
	width := state.targetRect.Right - state.targetRect.Left
	height := state.targetRect.Bottom - state.targetRect.Top
	if width <= 0 || height <= 0 {
		return
	}

	if state.overlay == 0 {
		overlayTitle, _ := syscall.UTF16PtrFromString(appName)
		hwnd, _, _ := procCreateWindowExW.Call(
			wsExTopmost|wsExToolWindow|wsExNoActivate,
			uintptr(unsafe.Pointer(classNamePtr)),
			uintptr(unsafe.Pointer(overlayTitle)),
			wsPopup,
			uintptr(int64(state.targetRect.Left)), uintptr(int64(state.targetRect.Top)), uintptr(width), uintptr(height),
			0, 0, state.instance, 0,
		)
		if hwnd == 0 {
			return
		}
		state.overlay = hwnd
	}

	// Register only while OLED is black. This deliberate chord quits the whole
	// app; if another app owns it, launching this EXE a second time still quits.
	mods := uintptr(modControl | modAlt | modShift | modNoRepeat)
	if ok, _, _ := procRegisterHotKey.Call(state.controller, hotkeyQuitID, mods, vkQ); ok != 0 {
		state.quitHotkeyActive = true
	}

	ok, _, _ := procSetWindowPos.Call(
		state.overlay, hwndTopmost,
		uintptr(int64(state.targetRect.Left)), uintptr(int64(state.targetRect.Top)),
		uintptr(width), uintptr(height),
		swpNoActivate|swpShowWindow,
	)
	if ok == 0 {
		unregisterQuitHotkey()
		return
	}
	state.overlayOn = true
	procShowWindow.Call(state.overlay, swShowNoActivate)
}

func hideOverlay() {
	if state.overlayOn && state.overlay != 0 {
		state.overlayOn = false
		procShowWindow.Call(state.overlay, swHide)
		if state.arrowCursor != 0 {
			procSetCursor.Call(state.arrowCursor)
		}
	}
	unregisterQuitHotkey()
}

func unregisterQuitHotkey() {
	if state.quitHotkeyActive && state.controller != 0 {
		procUnregisterHotKey.Call(state.controller, hotkeyQuitID)
		state.quitHotkeyActive = false
	}
}

func cleanup() {
	hideOverlay()
	unregisterQuitHotkey()
	if state.overlay != 0 {
		procDestroyWindow.Call(state.overlay)
		state.overlay = 0
	}
	if state.controller != 0 {
		procDestroyWindow.Call(state.controller)
		state.controller = 0
	}
	if state.blackBrush != 0 {
		procDeleteObject.Call(state.blackBrush)
		state.blackBrush = 0
	}
}

func showError(message string, err error) {
	if err != nil && err != syscall.Errno(0) {
		message += "\n\nWindows error: " + err.Error()
	}
	text, _ := syscall.UTF16PtrFromString(message)
	caption, _ := syscall.UTF16PtrFromString(appName)
	procMessageBoxW.Call(0, uintptr(unsafe.Pointer(text)), uintptr(unsafe.Pointer(caption)), mbOK|mbIconError|mbSetForeground)
}
