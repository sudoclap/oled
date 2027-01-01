package main

import (
	"runtime"
	"testing"
	"unsafe"
)

// Exercise the real GDI transfer without creating a visible window.
func TestWindowsCometTransfer(t *testing.T) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const width, height = 400, 120
	info := bitmapHeader{Size: 40, Width: width, Height: -height, Planes: 1, BitCount: 32}
	if unsafe.Sizeof(info) != 40 {
		t.Fatal("incorrect BITMAPINFOHEADER size")
	}
	dc, _, err := gdi32.NewProc("CreateCompatibleDC").Call(0)
	if dc == 0 {
		t.Fatal(err)
	}
	defer gdi32.NewProc("DeleteDC").Call(dc)
	var bits unsafe.Pointer
	bitmap, _, err := gdi32.NewProc("CreateDIBSection").Call(dc, uintptr(unsafe.Pointer(&info)), 0, uintptr(unsafe.Pointer(&bits)), 0, 0)
	if bitmap == 0 {
		t.Fatal(err)
	}
	defer procDeleteObject.Call(bitmap)
	selectObject := gdi32.NewProc("SelectObject")
	previous, _, err := selectObject.Call(dc, bitmap)
	if previous == 0 {
		t.Fatal(err)
	}
	defer selectObject.Call(dc, previous)
	a := newCometAnimatorWithSeed(width, height, 9)
	a.comets = [cometCount]comet{{X: 220, Y: 40, VelocityX: 40, Radius: 4, TailLength: 70, FadeIn: 2, FadeOut: 3, AgeSeconds: 5, LifeSeconds: 25, Color: ambientPalette[0]}}
	drawComets(dc, a)
	pixel := gdi32.NewProc("GetPixel")
	got, _, _ := pixel.Call(dc, 224, 35)
	if got != colorRef(ambientPalette[0]) {
		t.Fatalf("expected Orbit teal at head, got %#x", got)
	}
	got, _, _ = pixel.Call(dc, 220, 40)
	if got != 0 {
		t.Fatal("ring center should be black")
	}
}
