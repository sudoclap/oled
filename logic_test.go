package main

import (
	"testing"
	"unsafe"
)

func TestIsWakeKey(t *testing.T) {
	tests := []struct {
		name string
		vk   uint16
		want bool
	}{
		{name: "Space", vk: 0x20, want: true},
		{name: "Escape", vk: 0x1B, want: true},
		{name: "A does not dismiss", vk: 0x41, want: false},
		{name: "Tab does not dismiss", vk: 0x09, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isWakeKey(tt.vk); got != tt.want {
				t.Fatalf("isWakeKey(%#x) = %v, want %v", tt.vk, got, tt.want)
			}
		})
	}
}

func TestPointInsideRect(t *testing.T) {
	r := rect{Left: -1920, Top: 0, Right: 0, Bottom: 1080}
	tests := []struct {
		name string
		p    point
		want bool
	}{
		{name: "inside left display", p: point{X: -100, Y: 300}, want: true},
		{name: "left edge included", p: point{X: -1920, Y: 0}, want: true},
		{name: "right edge excluded", p: point{X: 0, Y: 100}, want: false},
		{name: "outside display", p: point{X: 500, Y: 100}, want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := pointInsideRect(tt.p, r); got != tt.want {
				t.Fatalf("pointInsideRect(%+v, %+v) = %v, want %v", tt.p, r, got, tt.want)
			}
		})
	}
}

func TestRawInputWin64Layouts(t *testing.T) {
	if unsafe.Sizeof(rawInputDevice{}) != 16 {
		t.Fatalf("RAWINPUTDEVICE layout = %d bytes, want 16", unsafe.Sizeof(rawInputDevice{}))
	}
	if unsafe.Sizeof(rawInputHeader{}) != 24 {
		t.Fatalf("RAWINPUTHEADER layout = %d bytes, want 24", unsafe.Sizeof(rawInputHeader{}))
	}
	if unsafe.Sizeof(rawMouse{}) != 24 {
		t.Fatalf("RAWMOUSE layout = %d bytes, want 24", unsafe.Sizeof(rawMouse{}))
	}
	if unsafe.Sizeof(rawKeyboard{}) != 16 {
		t.Fatalf("RAWKEYBOARD layout = %d bytes, want 16", unsafe.Sizeof(rawKeyboard{}))
	}
	if unsafe.Sizeof(lowLevelKeyboardData{}) != 24 {
		t.Fatalf("KBDLLHOOKSTRUCT layout = %d bytes, want 24", unsafe.Sizeof(lowLevelKeyboardData{}))
	}
}
