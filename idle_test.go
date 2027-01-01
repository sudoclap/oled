package main

import "testing"

func TestAdaptiveIdle(t *testing.T) {
	const start uint64 = 1 << 34 // uptime beyond a 32-bit tick counter
	for _, tt := range []struct {
		name           string
		other, elapsed uint64
		want           bool
	}{
		{"working just before two minutes", 119999, 119999, false},
		{"working elsewhere", 119999, 120000, true},
		{"brief reading pause", 90000, 120000, true},
		{"longer reading pause", 89999, 120000, false},
		{"away", 0, 299999, false},
		{"no input for five minutes", 0, 300000, true},
		{"return to other screen", 220000, 220000, true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			var idle idleTracker
			idle.reset(start)
			idle.input(start+tt.other, false)
			calls := 0
			got := idle.shouldStart(start+tt.elapsed, defaults(), func() bool { calls++; return false })
			if got != tt.want || (calls != 0) != tt.want {
				t.Fatalf("start=%v, checks=%d", got, calls)
			}
			idle.input(start+tt.elapsed, true)
			if idle.shouldStart(start+tt.elapsed+1, defaults(), nil) {
				t.Fatal("target activity ignored")
			}
		})
	}
}

func TestFullscreenDelay(t *testing.T) {
	var idle idleTracker
	count := 0
	blocked := true
	check := func() bool { count++; return blocked }
	for now := uint64(0); now <= 311000; now += 1000 {
		if idle.shouldStart(now, defaults(), check) {
			t.Fatal("started over fullscreen")
		}
	}
	if count != 3 || !idle.fullscreen {
		t.Fatalf("probes=%d, waiting=%t", count, idle.fullscreen)
	}
	idle.input(312000, true)
	blocked = false
	if idle.shouldStart(315000, defaults(), check) || idle.fullscreen || idle.target != 315000 {
		t.Fatal("fullscreen exit did not reset delay")
	}
	idle.input(430000, false)
	if idle.shouldStart(434999, defaults(), nil) || !idle.shouldStart(435000, defaults(), check) {
		t.Fatal("restart delay")
	}
}

func TestMediaKeys(t *testing.T) {
	ctx := keyboardContext{overlay: true, targetForeground: true}
	for key := uint16(0xAC); key <= 0xB4; key++ {
		want := key >= 0xAD && key <= 0xB3
		if isMediaKey(key) != want || (decideTargetKeyboardAction(key, ctx) == keyboardPass) != want {
			t.Fatalf("key %#x", key)
		}
	}
}

func TestRepeatedActivationCycles(t *testing.T) {
	var i idleTracker
	for cycle := uint64(1); cycle <= 10000; cycle++ {
		start := cycle * 600000
		i.reset(start)
		i.input(start+110000, false)
		if !i.shouldStart(start+120000, defaults(), func() bool { return false }) {
			t.Fatal("idle cycle", cycle)
		}
		i.reset(start + 121000)
		if i.shouldStart(start+122000, defaults(), nil) {
			t.Fatal("immediate restart", cycle)
		}
	}
}
