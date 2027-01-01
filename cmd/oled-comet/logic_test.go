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
		{name: "Space does not wake", vk: 0x20, want: false},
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

func TestForegroundWindowAttribution(t *testing.T) {
	target := rect{Left: 0, Top: 0, Right: 1920, Bottom: 1080}
	tests := []struct {
		name       string
		window     rect
		cursor     point
		wantTarget bool
	}{
		{"window fully on target", rect{100, 100, 900, 700}, point{2500, 400}, true},
		{"window fully on other display", rect{1920, 0, 3840, 1080}, point{2500, 400}, false},
		{"spanning window cursor on target", rect{1600, 100, 2300, 900}, point{1700, 400}, true},
		{"spanning window cursor on other display", rect{1600, 100, 2300, 900}, point{2200, 400}, false},
		{"window does not intersect target", rect{2000, 0, 3000, 900}, point{100, 100}, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := foregroundRectTargetsDisplay(test.window, target, func(r rect) bool { return pointInsideRect(test.cursor, r) }); got != test.wantTarget {
				t.Fatalf("foregroundRectTargetsDisplay() = %v, want %v", got, test.wantTarget)
			}
		})
	}
}

func TestSystemNavigationKeysArePreserved(t *testing.T) {
	tests := []struct {
		name                 string
		vk                   uint16
		alt, ctrl, win       bool
		wantSystemNavigation bool
	}{
		{"Alt+Tab", 0x09, true, false, false, true},
		{"Alt+Esc", 0x1B, true, false, false, true},
		{"Ctrl+Esc", 0x1B, false, true, false, true},
		{"Windows shortcut", 0x4C, false, false, true, true},
		{"modifier key", 0x12, false, false, false, true},
		{"ordinary letter", 0x41, false, false, false, false},
		{"Space without modifiers", 0x20, false, false, false, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := isSystemNavigationKey(test.vk, test.alt, test.ctrl, test.win)
			if got != test.wantSystemNavigation {
				t.Fatalf("isSystemNavigationKey() = %v, want %v", got, test.wantSystemNavigation)
			}
		})
	}
}

func TestTargetKeyboardAction(t *testing.T) {
	tests := []struct {
		name                      string
		vk                        uint16
		overlay, targetForeground bool
		alt, ctrl, win            bool
		want                      keyboardAction
	}{
		{"Space is suppressed on selected display", 0x20, true, true, false, false, false, keyboardSuppress},
		{"Escape wakes selected display", wakeKeyEscape, true, true, false, false, false, keyboardWake},
		{"Letter is shielded", 0x41, true, true, false, false, false, keyboardSuppress},
		{"Tab is shielded without Alt", 0x09, true, true, false, false, false, keyboardSuppress},
		{"Alt+Tab remains available", 0x09, true, true, true, false, false, keyboardPass},
		{"Ctrl+Esc remains available", wakeKeyEscape, true, true, false, true, false, keyboardPass},
		{"Windows shortcuts remain available", 0x4C, true, true, false, false, true, keyboardPass},
		{"Monitor 2 keyboard passes through", 0x41, true, false, false, false, false, keyboardPass},
		{"Keyboard is not shielded while overlay is hidden", 0x41, false, true, false, false, false, keyboardPass},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := decideTargetKeyboardAction(test.vk, keyboardContext{overlay: test.overlay, targetForeground: test.targetForeground, alt: test.alt, ctrl: test.ctrl, win: test.win})
			if got != test.want {
				t.Fatalf("decideTargetKeyboardAction() = %v, want %v", got, test.want)
			}
		})
	}
}

func TestDisplayBoundaries(t *testing.T) {
	target := rect{0, 0, 3440, 1440}
	for _, tt := range []struct {
		name   string
		bounds rect
		cursor point
		want   bool
	}{
		{"maximized OLED", rect{-8, -8, 3448, 1448}, point{3500, 500}, true},
		{"maximized neighbor", rect{3432, -8, 6008, 1448}, point{3000, 500}, false},
		{"negative neighbor", rect{-1928, -8, 8, 1088}, point{10, 50}, false},
		{"mostly target", rect{3000, 0, 3600, 500}, point{3550, 250}, true},
		{"empty", rect{150, 150, 150, 300}, point{150, 150}, false},
		{"even split pointer outside", rect{-50, 0, 50, 100}, point{-20, 30}, false},
		{"even split pointer inside", rect{-50, 0, 50, 100}, point{20, 30}, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := foregroundRectTargetsDisplay(tt.bounds, target, func(r rect) bool { return pointInsideRect(tt.cursor, r) }); got != tt.want {
				t.Fatalf("got %t, want %t", got, tt.want)
			}
		})
	}
}

func TestMonitoringStatus(t *testing.T) {
	for _, tt := range []struct {
		connected, paused, active bool
		want                      string
	}{
		{false, true, false, "Waiting for display"},
		{true, true, false, "Monitoring paused"},
		{true, false, true, "Screensaver active"},
		{true, false, false, "Monitoring"},
	} {
		if got := (controls{}).status(tt.connected, false, tt.paused, tt.active).label; got != tt.want {
			t.Errorf("got %q, want %q", got, tt.want)
		}
	}
}

func TestBothSidesHeld(t *testing.T) {
	var keys modifierState
	for _, pair := range []struct {
		left, right uint16
		held        func() bool
	}{
		{0xA2, 0xA3, keys.ctrl}, {0xA4, 0xA5, keys.alt}, {0x5B, 0x5C, keys.win},
	} {
		keys.update(pair.left, true)
		keys.update(pair.right, true)
		keys.update(pair.left, false)
		if !pair.held() {
			t.Errorf("lost modifier %x", pair.right)
		}
		keys.update(pair.right, false)
		if pair.held() {
			t.Errorf("stuck modifier %x", pair.right)
		}
	}
}

func TestClearFocusNeedsNoPointer(t *testing.T) {
	target := rect{0, 0, 100, 100}
	unexpected := func(rect) bool { t.Fatal("unexpected cursor query"); return false }
	if !foregroundRectTargetsDisplay(rect{0, 0, 55, 100}, target, unexpected) ||
		foregroundRectTargetsDisplay(rect{55, 0, 155, 100}, target, unexpected) {
		t.Fatal("wrong display")
	}
}
