package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

const (
	displayList    = 100
	identifyButton = 101
	useButton      = 1 // IDOK
	cancelButton   = 2 // IDCANCEL
	lbAddString    = 0x180
	lbSetCurSel    = 0x186
	lbGetCurSel    = 0x188
)

var (
	procCreateDialog     = user32.NewProc("CreateDialogIndirectParamW")
	procIsDialogMessageW = user32.NewProc("IsDialogMessageW")
	procListMessage      = user32.NewProc("SendDlgItemMessageW")
	procSendMessageW     = user32.NewProc("SendMessageW")
	pickerCallback       uintptr
)

// Standard DLGTEMPLATE in dialog units. Windows scales the controls with the font.
type dialogWords []uint16

func newDialog(title string, count, width, height uint16) dialogWords {
	words := []uint16{0x0840, 0x80c8, 0, 0, count, 0, 0, width, height, 0, 0} // centered popup, caption, system menu, font
	addText := func(s string) { words = append(words, syscall.StringToUTF16(s)...) }
	addText(title)
	words = append(words, 9)
	addText("Segoe UI")
	return words
}

func (d *dialogWords) item(class, id, x, y, w, h uint16, style uint32, title string) {
	words := *d
	// Each DLGITEMTEMPLATE starts on a DWORD boundary.
	if len(words)%2 != 0 {
		words = append(words, 0)
	}
	style |= 0x50000000 // WS_CHILD | WS_VISIBLE
	words = append(words, uint16(style), uint16(style>>16), 0, 0, x, y, w, h, id, 0xffff, class)
	words = append(words, syscall.StringToUTF16(title)...)
	words = append(words, 0)
	*d = words
}

func pickerTemplate() []uint16 {
	const (
		label     = 0x82
		list      = 0x83
		button    = 0x80
		tabStop   = 0x10000
		listStyle = 0x00a00101 // border, vertical scroll, exact height, notify
	)
	words := newDialog(appName+" - Select display", 5, 300, 142)
	words.item(label, 0xffff, 10, 9, 280, 12, 0, "Choose one display. Use Identify to check it.")
	words.item(list, displayList, 10, 25, 280, 80, tabStop|listStyle, "")
	words.item(button, identifyButton, 10, 115, 68, 17, tabStop, "&Identify")
	words.item(button, useButton, 145, 115, 74, 17, tabStop|1, "&Use display")
	words.item(button, cancelButton, 225, 115, 65, 17, tabStop, "Cancel")
	return words
}

func shortcutTemplate() []uint16 {
	words := newDialog(appName+" - Keyboard shortcut", 4, 275, 105)
	words.item(0x82, 0xffff, 10, 9, 255, 28, 0, "Press two or more of Ctrl, Alt and Shift with a letter, digit, F1–F11, Page Up, Page Down, Home or End.")
	words.item(0x82, shortcutLabel, 10, 45, 255, 18, 0, "Waiting for a shortcut...")
	words.item(0x80, useButton, 117, 76, 70, 18, 0x10001, "&Save")
	words.item(0x80, cancelButton, 195, 76, 70, 18, 0x10000, "Cancel")
	return words
}

func createPicker() bool {
	if len(state.candidates) == 0 {
		return false
	}
	if pickerCallback == 0 {
		pickerCallback = syscall.NewCallback(pickerDialogProc)
	}
	template := pickerTemplate()
	hwnd, _, _ := procCreateDialog.Call(state.instance, uintptr(unsafe.Pointer(&template[0])), 0, pickerCallback, 0)
	runtime.KeepAlive(template)
	if hwnd == 0 {
		return false
	}
	state.picker = hwnd
	selected := 0
	for i, d := range state.candidates {
		if d.IdentityKey == state.target.IdentityKey && d.IdentityKey != "" {
			selected = i
		}
		row := fmt.Sprintf("%d   ·   %d × %d     %.36s", i+1, d.Rect.Right-d.Rect.Left, d.Rect.Bottom-d.Rect.Top, d.FriendlyName)
		text, err := syscall.UTF16PtrFromString(row)
		if err != nil {
			closePicker()
			return false
		}
		index, _, _ := procListMessage.Call(hwnd, displayList, lbAddString, 0, uintptr(unsafe.Pointer(text)))
		runtime.KeepAlive(text)
		if int32(index) != int32(i) {
			closePicker()
			return false
		}
	}
	result, _, _ := procListMessage.Call(hwnd, displayList, lbSetCurSel, uintptr(selected), 0)
	if int32(result) < 0 {
		closePicker()
		return false
	}
	return true
}

func showDisplayPicker() bool {
	closePicker()
	if !createPicker() {
		return false
	}
	const wmSetIcon = 0x80
	icon, _, _ := procLoadIconW.Call(state.instance, appIconID)
	procSendMessageW.Call(state.picker, wmSetIcon, 0, icon)
	procShowWindow.Call(state.picker, 5)
	return true
}

func pickerDialogProc(hwnd uintptr, message uint32, wParam, lParam uintptr) uintptr {
	const wmInitDialog = 0x110
	if message == wmInitDialog {
		return 1
	}
	if hwnd != state.picker {
		return 0
	}
	switch message {
	case wmDestroy:
		state.picker = 0
	case wmClose:
		cancelPicker()
	case wmCommand:
		switch uint16(wParam) {
		case cancelButton:
			cancelPicker()
		case identifyButton, useButton:
			if state.exiting || state.session.paused() {
				return 1
			}
			index, _, _ := procListMessage.Call(hwnd, displayList, lbGetCurSel, 0, 0)
			if index >= uintptr(len(state.candidates)) {
				return 1
			}
			if uint16(wParam) == identifyButton {
				showIdentifyMarker(state.candidates[index], int(index)+1)
			} else {
				chooseDisplay(int(index))
			}
		default:
			return 0
		}
	default:
		return 0
	}
	return 1
}
