package main

import "testing"

func TestSessionTransitions(t *testing.T) {
	var s sessionState
	for _, step := range []struct {
		message uint32
		event   uintptr
		paused  bool
	}{
		{wmSessionChange, sessionLock, true},
		{wmPowerBroadcast, powerSuspend, true},
		{wmPowerBroadcast, powerResumeAutomatic, true},
		{wmPowerBroadcast, powerResume, true},
		{wmSessionChange, sessionUnlock, false},
		{wmSessionChange, consoleDisconnect, true},
		{wmSessionChange, sessionLock, true},
		{wmSessionChange, sessionUnlock, true},
		{wmSessionChange, remoteConnect, false},
		{wmSessionChange, remoteDisconnect, true},
		{wmPowerBroadcast, powerSuspend, true},
		{wmSessionChange, consoleConnect, true},
		{wmPowerBroadcast, powerResumeCritical, false},
		{wmSessionChange, sessionUnlock, false},
		{wmPowerBroadcast, 123, false},
	} {
		s = s.next(step.message, step.event)
		if s.paused() != step.paused {
			t.Fatalf("event %d/%d state %+v, want paused=%t", step.message, step.event, s, step.paused)
		}
	}
}
