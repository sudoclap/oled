//go:build windows

// OLED is a small, offline Windows utility that protects one selected monitor
// with a black background and a few dim, moving ambient particles.
// It uses the Windows display and input APIs directly; no external modules,
// network access, telemetry, services, or registry writes are required.

package main

import (
	"fmt"
	"math"
	"runtime"
	"strings"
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
	whKeyboardLL        = 13

	monitorDefaultToNull = 0
	idcArrow             = 32512

	mbOK            = 0x00000000
	mbIconError     = 0x00000010
	mbSetForeground = 0x00010000

	timerController    = 1
	timerAnimation     = 2
	timerIdentify      = 3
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
	controller         uintptr
	overlay            uintptr
	overlayOn          bool
	picker             uintptr
	identifyWindow     uintptr
	identifyText       *uint16
	keyboardHook       uintptr
	keyboardHookFailed bool
	spaceSuppressed    bool
	escapeSuppressed   bool
	rawInputReady      bool
	lastTargetInputMs  uint64
	instance           uintptr
	blackBrush         uintptr
	identifyBrush      uintptr
	target             monitorCandidate
	targetMonitor      uintptr
	targetRect         rect
	lastCursor         point
	cursorKnown        bool
	previousCursor     uintptr
	animation          *particleAnimator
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
	procMonitorFromWindow            = user32.NewProc("MonitorFromWindow")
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
	procSetTextColor                 = gdi32.NewProc("SetTextColor")
	procSetBkMode                    = gdi32.NewProc("SetBkMode")
	procDrawTextW                    = user32.NewProc("DrawTextW")
)

