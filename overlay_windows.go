//go:build windows

package main

import (
	"math"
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
			pauseMonitoring("Could not create the OLED screensaver window.", createErr)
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
		pauseMonitoring("Could not place the OLED overlay on the selected display.", callErr)
		return
	}

	state.animation = newCometAnimator(width, height)
	state.overlayOn = true
	procShowWindow.Call(state.overlay, swShowNoActivate)
	if timer, _, timerErr := procSetTimer.Call(state.overlay, timerAnimation, uintptr(animationIntervalMs), 0); timer == 0 {
		hideOverlay()
		pauseMonitoring("Could not start the OLED ambient animation timer.", timerErr)
		return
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

func drawComets(hdc uintptr, animation *cometAnimator) {
	brush, _, _ := procGetStockObject.Call(stockDCBrush)
	pen, _, _ := procGetStockObject.Call(stockDCPen)
	oldBrush, _, _ := procSelectObject.Call(hdc, brush)
	oldPen, _, _ := procSelectObject.Call(hdc, pen)

	for _, c := range animation.comets {
		fade := c.brightness()
		if fade <= 0.01 {
			continue
		}

		// Draw a continuous one-pixel trail with a gradual intensity falloff.
		headX := int32(math.Round(c.X))
		headY := int32(math.Round(c.Y))
		previous := point{X: headX, Y: headY}
		for sample := 1; sample <= cometTrailSamples; sample++ {
			fraction := float64(sample) / float64(cometTrailSamples)
			position := cometTrailPoint(c, fraction)
			trailFactor := 0.04 + 0.22*(1-fraction)
			trailColor := colorRef(scaledColor(c.Color, fade*trailFactor))
			procSetDCPenColor.Call(hdc, trailColor)
			procMoveToEx.Call(hdc, uintptr(previous.X), uintptr(previous.Y), 0)
			procLineTo.Call(hdc, uintptr(position.X), uintptr(position.Y))
			previous = position
		}

		headRadius := int32(math.Round(c.Radius))
		drawCometDisc(hdc, headX, headY, headRadius+1, scaledColor(c.Color, fade*0.10))
		drawCometDisc(hdc, headX, headY, headRadius, scaledColor(c.Color, fade*0.30))
		drawCometDisc(hdc, headX, headY, 1, scaledColor(c.Color, fade*0.88))
	}

	procSelectObject.Call(hdc, oldBrush)
	procSelectObject.Call(hdc, oldPen)
}

func drawCometDisc(hdc uintptr, centerX, centerY, radius int32, color colorRGB) {
	if radius < 1 {
		radius = 1
	}
	colorValue := colorRef(color)
	procSetDCBrushColor.Call(hdc, colorValue)
	procSetDCPenColor.Call(hdc, colorValue)
	left, top := centerX-radius, centerY-radius
	right, bottom := centerX+radius+1, centerY+radius+1
	procEllipse.Call(hdc, uintptr(left), uintptr(top), uintptr(right), uintptr(bottom))
}

func hideOverlay() {
	state.guard = mouseGuard{}
	if state.overlayOn && state.overlay != 0 {
		state.overlayOn = false
		procKillTimer.Call(state.overlay, timerAnimation)
		procShowWindow.Call(state.overlay, swHide)
		updateTrayStatus()
		if state.previousCursor != 0 {
			procSetCursor.Call(state.previousCursor)
			state.previousCursor = 0
		}
	}
	state.animation = nil
	if !hasSuppressedKeys() {
		removeKeyboardHook()
	}
}
