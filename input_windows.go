//go:build windows

package main

import (
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"unsafe"
)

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
	if code < 0 || keyboard == nil {
		return callNextKeyboardHook(code, wParam, uintptr(unsafe.Pointer(keyboard)))
	}

	if keyboard.VirtualKey >= uint32(len(state.suppressedKeys)) {
		return callNextKeyboardHook(code, wParam, uintptr(unsafe.Pointer(keyboard)))
	}
	vk := uint16(keyboard.VirtualKey)
	keyDown := wParam == wmKeyDown || wParam == wmSysKeyDown
	keyUp := wParam == wmKeyUp || wParam == wmSysKeyUp
	if !keyDown && !keyUp {
		return callNextKeyboardHook(code, wParam, uintptr(unsafe.Pointer(keyboard)))
	}

	if keyDown && state.suppressedKeys[vk] {
		return 1
	}
	if keyUp && state.suppressedKeys[vk] {
		state.suppressedKeys[vk] = false
		updateModifierState(vk, false)
		if !hasSuppressedKeys() {
			procPostMessageW.Call(state.controller, wmAppReleaseHook, 0, 0)
		}
		return 1
	}

	if keyDown {
		updateModifierState(vk, true)
	}
	if keyUp {
		defer updateModifierState(vk, false)
	}

	action := keyboardPass
	if state.overlayOn {
		action = decideTargetKeyboardAction(vk, keyboardContext{
			overlay: true, targetForeground: foregroundInputTargetsDisplay(),
			alt: state.altDown, ctrl: state.ctrlDown, win: state.winDown,
		})
	}
	switch action {
	case keyboardWake:
		if keyDown {
			state.suppressedKeys[vk] = true
			procPostMessageW.Call(state.controller, wmAppDismissOverlay, 0, 0)
			return 1
		}
	case keyboardSuppress:
		if keyDown {
			// Keep ordinary input away from the application behind the overlay.
			state.suppressedKeys[vk] = true
			return 1
		}
	}

	return callNextKeyboardHook(code, wParam, uintptr(unsafe.Pointer(keyboard)))
}

func updateModifierState(vk uint16, down bool) {
	switch vk {
	case 0x11, 0xA2, 0xA3: // Control
		state.ctrlDown = down
	case 0x12, 0xA4, 0xA5: // Alt
		state.altDown = down
	case 0x5B, 0x5C: // Windows
		state.winDown = down
	}
}

func callNextKeyboardHook(code int32, wParam, lParam uintptr) uintptr {
	ret, _, _ := procCallNextHookEx.Call(state.keyboardHook, uintptr(code), wParam, lParam)
	return ret
}

func hasSuppressedKeys() bool {
	for _, suppressed := range state.suppressedKeys {
		if suppressed {
			return true
		}
	}
	return false
}

func installKeyboardHook() bool {
	if state.keyboardHook != 0 {
		return true
	}
	hook, _, callErr := procSetWindowsHookExW.Call(whKeyboardLL, keyboardHookCallback, state.instance, 0)
	if hook == 0 {
		state.monitoringPaused = true
		updateTrayStatus()
		showError("Could not protect keyboard input. Monitoring is paused. Restart OLED to retry.", callErr)
		return false
	}
	state.keyboardHook = hook
	state.monitoringPaused = false
	return true
}

func removeKeyboardHook() {
	if state.keyboardHook != 0 {
		procUnhookWindowsHookEx.Call(state.keyboardHook)
		state.keyboardHook = 0
	}
	state.suppressedKeys = [256]bool{}
	state.altDown = false
	state.ctrlDown = false
	state.winDown = false
}

var (
	procDwmGetWindowAttribute = syscall.NewLazyDLL(filepath.Join(os.Getenv("SystemRoot"), "System32", "dwmapi.dll")).NewProc("DwmGetWindowAttribute")
	procIsIconic              = user32.NewProc("IsIconic")
)

func foregroundInputTargetsDisplay() bool {
	foreground, _, _ := procGetForegroundWindow.Call()
	if foreground == 0 {
		return false
	}

	if minimized, _, _ := procIsIconic.Call(foreground); minimized != 0 {
		return false
	}
	var windowRect rect
	const extendedFrameBounds = 9
	hr, _, _ := procDwmGetWindowAttribute.Call(foreground, extendedFrameBounds, uintptr(unsafe.Pointer(&windowRect)), unsafe.Sizeof(windowRect))
	if int32(hr) < 0 {
		if ok, _, _ := procGetWindowRect.Call(foreground, uintptr(unsafe.Pointer(&windowRect))); ok == 0 {
			return false
		}
	}
	if !rectIntersects(windowRect, state.targetRect) {
		return false
	}
	var cursor point
	if ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok == 0 {
		return false
	}
	return foregroundRectTargetsDisplay(windowRect, state.targetRect, cursor)
}
