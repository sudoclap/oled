//go:build windows

package main

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"unsafe"
)

func TestNotifyIconDataWLayout(t *testing.T) {
	if got, want := unsafe.Sizeof(notifyIconDataW{}), uintptr(976); got != want {
		t.Fatalf("NOTIFYICONDATAW size = %d, want %d", got, want)
	}
}

func TestRunningStatusText(t *testing.T) {
	original := state
	defer func() { state = original }()
	state = appState{config: appConfig{preferences: defaults()}, target: monitorCandidate{Monitor: 1, FriendlyName: "Test", Width: 3440, Height: 1440}}
	for _, test := range []struct {
		paused, active bool
		status         string
	}{
		{false, false, "Monitoring"}, {true, false, "Paused"}, {true, true, "Screensaver active"},
	} {
		state.controls.manualPause = test.paused
		state.overlayOn = test.active
		if got := statusNoticeText(); !strings.Contains(got, test.status) || !strings.Contains(got, "3440 × 1440") {
			t.Fatal(got)
		}
	}
}

func TestWindowsProceduresAvailable(t *testing.T) {
	for _, proc := range []*syscall.LazyProc{windowFromPoint, getAncestor, procGetClassName, registerPower, unregisterPower, readMemory, registerSession, unregisterSession, procDwmGetWindowAttribute, procShellNotifyIconW, procRegisterRawInputDevices, procCreateSolidBrush, regGetValue, systemParametersInfo, getSysColor, getDpiForWindow, getMetricsForDpi, destroyIcon, registerShortcut, unregisterShortcut, getKeyState, setDialogText, createFont, selectObject} {
		if err := proc.Find(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReleaseInputOnPause(t *testing.T) {
	original := state
	defer func() { state = original }()
	state = appState{modifiers: modifierState{0x11: true, 0x12: true, 0x5B: true}}
	state.suppressedKeys[32] = true
	state.rawBuffer[12] = 42
	handleSessionEvent(wmSessionChange, sessionLock)
	if !state.session.paused() || hasSuppressedKeys() || state.modifiers != (modifierState{}) || state.rawBuffer != [128]byte{} {
		t.Fatal("input state was retained after lock")
	}
	beginExit()
	beginExit()
	if !state.exiting {
		t.Fatal("shutdown was not idempotent")
	}
}

func TestEmbeddedIcons(t *testing.T) {
	module, _, _ := procGetModuleHandleW.Call(0)
	if h, _, _ := procLoadIconW.Call(module, appIconID); h == 0 {
		t.Fatal("missing application icon")
	}
	for _, theme := range []trayTheme{darkTray, lightTray, tealTray} {
		for symbol := symbolMonitoring; symbol <= symbolWaiting; symbol++ {
			for _, size := range []uintptr{16, 20, 24, 32, 48, 64} {
				h := loadTrayIcon(module, theme, symbol, size)
				if h == 0 {
					t.Fatalf("missing icon %d at %d", int(theme)+symbol, size)
				}
				if ok, _, _ := destroyIcon.Call(h); ok == 0 {
					t.Fatal("could not release icon")
				}
			}
		}
	}
}

func TestPausedPickerCancel(t *testing.T) {
	original := state
	defer func() { state = original }()
	state = appState{ready: true, target: monitorCandidate{Monitor: 1}, controls: controls{manualPause: true}}
	state.target.IdentityKey = "PATH:before"
	cancelPicker()
	if state.target.IdentityKey != "PATH:before" || state.rawInputReady || canMonitor() || currentStatus().label != "Paused" {
		t.Fatal("Cancel changed the paused selection")
	}
}

func TestNativePicker(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	original := state
	defer func() { state = original }()
	state = appState{ready: true, controls: controls{manualPause: true}}
	state.instance, _, _ = procGetModuleHandleW.Call(0)
	for i := 0; i < 12; i++ {
		state.candidates = append(state.candidates, monitorCandidate{Monitor: uintptr(i + 1), IdentityKey: fmt.Sprint(i), FriendlyName: "Test OLED"})
	}
	state.target = state.candidates[10]
	if !createPicker() {
		t.Fatal("could not create hidden picker")
	}
	defer closePicker()
	const lbGetCount = 0x18B
	count, _, _ := procListMessage.Call(state.picker, displayList, lbGetCount, 0, 0)
	selected, _, _ := procListMessage.Call(state.picker, displayList, lbGetCurSel, 0, 0)
	if count != 12 || selected != 10 {
		t.Fatalf("count %d, selection %d", count, selected)
	}
	procSendMessageW.Call(state.picker, wmCommand, cancelButton, 0)
	if state.picker != 0 || state.target.Monitor != 11 || canMonitor() {
		t.Fatal("cancel changed monitoring")
	}
}

func TestPowerNotification(t *testing.T) {
	original := state
	defer func() { state = original }()
	state = appState{controls: controls{manualPause: true}}
	handleDisplayPower(0)
	setting := displayPowerSetting{ID: sessionDisplayStatus, Length: 3}
	var pin runtime.Pinner
	pin.Pin(&setting)
	defer pin.Unpin()
	handleDisplayPower(uintptr(unsafe.Pointer(&setting)))
	if state.session.paused() {
		t.Fatal("invalid notification accepted")
	}
	setting.Length = 4
	handleDisplayPower(uintptr(unsafe.Pointer(&setting)))
	runtime.KeepAlive(&setting)
	if !state.session.displayOff || !state.controls.manualPause {
		t.Fatal("incorrect pause state")
	}
}

func TestFullscreenStatusAndManualOverride(t *testing.T) {
	original := state
	defer func() { state = original }()
	state = appState{target: monitorCandidate{Monitor: 1}, idle: idleTracker{fullscreen: true}}
	if !canMonitor() || currentStatus().label != "Fullscreen detected" {
		t.Fatal("manual activation unavailable")
	}
	state.overlayOn = true
	if currentStatus().label != "Screensaver active" {
		t.Fatal("manual start hidden by fullscreen status")
	}
	state.controls.manualPause = true
	if canMonitor() || currentStatus().label != "Screensaver active" {
		t.Fatal("manual overlay during pause lost")
	}
}

func TestShortcutDialogCancel(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	original := state
	defer func() { state = original }()
	state = appState{target: monitorCandidate{Monitor: 1}, controls: controls{manualPause: true}}
	state.instance, _, _ = procGetModuleHandleW.Call(0)
	template := shortcutTemplate()
	hwnd, _, err := procCreateDialog.Call(state.instance, uintptr(unsafe.Pointer(&template[0])), 0, shortcutCallback, 0)
	runtime.KeepAlive(template)
	if hwnd == 0 {
		t.Fatal(err)
	}
	state.hotkey.dialog = hwnd
	defer closeShortcutDialog()
	state.hotkey.pending = shortcut{modCtrl | modShift, 'O'}
	procSendMessageW.Call(hwnd, wmCommand, cancelButton, 0)
	if state.hotkey.dialog != 0 || state.hotkey.pending != (shortcut{}) || state.rawInputReady || !state.controls.manualPause {
		t.Fatal("shortcut cancel changed monitoring")
	}
}

// Use a hidden native window so the test exercises real WM_CLOSE and
// WM_DESTROY delivery without registering a hook or covering a display.
func TestOverlayWindowLifecycle(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	original := state
	defer func() { state = original }()
	state = appState{target: monitorCandidate{Monitor: 1}, config: appConfig{preferences: defaults()}}
	module, _, _ := procGetModuleHandleW.Call(0)
	name, _ := syscall.UTF16PtrFromString("OLEDComet.HiddenLifecycleTest")
	wc := wndClassEx{Instance: module, ClassName: name, WndProc: syscall.NewCallback(windowProc)}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 {
		t.Fatal(err)
	}
	defer func() {
		if state.overlay != 0 {
			procDestroyWindow.Call(state.overlay)
		}
		user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(name)), module)
		runtime.KeepAlive(name)
	}()
	for range 2 {
		hwnd, _, err := procCreateWindowExW.Call(wsExToolWindow, uintptr(unsafe.Pointer(name)), 0, wsPopup, 0, 0, 64, 64, 0, 0, module, 0)
		if hwnd == 0 {
			t.Fatal(err)
		}
		state.overlay, state.overlayOn = hwnd, true
		state.animation = newCometAnimatorWithSeed(64, 64, 1)
		procSendMessageW.Call(hwnd, wmClose, 0, 0)
		if state.overlayOn || state.animation != nil || state.overlay != hwnd {
			t.Fatal("WM_CLOSE did not safely dismiss the overlay")
		}
		state.overlayOn = true
		state.animation = newCometAnimatorWithSeed(64, 64, 2)
		procDestroyWindow.Call(hwnd)
		if state.overlay != 0 || state.overlayOn || state.animation != nil || !canStartManually() {
			t.Fatal("stale state after WM_DESTROY")
		}
	}
}

// Exercise the actual window queue without starting a second process. A
// relaunch must not post WM_CLOSE. Exit must leave WM_QUIT for the loop.
func TestControllerStatusAndExit(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	original := state
	defer func() { state = original }()
	state = appState{}
	module, _, _ := procGetModuleHandleW.Call(0)
	name, _ := syscall.UTF16PtrFromString("OLEDComet.ControllerExitTest")
	wc := wndClassEx{Instance: module, ClassName: name, WndProc: syscall.NewCallback(windowProc)}
	wc.CbSize = uint32(unsafe.Sizeof(wc))
	if atom, _, err := procRegisterClassExW.Call(uintptr(unsafe.Pointer(&wc))); atom == 0 {
		t.Fatal(err)
	}
	peek := user32.NewProc("PeekMessageW")
	const wmQuit = 0x12
	const remove = 1
	var m msg
	take := func(hwnd uintptr, id uint32) bool {
		ok, _, _ := peek.Call(uintptr(unsafe.Pointer(&m)), hwnd, uintptr(id), uintptr(id), remove)
		return ok != 0 && m.Message == id
	}
	defer func() {
		if state.controller != 0 {
			procDestroyWindow.Call(state.controller)
		}
		take(0, wmQuit)
		user32.NewProc("UnregisterClassW").Call(uintptr(unsafe.Pointer(name)), module)
		runtime.KeepAlive(name)
	}()
	hwnd, _, err := procCreateWindowExW.Call(wsExToolWindow, uintptr(unsafe.Pointer(name)), 0, wsPopup, 0, 0, 0, 0, 0, 0, module, 0)
	if hwnd == 0 {
		t.Fatal(err)
	}
	state.controller = hwnd
	handleExistingInstance(hwnd)
	if !take(hwnd, wmAppStatus) || take(hwnd, wmClose) || state.exiting {
		t.Fatal("expected only a status request")
	}
	requestQuit()
	if state.controller != 0 || !state.shutdownStarted || !take(0, wmQuit) {
		t.Fatal("controller did not terminate its loop")
	}
}
