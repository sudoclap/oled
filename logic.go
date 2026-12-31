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

const wakeKeyEscape uint16 = 0x1B

// isWakeKey identifies the single default key that dismisses the OLED overlay.
func isWakeKey(vk uint16) bool {
	return vk == wakeKeyEscape
}

type keyboardAction uint8

const (
	keyboardPass keyboardAction = iota
	keyboardSuppress
	keyboardWake
)

type keyboardContext struct {
	overlay, targetForeground bool
	alt, ctrl, win            bool
}

// decideTargetKeyboardAction keeps system navigation available while ensuring
// ordinary keys never reach the app hidden behind the OLED overlay.
func decideTargetKeyboardAction(vk uint16, ctx keyboardContext) keyboardAction {
	if !ctx.overlay || !ctx.targetForeground || isSystemNavigationKey(vk, ctx.alt, ctx.ctrl, ctx.win) {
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

// A narrow border outside a maximized window should not move keyboard focus
// to the pointer's display. Only a near-even split uses the pointer.
func foregroundRectTargetsDisplay(window, target rect, cursorOn func(rect) bool) bool {
	if !rectIntersects(window, target) {
		return false
	}
	width := int64(window.Right) - int64(window.Left)
	height := int64(window.Bottom) - int64(window.Top)
	if width <= 0 || height <= 0 {
		return false
	}
	x := min(window.Right, target.Right) - max(window.Left, target.Left)
	y := min(window.Bottom, target.Bottom) - max(window.Top, target.Top)
	share := float64(x) * float64(y) / (float64(width) * float64(height))
	if share >= 0.55 {
		return true
	}
	if share <= 0.45 {
		return false
	}
	return cursorOn(target)
}

func monitoringStatus(connected, paused, active bool) string {
	switch {
	case !connected:
		return "Waiting for display"
	case paused:
		return "Monitoring paused"
	case active:
		return "Screensaver active"
	default:
		return "Monitoring"
	}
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

// Track each modifier separately so releasing one side preserves the other.
type modifierState [0xA6]bool

func (m *modifierState) update(vk uint16, down bool) {
	if isModifierKey(vk) && int(vk) < len(m) {
		m[vk] = down
	}
}

func (m *modifierState) ctrl() bool { return m[0x11] || m[0xA2] || m[0xA3] }
func (m *modifierState) alt() bool  { return m[0x12] || m[0xA4] || m[0xA5] }
func (m *modifierState) win() bool  { return m[0x5B] || m[0x5C] }
