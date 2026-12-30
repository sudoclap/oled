//go:build windows

package main

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

func showDisplayPicker() bool {
	if len(state.candidates) == 0 {
		return false
	}
	if state.picker != 0 {
		procDestroyWindow.Call(state.picker)
		state.picker = 0
	}
	windowHeight := int32(112 + len(state.candidates)*62)
	pickerTitle, _ := syscall.UTF16PtrFromString("OLED - Select display")
	picker, _, _ := procCreateWindowExW.Call(
		wsExAppWindow,
		uintptr(unsafe.Pointer(pickerClassPtr)),
		uintptr(unsafe.Pointer(pickerTitle)),
		wsCaption|wsSysMenu|wsVisible,
		100, 100, 720, uintptr(windowHeight),
		0, 0, state.instance, 0,
	)
	runtime.KeepAlive(pickerTitle)
	if picker == 0 {
		return false
	}
	state.picker = picker

	instruction, _ := syscall.UTF16PtrFromString("Choose the OLED monitor. Identify marks the physical screen; candidate numbers are local to this list.")
	createPickerControl(staticClassPtr, instruction, wsChild|wsVisible, 18, 14, 675, 28, picker, 0)

	for i, candidate := range state.candidates {
		detail := fmt.Sprintf("Candidate %d  |  %s  |  %d x %d px", i+1, candidate.FriendlyName, candidate.Width, candidate.Height)
		if candidate.Primary {
			detail += "  |  primary"
		}
		label, _ := syscall.UTF16PtrFromString(detail)
		y := int32(52 + i*62)
		createPickerControl(staticClassPtr, label, wsChild|wsVisible, 18, y+5, 425, 30, picker, 0)

		identifyLabel, _ := syscall.UTF16PtrFromString("Identify")
		identifyID := pickerIdentifyBase + i*2
		createPickerControl(buttonClassPtr, identifyLabel, wsChild|wsVisible|wsTabStop, 455, y, 92, 32, picker, uintptr(identifyID))

		selectLabel, _ := syscall.UTF16PtrFromString("Use display")
		selectID := identifyID + 1
		createPickerControl(buttonClassPtr, selectLabel, wsChild|wsVisible|wsTabStop, 554, y, 125, 32, picker, uintptr(selectID))
	}
	procUpdateWindow.Call(picker)
	return true
}

func createPickerControl(className, text *uint16, style uintptr, x, y, width, height int32, parent, controlID uintptr) uintptr {
	window, _, _ := procCreateWindowExW.Call(
		0,
		uintptr(unsafe.Pointer(className)),
		uintptr(unsafe.Pointer(text)),
		style,
		uintptr(x), uintptr(y), uintptr(width), uintptr(height),
		parent, controlID, state.instance, 0,
	)
	runtime.KeepAlive(className)
	runtime.KeepAlive(text)
	return window
}

func handlePickerCommand(controlID uint16) {
	if controlID < pickerIdentifyBase {
		return
	}
	index := int(controlID-pickerIdentifyBase) / 2
	if index < 0 || index >= len(state.candidates) {
		return
	}
	if (controlID-pickerIdentifyBase)%2 == 0 {
		showIdentifyMarker(state.candidates[index], index+1)
		return
	}

	candidate := state.candidates[index]
	if err := saveAppConfig(appConfig{MonitorIdentity: candidate.IdentityKey}); err != nil {
		showError("Could not save the selected monitor. OLED will use it for this session only.\n\n"+err.Error(), nil)
	}
	if state.picker != 0 {
		procDestroyWindow.Call(state.picker)
		state.picker = 0
	}
	setTarget(candidate)
	activateMonitoringUX()
}

func showIdentifyMarker(candidate monitorCandidate, displayNumber int) {
	if state.identifyWindow != 0 {
		procDestroyWindow.Call(state.identifyWindow)
		state.identifyWindow = 0
	}
	label := fmt.Sprintf("OLED DISPLAY CHECK  •  CANDIDATE %d\n%s", displayNumber, candidate.FriendlyName)
	state.identifyText, _ = syscall.UTF16PtrFromString(label)
	identifyTitlePtr, _ := syscall.UTF16PtrFromString(identifyWindowTitle)
	marker, _, _ := procCreateWindowExW.Call(
		wsExTopmost|wsExToolWindow|wsExNoActivate,
		uintptr(unsafe.Pointer(classNamePtr)),
		uintptr(unsafe.Pointer(identifyTitlePtr)),
		wsPopup,
		uintptr(candidate.Rect.Left+28), uintptr(candidate.Rect.Top+28), 360, 104,
		0, 0, state.instance, 0,
	)
	runtime.KeepAlive(identifyTitlePtr)
	if marker == 0 {
		return
	}
	state.identifyWindow = marker
	procSetWindowPos.Call(marker, hwndTopmost, uintptr(candidate.Rect.Left+28), uintptr(candidate.Rect.Top+28), 360, 104, swpNoActivate|swpShowWindow)
	procShowWindow.Call(marker, swShowNoActivate)
	if timer, _, timerErr := procSetTimer.Call(marker, timerIdentify, identifyDuration, 0); timer == 0 {
		procDestroyWindow.Call(marker)
		showError("Could not start the display identification timer. The marker was closed.", timerErr)
		return
	}
	procInvalidateRect.Call(marker, 0, 0)
}

func paintIdentifyWindow(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	var client rect
	procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&client)), state.identifyBrush)
	procSetBkMode.Call(hdc, transparent)
	procSetTextColor.Call(hdc, colorRef(colorRGB{R: 224, G: 239, B: 246}))
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(state.identifyText)), ^uintptr(0), uintptr(unsafe.Pointer(&client)), dtCenter|dtVCenter|dtWordBreak)
	procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}
