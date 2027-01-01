package main

import (
	"strconv"
	"strings"
)

// Match Win32 MOD_* values. Require two modifiers to protect normal typing.
const (
	modAlt   = 1
	modCtrl  = 2
	modShift = 4
)

type shortcut struct{ mods, key uint16 }

func (s shortcut) label() string {
	var prefix string
	switch s.mods {
	case modCtrl | modShift:
		prefix = "Ctrl+Shift+"
	case modCtrl | modAlt:
		prefix = "Ctrl+Alt+"
	case modAlt | modShift:
		prefix = "Alt+Shift+"
	case modCtrl | modAlt | modShift:
		prefix = "Ctrl+Alt+Shift+"
	default:
		return ""
	}
	k := s.key
	switch {
	case k >= 'A' && k <= 'Z', k >= '0' && k <= '9':
		return prefix + string(rune(k))
	case k >= 0x70 && k <= 0x7a:
		if k == 0x73 && s.mods&modAlt != 0 {
			return ""
		}
		return prefix + "F" + strconv.Itoa(int(k-0x70+1))
	case k == 0x21:
		return prefix + "PageUp"
	case k == 0x22:
		return prefix + "PageDown"
	case k == 0x23:
		return prefix + "End"
	case k == 0x24:
		return prefix + "Home"
	}
	return ""
}

// Parse only combinations the shortcut picker can produce.
func parseShortcut(original string) (shortcut, bool) {
	text := original
	var s shortcut
	for {
		prefix, rest, ok := strings.Cut(text, "+")
		if !ok {
			break
		}
		switch prefix {
		case "Alt":
			s.mods |= modAlt
		case "Ctrl":
			s.mods |= modCtrl
		case "Shift":
			s.mods |= modShift
		default:
			return shortcut{}, false
		}
		text = rest
	}
	switch text {
	case "PageUp":
		s.key = 0x21
	case "PageDown":
		s.key = 0x22
	case "End":
		s.key = 0x23
	case "Home":
		s.key = 0x24
	default:
		if len(text) == 1 {
			s.key = uint16(text[0])
		} else if strings.HasPrefix(text, "F") {
			n, err := strconv.Atoi(text[1:])
			if err != nil || n < 1 || n > 11 {
				return shortcut{}, false
			}
			s.key = uint16(0x70 + n - 1)
		}
	}
	if s.key == 0 || s.label() != original {
		return shortcut{}, false
	}
	return s, true
}

func (s shortcut) matches(key uint16, m modifierState) bool {
	if s.key == 0 || key != s.key || m.win() {
		return false
	}
	var mods uint16
	if m.ctrl() {
		mods |= modCtrl
	}
	if m.alt() {
		mods |= modAlt
	}
	if m[0x10] || m[0xA0] || m[0xA1] {
		mods |= modShift
	}
	return mods == s.mods
}