func main() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	classNamePtr, _ = syscall.UTF16PtrFromString(windowClass)
	titlePtr, _ = syscall.UTF16PtrFromString(windowTitle)
	staticClassPtr, _ = syscall.UTF16PtrFromString("STATIC")
	buttonClassPtr, _ = syscall.UTF16PtrFromString("BUTTON")
	pickerClassPtr, _ = syscall.UTF16PtrFromString(pickerWindowClass)
	windowProcCallback = syscall.NewCallback(windowProc)
	keyboardHookCallback = syscall.NewCallback(lowLevelKeyboardProc)

	const perMonitorAwareV2 = ^uintptr(3) // DPI_AWARENESS_CONTEXT_PER_MONITOR_AWARE_V2
	if oldContext, _, callErr := procSetThreadDpiAwarenessContext.Call(perMonitorAwareV2); oldContext == 0 {
		showError("Could not enable per-monitor DPI awareness. OLED stopped to avoid covering the wrong display.", callErr)
		return
	}

	if existing, _, _ := procFindWindowW.Call(uintptr(unsafe.Pointer(classNamePtr)), uintptr(unsafe.Pointer(titlePtr))); existing != 0 {
		procPostMessageW.Call(existing, wmClose, 0, 0)
		return
	}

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

	if !registerRawInput() {
		showError("Could not register background mouse and keyboard input. OLED did not start.", syscall.GetLastError())
		cleanup()
		return
	}

	if timer, _, callErr := procSetTimer.Call(controller, timerController, uintptr(checkIntervalMs), 0); timer == 0 {
		showError("Could not start the inactivity timer.", callErr)
		cleanup()
		return
	}

	candidates, err := enumerateActiveDisplays()
	if err != nil {
		showError("Could not enumerate active Windows displays.\n\n"+err.Error(), nil)
		cleanup()
		return
	}
	state.candidates = candidates

	cfg, cfgErr := loadAppConfig()
	if cfgErr == nil && cfg.MonitorIdentity != "" {
		if candidate, found := findCandidateByIdentity(candidates, cfg.MonitorIdentity); found {
			setTarget(candidate)
		} else if !showDisplayPicker() {
			showError("The saved OLED monitor is not connected, and the display selector could not be opened.", nil)
			cleanup()
			return
		}
	} else {
		if !showDisplayPicker() {
			showError("The display selector could not be opened.", nil)
			cleanup()
			return
		}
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
	switch message {
	case wmTimer:
		if hwnd == state.controller && wParam == timerController {
			checkTargetInactivity()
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
		if hwnd == state.controller && !state.overlayOn && !hasSuppressedWakeKey() {
			removeKeyboardHook()
			return 0
		}
	case wmDisplayChange:
		if hwnd == state.controller {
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
			procKillTimer.Call(hwnd, timerController)
			hideOverlay()
			procDestroyWindow.Call(hwnd)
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
			state.controller = 0
			procPostQuitMessage.Call(0)
			return 0
		}
	}
	ret, _, _ := procDefWindowProcW.Call(hwnd, uintptr(message), wParam, lParam)
	return ret
}

func requestQuit() {
	if state.controller != 0 {
		procKillTimer.Call(state.controller, timerController)
		procPostMessageW.Call(state.controller, wmClose, 0, 0)
	}
}

func tickNow() uint64 {
	now, _, _ := procGetTickCount64.Call()
	return uint64(now)
}

func setTarget(candidate monitorCandidate) {
	state.target = candidate
	state.targetMonitor = candidate.Monitor
	state.targetRect = candidate.Rect
	state.lastTargetInputMs = tickNow()
	primeCursorBaseline()
}

func checkTargetInactivity() {
	if state.targetMonitor == 0 {
		return
	}
	trackCursorMovement()
	if state.overlayOn || state.keyboardHookFailed {
		return
	}
	if tickNow()-state.lastTargetInputMs < idleThresholdMs {
		return
	}
	showOverlay()
}

func registerRawInput() bool {
	devices := [2]rawInputDevice{
		{UsagePage: rawInputDevicePage, Usage: rawInputUsageMouse, Flags: rawInputSink, Target: state.controller},
		{UsagePage: rawInputDevicePage, Usage: rawInputUsageKeyboard, Flags: rawInputSink, Target: state.controller},
	}
	ok, _, _ := procRegisterRawInputDevices.Call(
		uintptr(unsafe.Pointer(&devices[0])), uintptr(len(devices)), unsafe.Sizeof(devices[0]),
	)
	runtime.KeepAlive(devices)
	state.rawInputReady = ok != 0
	return state.rawInputReady
}

func handleRawInput(handle uintptr) {
	if !state.rawInputReady || handle == 0 {
		return
	}
	headerSize := uint32(unsafe.Sizeof(rawInputHeader{}))
	bufferSize := uint32(len(state.rawBuffer))
	read, _, _ := procGetRawInputData.Call(
		handle, ridInput, uintptr(unsafe.Pointer(&state.rawBuffer[0])),
		uintptr(unsafe.Pointer(&bufferSize)), uintptr(headerSize),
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
		if keyboard.Message == wmKeyDown || keyboard.Message == wmSysKeyDown {
			handleTargetKeyboardActivity()
		}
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
		return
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
		return
	}
	state.lastTargetInputMs = tickNow()
	if state.overlayOn {
		hideOverlay()
	}
}

func handleTargetKeyboardActivity() {
	if foregroundInputTargetsDisplay() {
		state.lastTargetInputMs = tickNow()
	}
}

func lowLevelKeyboardProc(code int32, wParam uintptr, keyboard *lowLevelKeyboardData) uintptr {
	if code != 0 || keyboard == nil {
		return callNextKeyboardHook(code, wParam, uintptr(unsafe.Pointer(keyboard)))
	}
	vk := uint16(keyboard.VirtualKey)
	keyDown := wParam == wmKeyDown || wParam == wmSysKeyDown
	keyUp := wParam == wmKeyUp || wParam == wmSysKeyUp

	if keyDown && isSuppressedWakeKey(vk) {
		return 1
	}
	if keyUp && isSuppressedWakeKey(vk) {
		clearSuppressedWakeKey(vk)
		procPostMessageW.Call(state.controller, wmAppReleaseHook, 0, 0)
		return 1
	}
	if keyDown && state.overlayOn && isWakeKey(vk) && foregroundInputTargetsDisplay() {
		setSuppressedWakeKey(vk)
		procPostMessageW.Call(state.controller, wmAppDismissOverlay, 0, 0)
		return 1
	}
	return callNextKeyboardHook(code, wParam, uintptr(unsafe.Pointer(keyboard)))
}

func callNextKeyboardHook(code int32, wParam, lParam uintptr) uintptr {
	ret, _, _ := procCallNextHookEx.Call(state.keyboardHook, uintptr(code), wParam, lParam)
	return ret
}

func setSuppressedWakeKey(vk uint16) {
	if vk == wakeKeySpace {
		state.spaceSuppressed = true
	} else if vk == wakeKeyEscape {
		state.escapeSuppressed = true
	}
}

func clearSuppressedWakeKey(vk uint16) {
	if vk == wakeKeySpace {
		state.spaceSuppressed = false
	} else if vk == wakeKeyEscape {
		state.escapeSuppressed = false
	}
}

func isSuppressedWakeKey(vk uint16) bool {
	return (vk == wakeKeySpace && state.spaceSuppressed) || (vk == wakeKeyEscape && state.escapeSuppressed)
}

func hasSuppressedWakeKey() bool {
	return state.spaceSuppressed || state.escapeSuppressed
}

func installKeyboardHook() bool {
	if state.keyboardHook != 0 {
		return true
	}
	hook, _, callErr := procSetWindowsHookExW.Call(whKeyboardLL, keyboardHookCallback, state.instance, 0)
	if hook == 0 {
		state.keyboardHookFailed = true
		showError("Could not install the temporary wake-key hook. The OLED overlay was not shown.", callErr)
		return false
	}
	state.keyboardHook = hook
	return true
}

func removeKeyboardHook() {
	if state.keyboardHook != 0 {
		procUnhookWindowsHookEx.Call(state.keyboardHook)
		state.keyboardHook = 0
	}
}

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
		spansBeyondTarget := windowRect.Left < state.targetRect.Left || windowRect.Top < state.targetRect.Top ||
			windowRect.Right > state.targetRect.Right || windowRect.Bottom > state.targetRect.Bottom
		if spansBeyondTarget {
			var cursor point
			if ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok != 0 && !pointInsideRect(cursor, state.targetRect) {
				return false
			}
		}
	}
	return true
}

