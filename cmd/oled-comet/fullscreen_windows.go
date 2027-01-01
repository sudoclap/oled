package main

import (
	"syscall"
	"unsafe"
)

var (
	windowFromPoint = user32.NewProc("WindowFromPoint")
	getAncestor     = user32.NewProc("GetAncestor")
)

const extendedFrameBounds = 9 // DWMWA_EXTENDED_FRAME_BOUNDS

func rootAt(p point) uintptr {
	// Win64 passes POINT by value, including negative desktop coordinates.
	packed := uint64(uint32(p.X)) | uint64(uint32(p.Y))<<32
	child, _, _ := windowFromPoint.Call(uintptr(packed))
	if child == 0 {
		return 0
	}
	const gaRoot = 2
	root, _, _ := getAncestor.Call(child, gaRoot)
	return root
}

func fullscreenOnTarget() bool {
	screen := state.target.Rect
	hwnd := dominantWindow(screen, rootAt)
	if hwnd == 0 || hwnd == state.overlay || hwnd == state.controller {
		return false
	}
	var class [256]uint16
	n, _, _ := procGetClassName.Call(hwnd, uintptr(unsafe.Pointer(&class[0])), uintptr(len(class)))
	if n == 0 {
		return false
	}
	switch syscall.UTF16ToString(class[:n]) {
	case "Progman", "WorkerW", "Shell_TrayWnd", "Shell_SecondaryTrayWnd":
		return false
	}
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		return false
	}
	const dwmCloaked = 14
	var cloaked uint32
	procDwmGetWindowAttribute.Call(hwnd, dwmCloaked, uintptr(unsafe.Pointer(&cloaked)), unsafe.Sizeof(cloaked))
	if cloaked != 0 {
		return false
	}
	frame, ok := visibleFrame(hwnd)
	if !ok {
		return false
	}
	var client rect
	okClient, _, _ := procGetClientRect.Call(hwnd, uintptr(unsafe.Pointer(&client)))
	return okClient != 0 && fillsDisplay(screen, frame, client)
}

// DWM omits invisible resize borders. Input attribution and fullscreen
// detection should use the same screen-space rectangle.
func visibleFrame(hwnd uintptr) (rect, bool) {
	var frame rect
	hr, _, _ := procDwmGetWindowAttribute.Call(hwnd, extendedFrameBounds, uintptr(unsafe.Pointer(&frame)), unsafe.Sizeof(frame))
	if int32(hr) >= 0 {
		return frame, true
	}
	ok, _, _ := procGetWindowRect.Call(hwnd, uintptr(unsafe.Pointer(&frame)))
	return frame, ok != 0
}
