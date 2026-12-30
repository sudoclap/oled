package main

type rect struct {
	Left, Top, Right, Bottom int32
}

type point struct {
	X, Y int32
}

type rawInputDevice struct {
	UsagePage uint16
	Usage     uint16
	Flags     uint32
	Target    uintptr
}

type rawInputHeader struct {
	Type   uint32
	Size   uint32
	Device uintptr
	WParam uintptr
}

type rawMouse struct {
	Flags      uint16
	Reserved   uint16
	Buttons    uint32
	RawButtons uint32
	LastX      int32
	LastY      int32
	ExtraInfo  uint32
}

type rawKeyboard struct {
	MakeCode uint16
	Flags    uint16
	Reserved uint16
	VKey     uint16
	Message  uint32
	Extra    uint32
}

type lowLevelKeyboardData struct {
	VirtualKey uint32
	ScanCode   uint32
	Flags      uint32
	Time       uint32
	ExtraInfo  uintptr
}

const (
	wakeKeySpace  uint16 = 0x20
	wakeKeyEscape uint16 = 0x1B
)

// isWakeKey identifies the default keys that dismiss the OLED overlay.
func isWakeKey(vk uint16) bool {
	return vk == wakeKeySpace || vk == wakeKeyEscape
}

type keyboardAction uint8

const (
	keyboardPass keyboardAction = iota
	keyboardSuppress
	keyboardWake
)

// decideTargetKeyboardAction keeps system navigation available while ensuring
// ordinary keys never reach the app hidden behind the OLED overlay.
func decideTargetKeyboardAction(vk uint16, overlayOn, targetForeground, altDown, ctrlDown, winDown bool) keyboardAction {
	if !overlayOn || !targetForeground || isSystemNavigationKey(vk, altDown, ctrlDown, winDown) {
		return keyboardPass
	}
	if isWakeKey(vk) {
		return keyboardWake
	}
	return keyboardSuppress
}

// pointInsideRect uses a half-open rectangle, matching Win32 monitor bounds.
func pointInsideRect(p point, r rect) bool {
	return p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom
}

func rectIntersects(a, b rect) bool {
	return a.Left < b.Right && a.Right > b.Left && a.Top < b.Bottom && a.Bottom > b.Top
}

func rectContainsRect(outer, inner rect) bool {
	return inner.Left >= outer.Left && inner.Top >= outer.Top && inner.Right <= outer.Right && inner.Bottom <= outer.Bottom
}

// foregroundRectTargetsDisplay attributes a window to the target display.
// Windows fully contained by the display are unambiguous. A window spanning
// displays is attributed using the current cursor position as a best-effort tie-breaker.
func foregroundRectTargetsDisplay(windowRect, targetRect rect, cursor point) bool {
	if !rectIntersects(windowRect, targetRect) {
		return false
	}
	if rectContainsRect(targetRect, windowRect) {
		return true
	}
	return pointInsideRect(cursor, targetRect)
}

func isModifierKey(vk uint16) bool {
	switch vk {
	case 0x10, 0x11, 0x12, 0x5B, 0x5C, // Shift, Control, Alt, Windows
		0xA0, 0xA1, 0xA2, 0xA3, 0xA4, 0xA5: // left/right variants
		return true
	default:
		return false
	}
}

// isSystemNavigationKey preserves common Windows navigation while the overlay is visible.
// Modifier state is tracked by the hook itself; GetAsyncKeyState is intentionally not used
// because Windows documents that it is not yet updated when the low-level hook runs.
func isSystemNavigationKey(vk uint16, altDown, ctrlDown, winDown bool) bool {
	if isModifierKey(vk) || winDown {
		return true
	}
	if altDown && (vk == 0x09 || vk == 0x1B) { // Alt+Tab or Alt+Esc
		return true
	}
	if ctrlDown && vk == wakeKeyEscape { // Ctrl+Esc opens the Start menu
		return true
	}
	return false
}