func showDisplayPicker() bool {
	if len(state.candidates) == 0 {
		return false
	}
	if state.picker != 0 {
		procDestroyWindow.Call(state.picker)
		state.picker = 0
	}
	windowHeight := int32(112 + len(state.candidates)*62)
	pickerTitle, _ := syscall.UTF16PtrFromString("OLED - Select display")
	picker, _, _ := procCreateWindowExW.Call(
		wsExAppWindow,
		uintptr(unsafe.Pointer(pickerClassPtr)),
		uintptr(unsafe.Pointer(pickerTitle)),
		wsCaption|wsSysMenu|wsVisible,
		100, 100, 720, uintptr(windowHeight),
		0, 0, state.instance, 0,
	)
	runtime.KeepAlive(pickerTitle)
	if picker == 0 {
		return false
	}
	state.picker = picker

	instruction, _ := syscall.UTF16PtrFromString("Choose the OLED monitor. Identify marks the physical screen; candidate numbers are local to this list.")
	createPickerControl(staticClassPtr, instruction, wsChild|wsVisible, 18, 14, 675, 28, picker, 0)

	for i, candidate := range state.candidates {
		detail := fmt.Sprintf("Candidate %d  |  %s  |  %d x %d px", i+1, candidate.FriendlyName, candidate.Width, candidate.Height)
		if candidate.Primary {
			detail += "  |  primary"
		}
		label, _ := syscall.UTF16PtrFromString(detail)
		y := int32(52 + i*62)
		createPickerControl(staticClassPtr, label, wsChild|wsVisible, 18, y+5, 425, 30, picker, 0)

		identifyLabel, _ := syscall.UTF16PtrFromString("Identify")
		identifyID := pickerIdentifyBase + i*2
		createPickerControl(buttonClassPtr, identifyLabel, wsChild|wsVisible|wsTabStop, 455, y, 92, 32, picker, uintptr(identifyID))

		selectLabel, _ := syscall.UTF16PtrFromString("Use display")
		selectID := identifyID + 1
		createPickerControl(buttonClassPtr, selectLabel, wsChild|wsVisible|wsTabStop, 554, y, 125, 32, picker, uintptr(selectID))
	}
	procUpdateWindow.Call(picker)
	return true
}

