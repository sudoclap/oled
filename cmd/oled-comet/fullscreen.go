package main

// Require the visible frame and client area to fill one display. This keeps
// ordinary maximized windows with borders or a taskbar out of the way.
func fillsDisplay(screen, frame, client rect) bool {
	return screen.Right > screen.Left && screen.Bottom > screen.Top &&
		frame == screen && client.Right-client.Left == screen.Right-screen.Left &&
		client.Bottom-client.Top == screen.Bottom-screen.Top
}

// A notification or playback control can obscure one or two sample points.
// Require the same top-level window at a majority of the five positions.
func dominantWindow(screen rect, at func(point) uintptr) uintptr {
	w, h := screen.Right-screen.Left, screen.Bottom-screen.Top
	var hits [5]uintptr
	for i, offset := range [...]point{{2, 2}, {1, 1}, {3, 3}, {1, 3}, {3, 1}} {
		hwnd := at(point{screen.Left + w*offset.X/4, screen.Top + h*offset.Y/4})
		if hwnd == 0 {
			continue
		}
		hits[i] = hwnd
		count := 0
		for _, prev := range hits[:i+1] {
			if prev == hwnd {
				count++
			}
		}
		if count >= 3 {
			return hwnd
		}
	}
	return 0
}
