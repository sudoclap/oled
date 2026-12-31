//go:build windows

package main

import (
	"syscall"
	"testing"
	"unsafe"
)

func TestNotifyIconDataWLayout(t *testing.T) {
	if got, want := unsafe.Sizeof(notifyIconDataW{}), uintptr(976); got != want {
		t.Fatalf("NOTIFYICONDATAW size = %d, want %d", got, want)
	}
}

func TestExitReadyEventName(t *testing.T) {
	if got, want := exitReadyEventName(1234), `Local\OLED.ExitReady.1234`; got != want {
		t.Fatalf("exitReadyEventName() = %q, want %q", got, want)
	}
}

func TestWindowsProceduresAvailable(t *testing.T) {
	for _, proc := range []*syscall.LazyProc{registerSession, unregisterSession, procDwmGetWindowAttribute, procShellNotifyIconW, procRegisterRawInputDevices, procCreateSolidBrush} {
		if err := proc.Find(); err != nil {
			t.Fatal(err)
		}
	}
}

func TestReleaseInputOnPause(t *testing.T) {
	original := state
	defer func() { state = original }()
	state = appState{altDown: true, ctrlDown: true, winDown: true}
	state.suppressedKeys[32] = true
	state.rawBuffer[12] = 42
	handleSessionEvent(wmSessionChange, sessionLock)
	if !state.session.paused() || hasSuppressedKeys() || state.altDown || state.ctrlDown || state.winDown || state.rawBuffer != [128]byte{} {
		t.Fatal("input state was retained after lock")
	}
	beginExit()
	beginExit()
	if !state.exiting {
		t.Fatal("shutdown was not idempotent")
	}
}
