package main

import (
	_ "embed"
	"fmt"
	"strings"
	"syscall"
	"unsafe"
)

//go:embed VERSION
var versionText string

//go:embed REVISION
var revisionText string

const (
	appIconID      = 101
	menuStart      = 41003
	menuDismiss    = 41004
	menuPause      = 41005
	menuResume     = 41006
	menuChange     = 41007
	timerNotice    = 5
	wmLeftButtonUp = 0x0202
)

func canMonitor() bool {
	return state.controls.canMonitor(state.session, state.target.Monitor != 0, state.picker != 0, state.exiting)
}

func setManualPause(paused bool) {
	if state.session.paused() || state.picker != 0 || state.exiting || state.target.Monitor == 0 {
		return
	}
	state.controls.manualPause = paused
	if paused {
		stopMonitoring()
		updateTrayStatus()
		return
	}
	// Revalidate even when the desktop changed without a notification.
	handleDisplayChange()
}

func dismissScreensaver() {
	state.idle.reset(tickNow())
	hideOverlay()
}

func startScreensaver(manual bool) {
	if !canMonitor() || state.overlayOn {
		return
	}
	closeNotice()
	displays, err := enumerateActiveDisplays()
	if err != nil {
		pauseMonitoring("Could not verify the selected display.", err)
		return
	}
	for _, d := range displays {
		if sameDisplay(d, state.target) {
			state.idle.reset(tickNow())
			primeCursorBaseline()
			state.guard = mouseGuard{
				origin: state.lastCursor,
				armed:  manual && state.cursorKnown && pointInsideRect(state.lastCursor, state.target.Rect),
			}
			showOverlay()
			return
		}
	}
	handleDisplayChange()
}

func displaySummary() string {
	if state.target.Monitor == 0 {
		return "No display selected"
	}
	return fmt.Sprintf("%s  ·  %d × %d", state.target.FriendlyName, state.target.Width, state.target.Height)
}

func showAbout() {
	if state.exiting {
		return
	}
	closeNotice()
	text := fmt.Sprintf("OLED v%s (rev. %s)  ·  Windows x64\nOne screen takes a break. You keep working.\n\n%s\n%s  ·  Idle timeout: %s\n\nBuilt by sudoclap  ·  MIT License", strings.TrimSpace(versionText), strings.TrimSpace(revisionText), displaySummary(), currentStatus().label, idleDescription())
	showDialog("About OLED", text, mbOK|mbIconInfo|mbSetForeground)
}

// Use a non-activating window. A timed message box could steal typing
// focus or close a different dialog from the same thread.
func showStartupNotice() {
	if !canMonitor() {
		return
	}
	width, height := min(state.target.Width, int32(490)), int32(100)
	x := state.target.Rect.Left + (state.target.Width-width)/2
	y := state.target.Rect.Top + 28
	hwnd, _, _ := procCreateWindowExW.Call(
		wsExNoActivate|wsExToolWindow|wsExTopmost,
		uintptr(unsafe.Pointer(classNamePtr)), 0, wsPopup,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height),
		0, 0, state.instance, 0,
	)
	if hwnd == 0 {
		return
	}
	state.notice = hwnd
	state.noticeText, _ = syscall.UTF16PtrFromString("OLED is running  ·  " + displaySummary() + "\n" + idleDescription() + "\nRight-click the tray icon for controls")
	if timer, _, _ := procSetTimer.Call(hwnd, timerNotice, 4000, 0); timer == 0 {
		closeNotice()
		return
	}
	procShowWindow.Call(hwnd, swShowNoActivate)
}

func closeNotice() {
	if state.notice != 0 {
		procKillTimer.Call(state.notice, timerNotice)
		procDestroyWindow.Call(state.notice)
		state.notice = 0
		state.noticeText = nil
	}
}
