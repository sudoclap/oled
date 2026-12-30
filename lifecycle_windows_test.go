//go:build windows

package main

import (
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
