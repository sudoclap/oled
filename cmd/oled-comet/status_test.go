package main

import "testing"

func TestTimeoutText(t *testing.T) {
	if idleDescription() != "2 min while working elsewhere, 5 min when idle" || workIdleMs != 120000 || quietIdleMs != 300000 {
		t.Fatal("timeout changed")
	}
}

func TestTrayState(t *testing.T) {
	for _, tt := range []struct {
		c                                  controls
		connected, picking, locked, active bool
		label                              string
		symbol                             int
	}{
		{controls{}, true, false, false, false, "Monitoring", symbolMonitoring},
		{controls{}, true, false, false, true, "Screensaver active", symbolActive},
		{controls{}, true, true, false, false, "Choosing display", symbolPaused},
		{controls{}, true, false, true, true, "Monitoring paused", symbolPaused},
		{controls{manualPause: true}, true, false, false, false, "Paused", symbolPaused},
		{controls{failed: true}, true, false, false, false, "Monitoring paused - retry with Resume", symbolWaiting},
		{controls{manualPause: true}, false, true, false, false, "Waiting for display", symbolWaiting},
	} {
		got := tt.c.status(tt.connected, tt.picking, tt.locked, tt.active)
		if got.label != tt.label || got.symbol != tt.symbol {
			t.Errorf("expected %s, got %+v", tt.label, got)
		}
	}
}

func TestTrayTheme(t *testing.T) {
	if systemTheme(0, true) != darkTray || systemTheme(1, true) != lightTray ||
		systemTheme(2, true) != tealTray || systemTheme(0, false) != tealTray || systemTheme(1, false) != tealTray {
		t.Fatal("incorrect system preference or fallback")
	}
	if contrastTheme(0) != darkTray || contrastTheme(0xffffff) != lightTray || contrastTheme(0x00ffff) != lightTray {
		t.Fatal("contrast palette mismatch")
	}
}

func TestTrayPublish(t *testing.T) {
	for _, registered := range []bool{false, true} {
		for successAt := 0; successAt <= 2; successAt++ {
			calls := 0
			ok := publishTray(registered, func(add bool) bool {
				calls++
				if add != (registered == (calls == 2)) {
					t.Fatalf("wrong operation at attempt %d", calls)
				}
				return calls == successAt
			})
			if ok != (successAt != 0) || calls > 2 || ok && calls != successAt {
				t.Fatal("incorrect shell retry")
			}
		}
	}
}

func TestTrayRecovery(t *testing.T) {
	var r trayRecovery
	if r.result(true, false) != trayNoAction || r.result(false, false) != trayStartTimer {
		t.Fatal("timer not started on failure")
	}
	if r.result(false, true) != trayNoAction || r.result(true, true) != trayCancelTimer || r.remaining != 0 {
		t.Fatal("successful recovery did not cancel timer")
	}
	if r.result(false, false) != trayStartTimer {
		t.Fatal("second failure did not start recovery")
	}
	for i := 1; i <= 10; i++ {
		if r.result(false, false) != trayNoAction {
			t.Fatal("status changed retry budget")
		}
		want := trayNoAction
		if i == 10 {
			want = trayStop
		}
		if r.result(false, true) != want {
			t.Fatalf("wrong action at tick %d", i)
		}
	}
}
