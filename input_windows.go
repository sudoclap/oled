//go:build windows

package main

import (
	"os"
	"runtime"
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
	if !state.rawInputReady || handle == 0 || state.session.paused() || state.exiting {
		return
	}
	defer clear(state.rawBuffer[:])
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
			handleTargetMouseActivity(uint16(mouse.Buttons))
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

func handleTargetMouseActivity(buttons uint16) {
	var cursor point
	if ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor))); ok == 0 {
		return
	}
	recordMouse(cursor, buttons)
}

func recordMouse(cursor point, buttons uint16) {
	state.lastCursor = cursor
	state.cursorKnown = true
	if !state.guard.accept(cursor, state.target.Rect, buttons) {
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
	if cursor != state.lastCursor {
		recordMouse(cursor, 0)
	}
}

func handleTargetKeyboardActivity() {
	if !state.overlayOn && foregroundInputTargetsDisplay() {
		state.lastTargetInputMs = tickNow()
	}
}

func lowLevelKeyboardProc(code int32, wParam uintptr, keyboard *lowLevelKeyboardData) uintptr {
	if state.exiting || state.session.paused() || code < 0 || keyboard == nil {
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
		state.modifiers.update(vk, false)
		if !hasSuppressedKeys() {
			procPostMessageW.Call(state.controller, wmAppReleaseHook, 0, 0)
		}
		return 1
	}

	if keyDown {
		state.modifiers.update(vk, true)
	}
	if keyUp {
		defer state.modifiers.update(vk, false)
	}

	action := keyboardPass
	if state.overlayOn {
		action = decideTargetKeyboardAction(vk, keyboardContext{
			overlay: true, targetForeground: foregroundInputTargetsDisplay(),
			alt: state.modifiers.alt(), ctrl: state.modifiers.ctrl(), win: state.modifiers.win(),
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
		pauseMonitoring("Could not protect keyboard input.", callErr)
		return false
	}
	state.keyboardHook = hook
	state.controls.failed = false
	return true
}

func removeKeyboardHook() {
	if state.keyboardHook != 0 {
		procUnhookWindowsHookEx.Call(state.keyboardHook)
		state.keyboardHook = 0
	}
	state.suppressedKeys = [256]bool{}
	state.modifiers = modifierState{}
}

var (
	procDwmGetWindowAttribute = systemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
	procIsIconic              = user32.NewProc("IsIconic")
)

func foregroundInputTargetsDisplay() bool {
	foreground, _, _ := procGetForegroundWindow.Call()
	if foreground == 0 || foreground == state.controller {
		return false
	}

	// A visible OLED dialog must keep its own keyboard controls.
	if state.overlayOn {
		var pid uint32
		procGetWindowThreadProcessID.Call(foreground, uintptr(unsafe.Pointer(&pid)))
		if pid == uint32(os.Getpid()) {
			return false
		}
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
	return foregroundRectTargetsDisplay(windowRect, state.target.Rect, cursorOnDisplay)
}

func cursorOnDisplay(target rect) bool {
	var cursor point
	ok, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&cursor)))
	return ok != 0 && pointInsideRect(cursor, target)
}

func unregisterRawInput() {
	if !state.rawInputReady {
		return
	}
	const ridevRemove = 0x00000001
	devices := [2]rawInputDevice{
		{UsagePage: rawInputDevicePage, Usage: rawInputUsageMouse, Flags: ridevRemove, Target: 0},
		{UsagePage: rawInputDevicePage, Usage: rawInputUsageKeyboard, Flags: ridevRemove, Target: 0},
	}
	procRegisterRawInputDevices.Call(
		uintptr(unsafe.Pointer(&devices[0])),
		uintptr(len(devices)),
		unsafe.Sizeof(devices[0]),
	)
	runtime.KeepAlive(&devices)
	state.rawInputReady = false
}
