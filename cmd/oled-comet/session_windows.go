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
	registerPower     = user32.NewProc("RegisterPowerSettingNotification")
	unregisterPower   = user32.NewProc("UnregisterPowerSettingNotification")
	readMemory        = kernel32.NewProc("ReadProcessMemory")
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
	applySession(state.session.next(message, event))
}

// GUID_SESSION_DISPLAY_STATUS describes the session, not a specific panel.
var sessionDisplayStatus = syscall.GUID{Data1: 0x2B84C20E, Data2: 0xAD23, Data3: 0x4DDF, Data4: [8]byte{0x93, 0xDB, 0x05, 0xFF, 0xBD, 0x7E, 0xFC, 0xA5}}

type displayPowerSetting struct {
	ID            syscall.GUID
	Length, Value uint32
}

func handleDisplayPower(address uintptr) {
	// Copy the fixed-size notification from our own process. Invalid message
	// pointers fail the copy without being dereferenced by Go.
	var setting displayPowerSetting
	const currentProcess = ^uintptr(0)
	ok, _, _ := readMemory.Call(currentProcess, address, uintptr(unsafe.Pointer(&setting)), unsafe.Sizeof(setting), 0)
	if ok == 0 || setting.ID != sessionDisplayStatus || setting.Length != 4 {
		return
	}
	applySession(state.session.withDisplayPower(setting.Value))
}

func applySession(next sessionState) {
	wasPaused := state.session.paused()
	state.session = next
	if wasPaused == state.session.paused() || state.exiting {
		return
	}
	if state.session.paused() {
		closeShortcutDialog()
		if state.identifyWindow != 0 {
			procDestroyWindow.Call(state.identifyWindow)
		}
		stopMonitoring()
		updateTrayStatus()
		return
	}
	if state.controls.expire(tickNow()) {
		procKillTimer.Call(state.controller, timerPause)
	}
	// Revalidate the display before restarting the idle timer.
	handleDisplayChange()
}

func startMonitoring() {
	if canMonitor() {
		startTracking()
	}
}

func startTracking() bool {
	if state.exiting {
		return false
	}
	primeCursorBaseline()
	if !state.rawInputReady && !registerRawInput() {
		pauseMonitoring("Could not register mouse and keyboard input.", nil)
		return false
	}
	if timer, _, err := procSetTimer.Call(state.controller, timerController, uintptr(checkIntervalMs), 0); timer == 0 {
		pauseMonitoring("Could not start the input timer.", err)
		return false
	}
	return true
}

func stopTracking() {
	if state.controller != 0 {
		procKillTimer.Call(state.controller, timerController)
	}
	unregisterRawInput()
	clear(state.rawBuffer[:])
	state.cursorKnown = false
}

func stopMonitoring() {
	state.idle = idleTracker{}
	closeNotice()
	state.guard = mouseGuard{}
	stopTracking()
	// A complete stop cancels pending key releases, unlike ordinary dismissal.
	clear(state.suppressedKeys[:])
	hideOverlay()
}

// A failed removal leaves ownership uncertain. Stop processing input now,
// then unwind the message loop so Windows can reclaim the process resources.
func stopAfterCleanupFailure(resource string) {
	if state.exiting {
		return
	}
	state.cleanupFailure = resource
	// Defer cleanup to the end of the message loop. Never recursively retry
	// a failing API while its caller is unwinding.
	state.exiting = true
	procPostQuitMessage.Call(1)
}

func beginExit() {
	if state.shutdownStarted {
		return
	}
	state.shutdownStarted = true
	state.exiting = true
	closeShortcutDialog()
	// Destroying the controller and exiting the process also releases its shortcut.
	releaseHotkey(state.hotkey.id)
	if state.controller != 0 {
		procKillTimer.Call(state.controller, timerPause)
	}
	stopMonitoring()
	if state.displayNotification != 0 {
		unregisterPower.Call(state.displayNotification)
		state.displayNotification = 0
	}
	if state.sessionRegistered && state.controller != 0 {
		unregisterSession.Call(state.controller)
		state.sessionRegistered = false
	}
}
