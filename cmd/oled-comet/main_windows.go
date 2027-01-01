//go:build windows

// OLED Comet is a small, offline Windows utility that protects one selected monitor
// with a black background and a few dim, moving ambient comets.
// It uses the Windows display and input APIs directly; no external modules,
// network access, telemetry, services, or registry writes are required.

package main

import (
	"os"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

type trayState struct {
	menuOpen          bool
	trayAdded         bool
	theme             trayTheme
	trayRecovery      trayRecovery
	taskbarCreatedMsg uint32
}

type pickerState struct {
	picker         uintptr
	identifyWindow uintptr
	identifyText   *uint16
	restoreOverlay bool
	candidates     []monitorCandidate
	notice         uintptr
	noticeText     *uint16
}

type paintState struct {
	previousCursor uintptr
	animation      *cometAnimator
	tileHeader     bitmapHeader
	damage         rect
	blackBrush     uintptr
	identifyBrush  uintptr
}

type pointerState struct {
	guard        mouseGuard
	lastCursor   point
	cursorKnown  bool
	rawBuffer    [128]byte
	rawSize      uint32
	cursorSample point
}

// All controller state belongs to the locked Windows message thread.
type appState struct {
	trayState
	pickerState
	paintState
	pointerState
	config              appConfig
	hotkey              hotkeyState
	session             sessionState
	sessionRegistered   bool
	displayNotification uintptr
	exiting             bool
	cleanupFailure      string
	shutdownStarted     bool
	controller          uintptr
	overlay             uintptr
	ready               bool
	overlayOn           bool
	keyboardHook        uintptr
	controls            controls
	suppressedKeys      [256]bool
	modifiers           modifierState
	rawInputReady       bool
	idle                idleTracker
	instance            uintptr
	instanceMutex       uintptr
	instanceMutexOwned  bool
	target              monitorCandidate
}

var state appState
var classNamePtr *uint16
var titlePtr *uint16
var windowProcCallback uintptr
var keyboardHookCallback uintptr

func main() {
	if len(os.Args) > 1 {
		showError("Start OLED Comet without command-line arguments.", nil)
		return
	}

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	classNamePtr, _ = syscall.UTF16PtrFromString(windowClass)
	titlePtr, _ = syscall.UTF16PtrFromString(windowTitle)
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
		showError("Could not enable per-monitor DPI awareness. OLED Comet stopped to avoid covering the wrong display.", callErr)
		return
	}

	ownsMutex, mutexErr := acquireSingleInstanceMutex()
	if mutexErr != nil {
		showError("Could not establish the OLED Comet single-instance lock.", mutexErr)
		return
	}
	if !ownsMutex {
		controller := waitForControllerWindow()
		if controller == 0 {
			closeInstanceMutexHandle()
			showError("Another OLED Comet instance owns the application lock, but its controller window could not be found. No second instance was started.", nil)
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
			showError("Could not register the OLED Comet window class.", callErr)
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
		showError("Could not watch session changes. OLED Comet did not start.", err)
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
		showError("Could not read the OLED Comet configuration. No existing configuration was changed. Check or remove %LOCALAPPDATA%\\OLED Comet\\config.json, then start OLED Comet again.\n\n"+cfgErr.Error(), nil)
		cleanup()
		return
	}
	state.config = cfg
	if cfg.MonitorIdentity != "" {
		if candidate, found := findCandidateByIdentity(candidates, cfg.MonitorIdentity); found {
			setTarget(candidate)
			activateMonitoringUX(false)
		} else if !showDisplayPicker() {
			showError("The saved monitor is not connected, and the display selector could not be opened.", nil)
			cleanup()
			return
		}
	} else if !showDisplayPicker() {
		showError("The display selector could not be opened.", nil)
		cleanup()
		return
	}

	// Optional. Lock and suspend handling also works without display events.
	state.displayNotification, _, _ = registerPower.Call(controller, uintptr(unsafe.Pointer(&sessionDisplayStatus)), 0)
	if !state.exiting {
		restoreHotkey()
	}
	var message msg
	for {
		ret, _, _ := procGetMessageW.Call(uintptr(unsafe.Pointer(&message)), 0, 0, 0)
		if int32(ret) == -1 {
			showError("Could not read the Windows message queue. OLED Comet will stop.", nil)
			break
		}
		if ret == 0 {
			break
		}
		if state.hotkey.dialog != 0 && shortcutMessage(&message) {
			continue
		}
		if state.picker != 0 {
			if handled, _, _ := procIsDialogMessageW.Call(state.picker, uintptr(unsafe.Pointer(&message))); handled != 0 {
				continue
			}
		}
		procTranslateMessage.Call(uintptr(unsafe.Pointer(&message)))
		procDispatchMessageW.Call(uintptr(unsafe.Pointer(&message)))
	}
	cleanup()
	if state.cleanupFailure != "" {
		showTimedNotice("OLED Comet stopped after Windows could not release " + state.cleanupFailure + ". Restart the app to try again.")
	}
}

func windowProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if state.ready && state.taskbarCreatedMsg != 0 && message == state.taskbarCreatedMsg && hwnd == state.controller {
		if !state.exiting {
			state.trayAdded = false
			refreshTray()
		}
		return 0
	}
	if hwnd == state.notice && hwnd != 0 {
		switch message {
		case wmDestroy:
			state.notice = 0
			state.noticeText = nil
			return 0
		case wmPaint:
			paintBanner(hwnd, state.noticeText)
			return 0
		case wmLeftButtonUp, wmTimer:
			closeNotice()
			return 0
		}
	}
	switch message {
	case wmSettingChange, wmThemeChanged, wmSysColorChange, wmDpiChanged:
		if hwnd == state.controller && state.ready && !state.exiting {
			refreshTray()
		}
	case wmSessionChange, wmPowerBroadcast:
		if hwnd == state.controller {
			if message == wmPowerBroadcast && wParam == powerSettingChange {
				if state.displayNotification != 0 {
					handleDisplayPower(lParam)
				}
			} else {
				handleSessionEvent(message, wParam)
			}
			if message == wmPowerBroadcast {
				return 1
			}
			return 0
		}
	case wmHotkey:
		if hwnd == state.controller && wParam == state.hotkey.id && wParam != 0 && !state.menuOpen && state.hotkey.dialog == 0 {
			if state.overlayOn {
				dismissScreensaver()
			} else {
				startScreensaver(true)
			}
			return 0
		}
	case wmTimer:
		if hwnd == state.controller && wParam == timerPause {
			expirePause()
			return 0
		}
		if hwnd == state.controller && wParam == timerController {
			checkTargetInactivity()
			return 0
		}
		if hwnd == state.controller && wParam == timerTrayRestore {
			if state.trayRecovery.remaining > 0 && !state.exiting {
				state.theme = readTrayTheme()
				syncTray(true)
			}
			return 0
		}
		if hwnd == state.overlay && wParam == timerAnimation && state.overlayOn {
			if state.animation != nil {
				dirty := state.animation.tick(time.Now())
				for _, area := range dirty {
					state.animation.pieces(area, func(region rect) {
						state.damage = region
						procInvalidateRect.Call(hwnd, uintptr(unsafe.Pointer(&state.damage)), 0)
					})
				}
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
	case wmAppDismissOverlay:
		if hwnd == state.controller && state.overlayOn {
			dismissScreensaver()
			return 0
		}
	case wmAppReleaseHook:
		if hwnd == state.controller && !state.overlayOn && !hasSuppressedKeys() {
			removeKeyboardHook()
			return 0
		}
	case wmAppStatus:
		if hwnd == state.controller {
			showRunningStatus()
			return 0
		}
	case wmAppTray:
		if hwnd == state.controller {
			switch uint32(lParam) {
			case wmRButtonUp:
				showTrayMenu()
			case wmLButtonDblClk:
				showAbout()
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
			paintBanner(hwnd, state.identifyText)
			return 0
		}
	case wmEraseBkgnd:
		if hwnd == state.overlay || hwnd == state.identifyWindow {
			return 1
		}
	case wmClose:
		if hwnd == state.overlay && hwnd != 0 {
			if state.overlayOn {
				dismissScreensaver()
			}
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
		if hwnd == state.overlay {
			state.overlay = 0
			// The HWND is already gone. Reset logical state without touching it.
			if state.overlayOn {
				dismissScreensaver()
			}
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
		// WM_DESTROY normally ends the message loop. If destruction failed,
		// stop the loop explicitly and let cleanup retry once.
		if ok, _, _ := procDestroyWindow.Call(state.controller); ok != 0 {
			return
		}
	}
	procPostQuitMessage.Call(0)
}

func tickNow() uint64 {
	now, _, _ := procGetTickCount64.Call()
	return uint64(now)
}

func setTarget(candidate monitorCandidate) {
	state.target = candidate
	state.controls.failed = false
	state.idle.reset(tickNow())
	startMonitoring()
	updateTrayStatus()
}

func checkTargetInactivity() {
	if !state.overlayOn && !canMonitor() {
		return
	}
	trackCursorMovement()
	if state.overlayOn || !canMonitor() || state.menuOpen {
		return
	}
	waiting := state.idle.fullscreen
	start := state.idle.shouldStart(tickNow(), state.config.preferences, fullscreenOnTarget)
	if waiting != state.idle.fullscreen {
		updateTrayStatus()
	}
	if start {
		startScreensaver(false)
	}
}

func handleDisplayChange() {
	if state.exiting {
		return
	}
	closeShortcutDialog()
	state.restoreOverlay = false
	state.target = monitorCandidate{IdentityKey: state.target.IdentityKey}
	stopMonitoring()
	if state.exiting {
		return
	}
	updateTrayStatus()
	if state.identifyWindow != 0 {
		procDestroyWindow.Call(state.identifyWindow)
		state.identifyWindow = 0
	}
	candidates, err := enumerateActiveDisplays()
	if err != nil {
		showError("Windows display configuration changed, but OLED Comet could not refresh the display list.\n\n"+err.Error(), nil)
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
		activateMonitoringUX(false)
		return
	}
	if !showDisplayPicker() {
		showError("The selected monitor is no longer available. Restart OLED Comet after reconnecting the display.", nil)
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
