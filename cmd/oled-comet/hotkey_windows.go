package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	wmHotkey      = 0x0312
	modNoRepeat   = 0x4000
	shortcutLabel = 201
)

var (
	registerShortcut   = user32.NewProc("RegisterHotKey")
	unregisterShortcut = user32.NewProc("UnregisterHotKey")
	getKeyState        = user32.NewProc("GetKeyState")
	setDialogText      = user32.NewProc("SetDlgItemTextW")
	shortcutCallback   = syscall.NewCallback(shortcutProc)
)

type hotkeyState struct {
	id      uintptr
	active  shortcut
	dialog  uintptr
	pending shortcut
}

func releaseHotkey(id uintptr) bool {
	if id == 0 {
		return true
	}
	ok, _, _ := unregisterShortcut.Call(state.controller, id)
	return ok != 0
}

// Reserve the replacement before releasing the current binding.
// Alternate IDs distinguish queued notifications.
func reserveShortcut(text string) (uintptr, shortcut, error) {
	if text == "" {
		return 0, shortcut{}, nil
	}
	s, ok := parseShortcut(text)
	if !ok {
		return 0, shortcut{}, fmt.Errorf("invalid shortcut")
	}
	id := uintptr(1)
	if state.hotkey.id == 1 {
		id = 2
	}
	okID, _, err := registerShortcut.Call(state.controller, id, uintptr(s.mods)|modNoRepeat, uintptr(s.key))
	if okID == 0 {
		return 0, shortcut{}, err
	}
	return id, s, nil
}

func restoreHotkey() {
	id, key, err := reserveShortcut(state.config.Hotkey)
	if err != nil {
		showError("The saved shortcut is unavailable. Choose another in Settings. Monitoring can continue.", err)
		return
	}
	state.hotkey.id, state.hotkey.active = id, key
}

func savePreferences(p preferences) bool {
	if err := p.validate(); err != nil {
		showError("Invalid settings.", err)
		return false
	}
	changed := state.config.preferences != p
	// A shortcut unavailable at startup must not block unrelated edits.
	rebind := p.Hotkey != state.config.Hotkey || (!changed && p.Hotkey != state.hotkey.active.label())
	if !changed && !rebind {
		return true
	}
	var id uintptr
	var key shortcut
	if rebind {
		var err error
		id, key, err = reserveShortcut(p.Hotkey)
		if err != nil {
			showError("Shortcut unavailable. Try another combination. Your settings have not changed.", err)
			return false
		}
	}
	old := state.hotkey.active.label()
	if rebind && !releaseHotkey(state.hotkey.id) {
		releaseHotkey(id)
		stopAfterCleanupFailure("the previous keyboard shortcut")
		return false
	}
	next := state.config
	next.preferences = p
	if changed {
		if err := saveAppConfig(next); err != nil {
			if rebind && !rollbackShortcut(id, old) {
				return false
			}
			showError("Could not save settings. Your previous settings are still active.", err)
			return false
		}
	}
	if rebind {
		state.hotkey.id, state.hotkey.active = id, key
	}
	state.config = next
	return true
}

// Roll back both registrations if the preferences file cannot be replaced.
func rollbackShortcut(id uintptr, old string) bool {
	if !releaseHotkey(id) {
		stopAfterCleanupFailure("the new keyboard shortcut")
		return false
	}
	restored, previous, err := reserveShortcut(old)
	state.hotkey.id, state.hotkey.active = restored, previous
	if err != nil {
		showError("Settings were not saved and the old shortcut is unavailable. Choose another shortcut in Settings.", err)
		return false
	}
	return true
}

func openShortcutDialog() {
	if !canStartManually() {
		return
	}
	template := shortcutTemplate()
	hwnd, _, err := procCreateDialog.Call(state.instance, uintptr(unsafe.Pointer(&template[0])), 0, shortcutCallback, 0)
	runtime.KeepAlive(template)
	if hwnd == 0 {
		showError("Could not open the shortcut picker.", err)
		return
	}
	state.hotkey.dialog = hwnd
	state.hotkey.pending = shortcut{}
	stopMonitoring()
	if state.exiting {
		return
	}
	updateTrayStatus()
	procShowWindow.Call(hwnd, 5)
	procSetForegroundWindow.Call(hwnd)
}

func closeShortcutDialog() {
	if state.hotkey.dialog != 0 {
		procDestroyWindow.Call(state.hotkey.dialog)
	}
}

func shortcutProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	if message == 0x110 {
		return 1
	} // WM_INITDIALOG
	if hwnd != state.hotkey.dialog {
		return 0
	}
	switch message {
	case wmDestroy:
		state.hotkey.dialog = 0
		state.hotkey.pending = shortcut{}
		return 0
	case wmCommand:
		switch uint16(wParam) {
		case useButton:
			p := state.config.preferences
			p.Hotkey = state.hotkey.pending.label()
			if p.Hotkey == "" || !savePreferences(p) {
				return 1
			}
		case cancelButton:
		default:
			return 0
		}
	case wmClose:
	default:
		return 0
	}
	closeShortcutDialog()
	state.idle.reset(tickNow())
	startMonitoring()
	updateTrayStatus()
	return 1
}

func keyHeld(key uintptr) bool {
	bits, _, _ := getKeyState.Call(key)
	return bits&0x8000 != 0
}

// Only inspect key messages addressed to our own foreground dialog.
func shortcutMessage(m *msg) bool {
	hwnd := state.hotkey.dialog
	fg, _, _ := procGetForegroundWindow.Call()
	if fg != hwnd {
		return false
	}
	if m.Message == wmKeyDown || m.Message == wmSysKeyDown {
		vk := uint16(m.WParam)
		if vk != 0x09 && vk != 0x0D && vk != wakeKeyEscape && !isModifierKey(vk) && !(vk == 0x73 && keyHeld(0x12)) {
			var mods uint16
			if keyHeld(0x11) {
				mods |= modCtrl
			}
			if keyHeld(0x12) {
				mods |= modAlt
			}
			if keyHeld(0x10) {
				mods |= modShift
			}
			s := shortcut{mods, vk}
			if keyHeld(0x5B) || keyHeld(0x5C) {
				s = shortcut{}
			}
			state.hotkey.pending = s
			label := s.label()
			if label == "" {
				label = "Unsupported combination. Try Ctrl+Shift+O."
			}
			text, _ := syscall.UTF16PtrFromString(label)
			setDialogText.Call(hwnd, shortcutLabel, uintptr(unsafe.Pointer(text)))
			return true
		}
	}
	handled, _, _ := procIsDialogMessageW.Call(hwnd, uintptr(unsafe.Pointer(m)))
	return handled != 0
}
