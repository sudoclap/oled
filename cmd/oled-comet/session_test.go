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

func TestDisplayPowerTransitions(t *testing.T) {
	off := sessionState{}.withDisplayPower(0)
	if !off.paused() || off.withDisplayPower(99) != off {
		t.Fatal("invalid power state")
	}
	for _, v := range []uint32{1, 2} {
		if off.withDisplayPower(v).paused() {
			t.Fatal("visible display remained paused")
		}
	}
	locked := off.next(wmSessionChange, sessionLock).next(wmPowerBroadcast, powerSuspend)
	if !locked.withDisplayPower(1).next(wmPowerBroadcast, powerResume).paused() {
		t.Fatal("lock lost on wake")
	}
	if !locked.next(wmSessionChange, sessionUnlock).next(wmPowerBroadcast, powerResume).paused() {
		t.Fatal("resumed with display off")
	}
}
