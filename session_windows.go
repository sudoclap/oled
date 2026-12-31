package main

import (
	"path/filepath"
	"syscall"
	"unsafe"
)

var (
	// Bootstrap with Windows' built-in kernel32, then use absolute paths.
	kernel32          = syscall.NewLazyDLL("kernel32.dll")
	systemDirectory   = windowsSystemDirectory()
	wts               = systemDLL("wtsapi32.dll")
	registerSession   = wts.NewProc("WTSRegisterSessionNotification")
	unregisterSession = wts.NewProc("WTSUnRegisterSessionNotification")
)

func windowsSystemDirectory() string {
	var buf [32768]uint16
	n, _, err := kernel32.NewProc("GetSystemDirectoryW").Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 || n >= uintptr(len(buf)) {
		panic("GetSystemDirectoryW failed: " + err.Error())
	}
	return syscall.UTF16ToString(buf[:n])
}

func systemDLL(name string) *syscall.LazyDLL {
	return syscall.NewLazyDLL(filepath.Join(systemDirectory, name))
}

func handleSessionEvent(message uint32, event uintptr) {
	wasPaused := state.session.paused()
	state.session = state.session.next(message, event)
	if wasPaused == state.session.paused() || state.exiting {
		return
	}
	if state.session.paused() {
		if state.identifyWindow != 0 {
			procDestroyWindow.Call(state.identifyWindow)
		}
		stopMonitoring()
		updateTrayStatus()
		return
	}
	// Refresh geometry and require a fresh two minutes of inactivity.
	handleDisplayChange()
}

func startMonitoring() {
	if !canMonitor() {
		return
	}
	primeCursorBaseline()
	if !state.rawInputReady && !registerRawInput() {
		pauseMonitoring("Could not register mouse and keyboard input.", nil)
		return
	}
	if timer, _, err := procSetTimer.Call(state.controller, timerController, uintptr(checkIntervalMs), 0); timer == 0 {
		pauseMonitoring("Could not start the inactivity timer.", err)
	}
}

func stopMonitoring() {
	closeNotice()
	state.guard = mouseGuard{}
	if state.controller != 0 {
		procKillTimer.Call(state.controller, timerController)
	}
	hideOverlay()
	removeKeyboardHook()
	unregisterRawInput()
	clear(state.rawBuffer[:])
	state.cursorKnown = false
}

func beginExit() {
	if state.exiting {
		return
	}
	state.exiting = true
	stopMonitoring()
	if state.sessionRegistered && state.controller != 0 {
		unregisterSession.Call(state.controller)
		state.sessionRegistered = false
	}
}
