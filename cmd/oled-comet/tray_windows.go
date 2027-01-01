package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

const (
	wmNull          = 0x0000
	wmRButtonUp     = 0x0205
	wmLButtonDblClk = 0x0203

	nimAdd    = 0x00000000
	nimModify = 0x00000001
	nimDelete = 0x00000002

	nifMessage = 0x00000001
	nifIcon    = 0x00000002
	nifTip     = 0x00000004

	mfString       = 0x00000000
	mfGray         = 0x00000001
	mfSeparator    = 0x00000800
	tpmRightButton = 0x0002
	tpmReturnCmd   = 0x0100

	menuAbout = 41001
	menuExit  = 41002
)

type notifyIconDataW struct {
	CbSize           uint32
	HWnd             uintptr
	UID              uint32
	Flags            uint32
	CallbackMessage  uint32
	Icon             uintptr
	Tip              [128]uint16
	State            uint32
	StateMask        uint32
	Info             [256]uint16
	TimeoutOrVersion uint32
	InfoTitle        [64]uint16
	InfoFlags        uint32
	GUID             [16]byte
	BalloonIcon      uintptr
}

var (
	shell32 = systemDLL("shell32.dll")

	procShellNotifyIconW    = shell32.NewProc("Shell_NotifyIconW")
	procLoadImageW          = user32.NewProc("LoadImageW")
	procGetSystemMetrics    = user32.NewProc("GetSystemMetrics")
	procLoadIconW           = user32.NewProc("LoadIconW")
	procCreatePopupMenu     = user32.NewProc("CreatePopupMenu")
	procAppendMenuW         = user32.NewProc("AppendMenuW")
	procTrackPopupMenu      = user32.NewProc("TrackPopupMenu")
	procDestroyMenu         = user32.NewProc("DestroyMenu")
	procSetForegroundWindow = user32.NewProc("SetForegroundWindow")
	procGetCursorPosForMenu = user32.NewProc("GetCursorPos")
)

// activateMonitoringUX makes the running controller visible and explains its lifetime.
func activateMonitoringUX(firstChoice bool) {
	if state.ready {
		return
	}
	state.theme = readTrayTheme()
	if !sendTray(true) {
		showError("Could not add the OLED Comet tray icon. OLED Comet will stop instead of running without a visible way to check or exit the application.", nil)
		requestQuit()
		return
	}
	state.ready = true
	state.trayAdded = true
	if state.controls.failed || state.session.paused() {
		return
	}

	if !firstChoice {
		showRunningStatus()
		return
	}
	details := "Idle timeout: " + state.config.description() + "."
	if state.config.Timeout == "manual" {
		details = "Manual only. Choose Start now from the tray."
	} else if state.config.RespectFullscreen {
		details += "\nFullscreen on this display delays automatic starts."
	}
	showInfo("OLED Comet is running.\n\n" + displaySummary() + "\n" + details + "\n\nRight-click the tray icon for settings, display selection or exit.")
}

func sendTray(add bool) bool {
	status := currentStatus()
	size := trayIconSize()
	icon := loadTrayIcon(state.instance, state.theme, status.symbol, size)
	if icon == 0 && state.theme != tealTray {
		icon = loadTrayIcon(state.instance, tealTray, status.symbol, size)
	}
	if icon == 0 {
		return false
	}
	defer destroyIcon.Call(icon)
	data := makeNotifyIconData(nifMessage | nifIcon | nifTip)
	data.CallbackMessage = wmAppTray
	data.Icon = icon
	setNotifyTooltip(&data, appName+" - "+status.label)
	action := uintptr(nimModify)
	if add {
		action = nimAdd
	}
	ok, _, _ := procShellNotifyIconW.Call(action, uintptr(unsafe.Pointer(&data)))
	runtime.KeepAlive(&data)
	return ok != 0
}

func makeNotifyIconData(flags uint32) notifyIconDataW {
	return notifyIconDataW{
		CbSize: uint32(unsafe.Sizeof(notifyIconDataW{})),
		HWnd:   state.controller,
		UID:    1,
		Flags:  flags,
	}
}

func setNotifyTooltip(data *notifyIconDataW, text string) {
	for i := range data.Tip {
		data.Tip[i] = 0
	}
	encoded, _ := syscall.UTF16FromString(text)
	if len(encoded) > len(data.Tip) {
		encoded = encoded[:len(data.Tip)-1]
	}
	copy(data.Tip[:], encoded)
}