func createPickerControl(className, text *uint16, style uintptr, x, y, width, height int32, parent, controlID uintptr) uintptr {
	window, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(text)),
		style,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height),
		parent, controlID, state.instance, 0,
	)
	runtime.KeepAlive(className)
	runtime.KeepAlive(text)
	return window
}

func handlePickerCommand(controlID uint16) {
	if controlID < pickerIdentifyBase {
		return
	}
	index := int(controlID-pickerIdentifyBase) / 2
	if index < 0 || index >= len(state.candidates) {
		return
	}
	if (controlID-pickerIdentifyBase)%2 == 0 {
		showIdentifyMarker(state.candidates[index], index+1)
		return
	}

	candidate := state.candidates[index]
	if err := saveAppConfig(appConfig{MonitorIdentity: candidate.IdentityKey}); err != nil {
		showError("Could not save the selected monitor. OLED will use it for this session only.\n\n"+err.Error(), nil)
	}
	if state.picker != 0 {
		procDestroyWindow.Call(state.picker)
		state.picker = 0
	}
	setTarget(candidate)
}

func showIdentifyMarker(candidate monitorCandidate, displayNumber int) {
	if state.identifyWindow != 0 {
		procDestroyWindow.Call(state.identifyWindow)
		state.identifyWindow = 0
	}
	label := fmt.Sprintf("OLED DISPLAY CHECK  •  CANDIDATE %d\n%s", displayNumber, candidate.FriendlyName)
	state.identifyText, _ = syscall.UTF16PtrFromString(label)
	identifyTitlePtr, _ := syscall.UTF16PtrFromString(identifyWindowTitle)
	marker, _, _ := procCreateWindowExW.Call(
		wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(classNamePtr)),
		uintptr(unsafe.Pointer(identifyTitlePtr)),
		wsPopup,
		uintptr(candidate.Rect.Left+28), uintptr(candidate.Rect.Top+28), 360, 104,
		0, 0, state.instance, 0,
	)
	runtime.KeepAlive(identifyTitlePtr)
	if marker == 0 {
		return
	}
	state.identifyWindow = marker
	procSetWindowPos.Call(marker, hwndTopmost, uintptr(candidate.Rect.Left+28), uintptr(candidate.Rect.Top+28), 360, 104, swpNoActivate|swpShowWindow)
	procShowWindow.Call(marker, swShowNoActivate)
	if timer, _, timerErr := procSetTimer.Call(marker, timerIdentify, identifyDuration, 0); timer == 0 {
		procDestroyWindow.Call(marker)
		showError("Could not start the display identification timer. The marker was closed.", timerErr)
		return
	}
	procInvalidateRect.Call(marker, 0, 0)
}

func paintIdentifyWindow(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	var client rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&client)), state.identifyBrush)
	procSetBkMode.Call(hdc, transparent)
	procSetTextColor.Call(hdc, colorRef(colorRGB{R: 224, G: 239, B: 246}))
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(state.identifyText)), ^uintptr(0), uintptr(unsafe.Pointer(&client)), dtCenter|dtVCenter|dtWordBreak)
	procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}

func handleDisplayChange() {
	hideOverlay()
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
	state.targetMonitor = 0
	state.targetRect = rect{}
	if !showDisplayPicker() {
		showError("The selected OLED monitor is no longer available. Restart OLED after reconnecting the display.", nil)
		requestQuit()
	}
}

