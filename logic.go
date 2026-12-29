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

// isWakeKey identifies the two keys that dismiss the OLED overlay.
func isWakeKey(vk uint16) bool {
	return vk == wakeKeySpace || vk == wakeKeyEscape
}

// pointInsideRect uses a half-open rectangle, matching Win32 monitor bounds.
func pointInsideRect(p point, r rect) bool {
	return p.X >= r.Left && p.X < r.Right && p.Y >= r.Top && p.Y < r.Bottom
}
