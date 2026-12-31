//go:build windows

package main

import (
	"fmt"
	"runtime"
	"slices"
	"syscall"
	"unsafe"
)

func changeDisplay() {
	if state.picker != 0 {
		procSetForegroundWindow.Call(state.picker)
		return
	}
	candidates, err := enumerateActiveDisplays()
	if err != nil {
		showError("Could not refresh displays. "+err.Error(), nil)
		return
	}
	state.candidates = candidates
	state.restoreOverlay = state.overlayOn
	stopMonitoring()
	if !showDisplayPicker() {
		cancelPicker()
		showError("Could not open the display picker.", nil)
		return
	}
	updateTrayStatus()
}

func closePicker() {
	if state.identifyWindow != 0 {
		procDestroyWindow.Call(state.identifyWindow)
	}
	if state.picker != 0 {
		procDestroyWindow.Call(state.picker)
	}
}

func cancelPicker() {
	closePicker()
	if !state.ready {
		requestQuit()
		return
	}
	if state.target.Monitor != 0 {
		state.lastTargetInputMs = tickNow()
		startMonitoring()
		if state.restoreOverlay {
			startScreensaver(false)
		}
	}
	state.restoreOverlay = false
	updateTrayStatus()
}

func chooseDisplay(index int) {
	candidate := state.candidates[index]
	// Revalidate before committing the choice. Layouts can change with the picker open.
	fresh, err := enumerateActiveDisplays()
	if err != nil || !slices.ContainsFunc(fresh, func(d monitorCandidate) bool { return sameDisplay(d, candidate) }) {
		handleDisplayChange()
		return
	}
	if err := saveAppConfig(appConfig{MonitorIdentity: candidate.IdentityKey}); err != nil {
		showError("Could not save the display. The previous choice is unchanged.\n\n"+err.Error(), nil)
		return
	}
	closePicker()
	state.restoreOverlay = false
	setTarget(candidate)
	activateMonitoringUX(true)
}

func showIdentifyMarker(candidate monitorCandidate, displayNumber int) {
	if state.identifyWindow != 0 {
		procDestroyWindow.Call(state.identifyWindow)
		state.identifyWindow = 0
	}
	label := fmt.Sprintf("OLED DISPLAY CHECK  •  DISPLAY %d\n%s", displayNumber, candidate.FriendlyName)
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

func paintBanner(hwnd uintptr, text *uint16) {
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
	client.Top += 18
	procDrawTextW.Call(hdc, uintptr(unsafe.Pointer(text)), ^uintptr(0), uintptr(unsafe.Pointer(&client)), dtCenter|dtVCenter|dtWordBreak)
	procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}