func findCandidateByIdentity(candidates []monitorCandidate, identity string) (monitorCandidate, bool) {
	for _, candidate := range candidates {
		if strings.EqualFold(candidate.IdentityKey, identity) {
			return candidate, true
		}
	}
	return monitorCandidate{}, false
}

func showOverlay() {
	if state.overlayOn || state.targetMonitor == 0 {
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
		runtime.KeepAlive(overlayTitle)
		if hwnd == 0 {
			return
		}
		state.overlay = hwnd
	}
	if !installKeyboardHook() {
		return
	}

	state.previousCursor, _, _ = procGetCursor.Call()
	ok, _, _ := procSetWindowPos.Call(
		state.overlay, hwndTopmost,
		uintptr(int64(state.targetRect.Left)), uintptr(int64(state.targetRect.Top)),
		uintptr(width), uintptr(height), swpNoActivate|swpShowWindow,
	)
	if ok == 0 {
		removeKeyboardHook()
		state.previousCursor = 0
		return
	}
	state.animation = newParticleAnimator(width, height)
	state.overlayOn = true
	procShowWindow.Call(state.overlay, swShowNoActivate)
	if timer, _, _ := procSetTimer.Call(state.overlay, timerAnimation, uintptr(animationIntervalMs), 0); timer == 0 {
		hideOverlay()
		return
	}
	procInvalidateRect.Call(state.overlay, 0, 0)
}

func paintOverlay(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&ps.Paint)), state.blackBrush)
	if state.animation != nil {
		drawParticles(hdc, state.animation)
	}
	procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}

func drawParticles(hdc uintptr, animation *particleAnimator) {
	brush, _, _ := procGetStockObject.Call(stockDCBrush)
	pen, _, _ := procGetStockObject.Call(stockDCPen)
	oldBrush, _, _ := procSelectObject.Call(hdc, brush)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)

	for _, p := range animation.particles {
		fade := p.brightness()
		if fade <= 0.01 {
			continue
		}
		cx := int32(math.Round(p.X))
		cy := int32(math.Round(p.Y))
		baseRadius := int32(math.Max(1, math.Round(p.Radius)))

		drawParticleDisc(hdc, cx, cy, baseRadius*3, scaledColor(p.Color, fade*0.10))
		drawParticleDisc(hdc, cx, cy, baseRadius*2, scaledColor(p.Color, fade*0.24))
		drawParticleDisc(hdc, cx, cy, baseRadius, scaledColor(p.Color, fade*0.55))
		drawParticleDisc(hdc, cx, cy, 1, scaledColor(p.Color, fade*0.82))
	}

	procSelectObject.Call(hdc, oldBrush)
	procSelectObject.Call(hdc, oldPen)
}

func drawParticleDisc(hdc uintptr, centerX, centerY, radius int32, color colorRGB) {
	if radius < 1 {
		radius = 1
	}
	colorValue := colorRef(color)
	procSetDCBrushColor.Call(hdc, colorValue)
	procSetDCPenColor.Call(hdc, colorValue)
	left, top := centerX-radius, centerY-radius
	right, bottom := centerX+radius+1, centerY+radius+1
	procEllipse.Call(hdc, uintptr(left), uintptr(top), uintptr(right), uintptr(bottom))
}

func hideOverlay() {
	if state.overlayOn && state.overlay != 0 {
		state.overlayOn = false
		procKillTimer.Call(state.overlay, timerAnimation)
		procShowWindow.Call(state.overlay, swHide)
		if state.previousCursor != 0 {
			procSetCursor.Call(state.previousCursor)
			state.previousCursor = 0
		}
	}
	state.animation = nil
	if !hasSuppressedWakeKey() {
		removeKeyboardHook()
	}
}

func cleanup() {
	hideOverlay()
	removeKeyboardHook()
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

func _unusedReferenceForStringPackage() {
	_ = strings.EqualFold
}
