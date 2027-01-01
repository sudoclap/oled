package main

import "testing"

func TestFullscreenBounds(t *testing.T) {
	for _, s := range []rect{{-3440, 0, 0, 1440}, {0, -2160, 3840, 0}, {1920, -400, 3360, 2160}} {
		client := rect{0, 0, s.Right - s.Left, s.Bottom - s.Top}
		if !fillsDisplay(s, s, client) {
			t.Fatal("fullscreen missed", s)
		}
		maximized := s
		maximized.Bottom -= 40
		if fillsDisplay(s, maximized, client) {
			t.Fatal("taskbar ignored")
		}
		other := s
		other.Left += client.Right
		other.Right += client.Right
		if fillsDisplay(s, other, client) {
			t.Fatal("other monitor blocked activation")
		}
		client.Bottom -= 30
		if fillsDisplay(s, s, client) {
			t.Fatal("title bar ignored")
		}
	}
	if fillsDisplay(rect{}, rect{}, rect{}) {
		t.Fatal("accepted invalid display")
	}
}

func TestVisibleWindowMajority(t *testing.T) {
	s := rect{-3440, -200, 0, 1240}
	for _, tt := range []struct {
		windows [5]uintptr
		want    uintptr
	}{
		{[5]uintptr{1, 1, 1, 1, 1}, 1},
		{[5]uintptr{3, 1, 1, 2, 1}, 1},
		{[5]uintptr{0, 0, 0, 1, 1}, 0},
		{[5]uintptr{1, 1, 2, 2, 3}, 0},
	} {
		i := 0
		got := dominantWindow(s, func(p point) uintptr {
			if !pointInsideRect(p, s) {
				t.Fatal("probed another display", p)
			}
			i++
			return tt.windows[i-1]
		})
		if got != tt.want {
			t.Fatalf("%v: %d", tt.windows, got)
		}
	}
}
