package main

import "testing"

func TestMonitoringGate(t *testing.T) {
	for bits := 0; bits < 128; bits++ {
		c := controls{manualPause: bits&1 != 0, failed: bits&2 != 0}
		s := sessionState{locked: bits&4 != 0, sleeping: bits&8 != 0, disconnected: bits&16 != 0}
		picking, exiting := bits&32 != 0, bits&64 != 0
		if c.canStart(s, false, picking, exiting) {
			t.Fatal("allowed without a display")
		}
		if c.canStart(s, true, picking, exiting) != (bits&^1 == 0) || (c.canStart(s, true, picking, exiting) && c.automatic(defaults())) != (bits == 0) {
			t.Fatalf("incorrect permission for flags %07b", bits)
		}
	}
}

func TestManualPauseSurvivesSessionCycle(t *testing.T) {
	c := controls{manualPause: true}
	var s sessionState
	s = s.next(wmSessionChange, sessionLock).next(wmPowerBroadcast, powerSuspend)
	s = s.next(wmPowerBroadcast, powerResume).next(wmSessionChange, sessionUnlock)
	if !c.canStart(s, true, false, false) || c.automatic(defaults()) {
		t.Fatal("unlock erased manual pause")
	}
	c.manualPause = false
	if !c.canStart(s, true, false, false) || !c.automatic(defaults()) {
		t.Fatal("resume failed")
	}
}

func TestManualStart(t *testing.T) {
	bounds := rect{-3440, 0, 0, 1440}
	origin := point{-100, 100}
	for _, tt := range []struct {
		name  string
		p     point
		flags uint16
		want  bool
	}{
		{"menu release", origin, 2, false},
		{"slight movement", point{-96, 105}, 0, false},
		{"intentional movement", point{-106, 100}, 0, true},
		{"click", origin, 1, true},
		{"right click", origin, 4, true},
		{"wheel", origin, 0x400, true},
		{"other screen", point{10, 100}, 1, false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			g := mouseGuard{origin: origin, armed: true}
			if g.accept(tt.p, bounds, tt.flags) != tt.want {
				t.Fatal("wrong wake decision")
			}
		})
	}
	g := mouseGuard{origin: origin, armed: true}
	if g.accept(point{1, 100}, bounds, 0) || !g.accept(origin, bounds, 0) {
		t.Fatal("returning to OLED should wake")
	}
	normal := mouseGuard{}
	if !normal.accept(origin, bounds, 0) {
		t.Fatal("ordinary wake gained a dead zone")
	}
}

func TestDisplayRevalidation(t *testing.T) {
	old := monitorCandidate{IdentityKey: "PATH:a", Monitor: 1, Rect: rect{0, 0, 1920, 1080}}
	if !sameDisplay(old, old) {
		t.Fatal("identical target changed")
	}
	for i := 0; i < 3; i++ {
		other := old
		switch i {
		case 0:
			other.Monitor++
		case 1:
			other.Rect.Right++
		case 2:
			other.IdentityKey = "PATH:b"
		}
		if sameDisplay(old, other) {
			t.Fatal("accepted stale display")
		}
	}
}

func BenchmarkMouseGuard(b *testing.B) {
	bounds := rect{0, 0, 3440, 1440}
	guard := mouseGuard{origin: point{500, 500}, armed: true}
	for b.Loop() {
		guard.accept(point{501, 500}, bounds, 0)
	}
}
