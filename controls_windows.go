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

func canStartManually() bool {
	selecting := state.picker != 0 || state.hotkey.dialog != 0
	return state.controls.canStart(state.session, state.target.Monitor != 0, selecting, state.exiting)
}

func canMonitor() bool {
	return canStartManually() && state.controls.automatic(state.config.preferences)
}

func dismissScreensaver() {
	state.idle.reset(tickNow())
	hideOverlay()
	if !canMonitor() {
		stopTracking()
	}
}

func startScreensaver(manual bool) {
	if !canStartManually() || (!manual && !canMonitor()) || state.overlayOn {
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
			// Manual-only and paused modes track input only while the saver is visible.
			if !startTracking() {
				return
			}
			state.guard = mouseGuard{origin: state.lastCursor, armed: manual && state.cursorKnown && pointInsideRect(state.lastCursor, state.target.Rect)}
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
	text := fmt.Sprintf("OLED Comet v%s (rev. %s)  ·  Windows x64\nOne screen takes a break. You keep working.\n\n%s\n%s  ·  Idle timeout: %s\n\nBuilt by sudoclap  ·  MIT License", strings.TrimSpace(versionText), strings.TrimSpace(revisionText), displaySummary(), currentStatus().label, state.config.description())
	showDialog("About "+appName, text, mbOK|mbIconInfo|mbSetForeground)
}

// Use a non-activating window. A timed message box could steal typing
// focus or close a different dialog from the same thread.
func showStartupNotice() {
	if !canStartManually() {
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
	state.noticeText, _ = syscall.UTF16PtrFromString("OLED Comet is running  ·  " + displaySummary() + "\n" + state.config.description() + "\nRight-click the tray icon for controls")
	if timer, _, _ := procSetTimer.Call(hwnd, timerNotice, 4000, 0); timer == 0 {
		closeNotice()
		return
	}
	showBanner(hwnd, state.target.Rect, 490, 112, true)
}

func closeNotice() {
	if state.notice != 0 {
		procKillTimer.Call(state.notice, timerNotice)
		procDestroyWindow.Call(state.notice)
		state.notice = 0
		state.noticeText = nil
	}
}
