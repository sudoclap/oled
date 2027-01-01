package main

// Lock, transport and sleep notifications may overlap and arrive in any order.
// Keep them independent so waking a locked PC cannot restart monitoring.
type sessionState struct {
	locked, disconnected, sleeping, displayOff bool
}

func (s sessionState) paused() bool {
	return s.locked || s.disconnected || s.sleeping || s.displayOff
}

const (
	wmSessionChange      = 0x02B1
	wmPowerBroadcast     = 0x0218
	consoleConnect       = 1
	consoleDisconnect    = 2
	remoteConnect        = 3
	remoteDisconnect     = 4
	sessionLock          = 7
	sessionUnlock        = 8
	powerSettingChange   = 0x8013
	powerSuspend         = 4
	powerResumeCritical  = 6
	powerResume          = 7
	powerResumeAutomatic = 18
)

func (s sessionState) next(message uint32, event uintptr) sessionState {
	switch message {
	case wmSessionChange:
		switch event {
		case sessionLock:
			s.locked = true
		case sessionUnlock:
			s.locked = false
		case consoleDisconnect, remoteDisconnect:
			s.disconnected = true
		case consoleConnect, remoteConnect:
			s.disconnected = false
		}
	case wmPowerBroadcast:
		switch event {
		case powerSuspend:
			s.sleeping = true
		case powerResume, powerResumeCritical, powerResumeAutomatic:
			s.sleeping = false
		}
	}
	return s
}

// Windows reports off (0), on (1) or dim (2). Dimming still leaves a visible desktop.
func (s sessionState) withDisplayPower(value uint32) sessionState {
	if value <= 2 {
		s.displayOff = value == 0
	}
	return s
}
