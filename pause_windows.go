package main

import "time"

const timerPause = 6

// The pause deadline is separate from monitoring. Locking the session or
// manually showing the saver must not cancel the user's pause.
func pauseFor(minutes uint64) {
	if !canStartManually() {
		return
	}
	until := uint64(0)
	if minutes != 0 {
		delay := minutes * 60000
		until = tickNow() + delay
		if id, _, err := procSetTimer.Call(state.controller, timerPause, uintptr(delay), 0); id == 0 {
			showError("Could not schedule a pause.", err)
			return
		}
	}
	state.controls.manualPause = true
	state.controls.pauseUntil = until
	stopMonitoring()
	updateTrayStatus()
}

func resumeMonitoring() {
	procKillTimer.Call(state.controller, timerPause)
	state.controls.manualPause = false
	state.controls.pauseUntil = 0
	handleDisplayChange()
}

func expirePause() {
	now := tickNow()
	if !state.controls.expire(now) {
		return
	}
	procKillTimer.Call(state.controller, timerPause)
	if !state.overlayOn {
		state.idle.reset(now)
		startMonitoring()
	}
	updateTrayStatus()
}

func pauseLabel() string {
	until := state.controls.pauseUntil
	if now := tickNow(); until > now {
		return "Paused until " + time.Now().Add(time.Duration(until-now)*time.Millisecond).Format("15:04")
	}
	return "Paused"
}
