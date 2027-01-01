//go:build windows

package main

import (
	"runtime"
	"syscall"
	"unsafe"
)

func pauseMonitoring(message string, err error) {
	state.controls.failed = true
	stopMonitoring()
	updateTrayStatus()
	showError(message+" Choose Resume monitoring to retry.", err)
}

func showOverlay() {
	if state.overlayOn || state.target.Monitor == 0 {
		return
	}
	width := state.target.Rect.Right - state.target.Rect.Left
	height := state.target.Rect.Bottom - state.target.Rect.Top
	if width <= 0 || height <= 0 {
		return
	}
	if state.overlay == 0 {
		overlayTitle, _ := syscall.UTF16PtrFromString(appName)
		hwnd, _, createErr := procCreateWindowExW.Call(
			wsExTopmost|wsExToolWindow|wsExNoActivate,
			uintptr(unsafe.Pointer(classNamePtr)),
			uintptr(unsafe.Pointer(overlayTitle)),
			wsPopup,
			uintptr(int64(state.target.Rect.Left)), uintptr(int64(state.target.Rect.Top)), uintptr(width), uintptr(height),
			0, 0, state.instance, 0,
		)
		runtime.KeepAlive(overlayTitle)
		if hwnd == 0 {
			pauseMonitoring("Could not create the OLED Comet screensaver window.", createErr)
			return
		}
		state.overlay = hwnd
	}
	if !installKeyboardHook() {
		return
	}

	state.previousCursor, _, _ = procGetCursor.Call()
	ok, _, callErr := procSetWindowPos.Call(
		state.overlay, hwndTopmost,
		uintptr(int64(state.target.Rect.Left)), uintptr(int64(state.target.Rect.Top)),
		uintptr(width), uintptr(height), swpNoActivate|swpShowWindow,
	)
	if ok == 0 {
		removeKeyboardHook()
		state.previousCursor = 0
		pauseMonitoring("Could not place the OLED Comet overlay on the selected display.", callErr)
		return
	}

	if state.config.Animation != "blackout" {
		state.animation = newCometAnimator(width, height)
	}
	state.overlayOn = true
	procShowWindow.Call(state.overlay, swShowNoActivate)
	if cursorOnDisplay(state.target.Rect) {
		procSetCursor.Call(0)
	}
	if state.animation != nil {
		if timer, _, timerErr := procSetTimer.Call(state.overlay, timerAnimation, uintptr(animationIntervalMs), 0); timer == 0 {
			hideOverlay()
			pauseMonitoring("Could not start the OLED Comet ambient animation timer.", timerErr)
			return
		}
	}
	updateTrayStatus()
	procInvalidateRect.Call(state.overlay, 0, 0)
}

func paintOverlay(hwnd uintptr) {
	var ps paintStruct
	hdc, _, _ := procBeginPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
	if hdc == 0 {
		return
	}
	procFillRect.Call(hdc, uintptr(unsafe.Pointer(&ps.Paint)), state.blackBrush)
	if state.animation != nil {
		drawComets(hdc, state.animation)
	}
	procEndPaint.Call(hwnd, uintptr(unsafe.Pointer(&ps)))
}

// BITMAPINFOHEADER for uncompressed 32-bit top-down DIBs.
type bitmapHeader struct {
	Size                         uint32
	Width, Height                int32
	Planes, BitCount             uint16
	Compression, ImageSize       uint32
	XPelsPerMeter, YPelsPerMeter int32
	ColorsUsed, ColorsImportant  uint32
}

func drawComets(hdc uintptr, a *cometAnimator) {
	for _, c := range a.comets {
		a.pieces(cometBounds(c), func(area rect) {
			w, h := area.Right-area.Left, area.Bottom-area.Top

			pixels := a.tile.render(a, area)
			state.tileHeader = bitmapHeader{Size: uint32(unsafe.Sizeof(bitmapHeader{})), Width: w, Height: -h, Planes: 1, BitCount: 32}
			procSetDIBitsToDevice.Call(hdc, uintptr(area.Left), uintptr(area.Top), uintptr(w), uintptr(h),
				0, 0, 0, uintptr(h), uintptr(unsafe.Pointer(&pixels[0])), uintptr(unsafe.Pointer(&state.tileHeader)), 0)
			runtime.KeepAlive(pixels)
		})
	}
}

func hideOverlay() {
	state.guard = mouseGuard{}
	if state.overlayOn && state.overlay != 0 {
		state.overlayOn = false
		procKillTimer.Call(state.overlay, timerAnimation)
		procShowWindow.Call(state.overlay, swHide)
		updateTrayStatus()
		if state.previousCursor != 0 {
			if cursorOnDisplay(state.target.Rect) {
				procSetCursor.Call(state.previousCursor)
			}
			state.previousCursor = 0
		}
	}
	state.animation = nil
	if !hasSuppressedKeys() {
		removeKeyboardHook()
	}
}
