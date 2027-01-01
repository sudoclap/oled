package main

const (
	mfPopup     = 0x10
	mfChecked   = 8
	menuPause15 = 41100 + iota
	menuPause30
	menuPause60
	menuComets
	menuBlackout
	menuFullscreen
	menuShortcut
	menuDisableShortcut
	menuDefaults
	menuTimeoutBase = 41200
)

func subMenu(parent uintptr, label string) uintptr {
	child, _, _ := procCreatePopupMenu.Call()
	if child == 0 {
		return 0
	}
	if !appendTrayMenuItem(parent, mfPopup, child, label) {
		procDestroyMenu.Call(child)
		return 0
	}
	return child // DestroyMenu on the parent owns all attached children.
}

func option(menu, id uintptr, label string, checked bool) {
	flags := uint32(mfString)
	if checked {
		flags |= mfChecked
	}
	appendTrayMenuItem(menu, flags, id, label)
}

func appendControls(menu uintptr) {
	if canStartManually() {
		if state.overlayOn {
			appendTrayMenuItem(menu, mfString, menuDismiss, "Dismiss screensaver")
		} else {
			appendTrayMenuItem(menu, mfString, menuStart, "Start screensaver now")
		}
	}
	if state.target.Monitor == 0 || state.picker != 0 || state.session.paused() {
		return
	}
	if state.controls.manualPause || state.controls.failed {
		appendTrayMenuItem(menu, mfString, menuResume, "Resume monitoring")
	} else if state.config.Timeout != "manual" {
		if pause := subMenu(menu, "Pause monitoring"); pause != 0 {
			appendTrayMenuItem(pause, 0, menuPause15, "15 minutes")
			appendTrayMenuItem(pause, 0, menuPause30, "30 minutes")
			appendTrayMenuItem(pause, 0, menuPause60, "1 hour")
			appendTrayMenuItem(pause, 0, menuPause, "Until resumed")
		}
	}
	if canStartManually() {
		appendSettings(menu)
	}
}

func appendSettings(parent uintptr) {
	menu := subMenu(parent, "Settings")
	if menu == 0 {
		return
	}
	p := state.config.preferences
	if timeout := subMenu(menu, "Idle timeout"); timeout != 0 {
		for idx, v := range timeouts {
			option(timeout, menuTimeoutBase+uintptr(idx), v.label, p.Timeout == v.key)
		}
	}
	if animation := subMenu(menu, "Animation"); animation != 0 {
		option(animation, menuComets, "Orbit Comets", p.Animation == "comets")
		option(animation, menuBlackout, "Blackout", p.Animation == "blackout")
	}
	option(menu, menuFullscreen, "Respect fullscreen apps", p.RespectFullscreen)
	if keys := subMenu(menu, "Keyboard shortcut"); keys != 0 {
		label := p.Hotkey
		if label == "" {
			label = "Disabled"
		} else if state.hotkey.id == 0 {
			label += " (unavailable)"
		}
		appendTrayMenuItem(keys, mfGray, 0, label)
		appendTrayMenuItem(keys, 0, menuShortcut, "Set shortcut...")
		appendTrayMenuItem(keys, 0, menuDisableShortcut, "Disable")
	}
	appendTrayMenuItem(menu, mfSeparator, 0, "")
	appendTrayMenuItem(menu, 0, menuDefaults, "Restore defaults...")
}

func changeSettings(id uintptr) {
	if !canStartManually() {
		return
	}
	p := state.config.preferences
	switch id {
	case menuShortcut:
		openShortcutDialog()
		return
	case menuDisableShortcut:
		p.Hotkey = ""
	case menuFullscreen:
		p.RespectFullscreen = !p.RespectFullscreen
	case menuComets:
		p.Animation = "comets"
	case menuBlackout:
		p.Animation = "blackout"
	case menuDefaults:
		if showDialog(appName, "Restore default settings? Your selected display and any current pause will be kept.", mbYesNo|mbDefaultNo|mbIconQuestion) != idYes || !canStartManually() {
			return
		}
		p = defaults()
	default:
		idx := id - menuTimeoutBase
		if idx >= uintptr(len(timeouts)) {
			return
		}
		p.Timeout = timeouts[idx].key
	}
	if p == state.config.preferences || !savePreferences(p) {
		return
	}
	active := state.overlayOn
	stopMonitoring()
	state.idle.reset(tickNow())
	if active {
		startScreensaver(true)
	} else {
		startMonitoring()
	}
	updateTrayStatus()
}
