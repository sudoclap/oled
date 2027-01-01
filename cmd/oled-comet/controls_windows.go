package main

import (
	_ "embed"
	"fmt"
	"strings"
	"syscall"
	"time"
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
	closeNotice()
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

// Use one non-activating banner. Repeated launches replace it instead of
// nesting dialogs or changing the idle deadline.
func showRunningStatus() {
	if state.exiting || state.session.paused() {
		return
	}
	if state.picker != 0 {
		procSetForegroundWindow.Call(state.picker)
		return
	}
	if state.hotkey.dialog != 0 {
		procSetForegroundWindow.Call(state.hotkey.dialog)
		return
	}
	if !state.ready {
		return
	}
	if state.target.Monitor == 0 {
		showInfo("Waiting for display. Choose Change display... from the tray.")
		return
	}
	closeNotice()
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
	state.noticeText, _ = syscall.UTF16PtrFromString(statusNoticeText())
	if timer, _, _ := procSetTimer.Call(hwnd, timerNotice, 4000, 0); timer == 0 {
		closeNotice()
		return
	}
	showBanner(hwnd, state.target.Rect, 490, 112, true)
}

func statusNoticeText() string {
	status := currentStatus().label
	details := state.config.description()
	if details == status {
		details = "Choose Start now from the tray."
	}
	return appName + "  ·  " + status + "\n" + displaySummary() + "\n" + details
}

func closeNotice() {
	if state.notice != 0 {
		procKillTimer.Call(state.notice, timerNotice)
		procDestroyWindow.Call(state.notice)
		state.notice = 0
		state.noticeText = nil
	}
}

const timerPause = 6

// The pause deadline is separate from monitoring. Locking the session or
// manually showing the saver must not cancel the user's pause.
func pauseFor(minutes uint64) {
	if !canStartManually() {
		return
	}
	until := uint64(0)
	if minutes != 0 {
		delay := minutes * 60000
		until = tickNow() + delay
		if id, _, err := procSetTimer.Call(state.controller, timerPause, uintptr(delay), 0); id == 0 {
			showError("Could not schedule a pause.", err)
			return
		}
	}
	state.controls.manualPause = true
	state.controls.pauseUntil = until
	stopMonitoring()
	updateTrayStatus()
}

func resumeMonitoring() {
	procKillTimer.Call(state.controller, timerPause)
	state.controls.manualPause = false
	state.controls.pauseUntil = 0
	handleDisplayChange()
}

func expirePause() {
	now := tickNow()
	if !state.controls.expire(now) {
		return
	}
	procKillTimer.Call(state.controller, timerPause)
	if !state.overlayOn {
		state.idle.reset(now)
		startMonitoring()
	}
	updateTrayStatus()
}

func pauseLabel() string {
	until := state.controls.pauseUntil
	if now := tickNow(); until > now {
		return "Paused until " + time.Now().Add(time.Duration(until-now)*time.Millisecond).Format("15:04")
	}
	return "Paused"
}