func currentStatus() trayStatus {
	if state.hotkey.dialog != 0 {
		return trayStatus{"Choosing shortcut", symbolPaused}
	}
	if !state.overlayOn && canStartManually() {
		if state.controls.manualPause {
			return trayStatus{pauseLabel(), symbolPaused}
		}
		if state.config.Timeout == "manual" {
			return trayStatus{"Manual only", symbolMonitoring}
		}
	}
	if state.overlayOn && canStartManually() {
		return trayStatus{"Screensaver active", symbolActive}
	}
	if state.idle.fullscreen && canMonitor() && !state.overlayOn {
		return trayStatus{"Fullscreen detected", symbolMonitoring}
	}
	return state.controls.status(state.target.Monitor != 0, state.picker != 0, state.session.paused(), state.overlayOn)
}

func refreshTray() {
	state.theme = readTrayTheme()
	updateTrayStatus()
}

func updateTrayStatus() {
	syncTray(false)
}

func syncTray(timerTick bool) {
	if !state.ready || state.exiting || state.controller == 0 {
		return
	}
	ok := publishTray(state.trayAdded, sendTray)
	if ok {
		state.trayAdded = true
	}
	switch state.trayRecovery.result(ok, timerTick) {
	case trayCancelTimer:
		procKillTimer.Call(state.controller, timerTrayRestore)
	case trayStartTimer:
		if timer, _, _ := procSetTimer.Call(state.controller, timerTrayRestore, 1000, 0); timer == 0 {
			stopWithoutTray()
		}
	case trayStop:
		stopWithoutTray()
	}
}

func stopWithoutTray() {
	beginExit()
	procKillTimer.Call(state.controller, timerTrayRestore)
	showError("OLED Comet stopped monitoring because the tray icon could not be restored. Restart OLED Comet when the taskbar is available.", nil)
	requestQuit()
}

func removeTrayIcon() {
	if !state.trayAdded {
		return
	}
	data := makeNotifyIconData(0)
	procShellNotifyIconW.Call(nimDelete, uintptr(unsafe.Pointer(&data)))
	runtime.KeepAlive(&data)
	state.trayAdded = false
}

func showTrayMenu() {
	if state.menuOpen {
		return
	}
	state.menuOpen = true
	defer func() { state.menuOpen = false }()
	if !state.trayAdded || state.controller == 0 || state.exiting {
		return
	}
	menu, _, _ := procCreatePopupMenu.Call()
	if menu == 0 {
		return
	}
	defer procDestroyMenu.Call(menu)

	appendTrayMenuItem(menu, mfString|mfGray, 0, displaySummary())
	appendTrayMenuItem(menu, mfString|mfGray, 0, currentStatus().label)
	procAppendMenuW.Call(menu, mfSeparator, 0, 0)
	// The shortcut picker owns settings until it closes. Exit stays available.
	if state.hotkey.dialog == 0 {
		appendControls(menu)
		appendTrayMenuItem(menu, mfString, menuChange, "Change display...")
		procAppendMenuW.Call(menu, mfSeparator, 0, 0)
		appendTrayMenuItem(menu, mfString, menuAbout, "About")
	}
	appendTrayMenuItem(menu, mfString, menuExit, "Exit")

	var cursor point
	if ok, _, _ := procGetCursorPosForMenu.Call(uintptr(unsafe.Pointer(&cursor))); ok == 0 {
		return
	}
	previous, _, _ := procGetForegroundWindow.Call()
	procSetForegroundWindow.Call(state.controller)
	selected, _, _ := procTrackPopupMenu.Call(
		menu,
		tpmRightButton|tpmReturnCmd,
		uintptr(int64(cursor.X)),
		uintptr(int64(cursor.Y)),
		0,
		state.controller,
		0,
	)
	procPostMessageW.Call(state.controller, wmNull, 0, 0)

	if foreground, _, _ := procGetForegroundWindow.Call(); foreground == state.controller && previous != 0 {
		procSetForegroundWindow.Call(previous)
	}
	if state.exiting || (state.session.paused() && selected != menuExit) {
		return
	}
	switch uint32(selected) {
	case menuStart:
		startScreensaver(true)
	case menuDismiss:
		dismissScreensaver()
	case menuPause:
		pauseFor(0)
	case menuPause15:
		pauseFor(15)
	case menuPause30:
		pauseFor(30)
	case menuPause60:
		pauseFor(60)
	case menuResume:
		resumeMonitoring()
	case menuChange:
		changeDisplay()
	case menuAbout:
		showAbout()
	case menuExit:
		requestQuit()
	default:
		if selected != 0 {
			changeSettings(selected)
		}
	}
}

func appendTrayMenuItem(menu uintptr, flags uint32, id uintptr, label string) bool {
	text, _ := syscall.UTF16PtrFromString(label)
	ok, _, _ := procAppendMenuW.Call(menu, uintptr(flags), id, uintptr(unsafe.Pointer(text)))
	runtime.KeepAlive(text)
	return ok != 0
}
