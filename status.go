package main

import "strconv"

const idleThresholdMs uint64 = 120_000

func idleDescription() string {
	minutes := idleThresholdMs / 60000
	if minutes == 1 {
		return "1 minute"
	}
	return strconv.FormatUint(minutes, 10) + " minutes"
}

// The tray, About dialog and menu use the same status. Monitoring permission
// stays separate so presentation never decides whether to capture input.
type trayStatus struct {
	label  string
	symbol int
}

const (
	symbolMonitoring = iota
	symbolActive
	symbolPaused
	symbolWaiting
)

func (c controls) status(connected, picking, locked, active bool) trayStatus {
	switch {
	case !connected:
		return trayStatus{"Waiting for display", symbolWaiting}
	case picking:
		return trayStatus{"Choosing display", symbolPaused}
	case c.failed:
		return trayStatus{"Monitoring paused - retry with Resume", symbolWaiting}
	case c.manualPause:
		return trayStatus{"Paused", symbolPaused}
	case locked:
		return trayStatus{"Monitoring paused", symbolPaused}
	case active:
		return trayStatus{"Screensaver active", symbolActive}
	default:
		return trayStatus{"Monitoring", symbolMonitoring}
	}
}

// Each theme has four consecutive resources in assets/windows.json.
type trayTheme int

const (
	darkTray  trayTheme = 111
	lightTray trayTheme = 121
	tealTray  trayTheme = 131
)

func systemTheme(value uint32, valid bool) trayTheme {
	if valid {
		switch value {
		case 0:
			return darkTray
		case 1:
			return lightTray
		}
	}
	return tealTray
}

func contrastTheme(background uint32) trayTheme {
	// GetSysColor returns a COLORREF with red in the low byte.
	r, g, b := background&255, background>>8&255, background>>16&255
	if 299*r+587*g+114*b >= 128000 {
		return lightTray
	}
	return darkTray
}

const maxTrayRetries = 10

// A failed update can mean either a missing icon or a temporary shell error.
// Try both operations for the same window and ID before scheduling a retry.
func publishTray(registered bool, send func(add bool) bool) bool {
	return send(!registered) || send(registered)
}

// Ordinary status changes must not restart or spend the recovery budget.
type trayRecovery struct{ remaining int }
type trayAction int

const (
	trayNoAction trayAction = iota
	trayStartTimer
	trayCancelTimer
	trayStop
)

func (r *trayRecovery) result(ok, timerTick bool) trayAction {
	if ok {
		if r.remaining == 0 {
			return trayNoAction
		}
		r.remaining = 0
		return trayCancelTimer
	}
	if r.remaining == 0 {
		r.remaining = maxTrayRetries
		return trayStartTimer
	}
	if timerTick {
		r.remaining--
		if r.remaining == 0 {
			return trayStop
		}
	}
	return trayNoAction
}
