package main

// A manual pause survives lock, sleep and display changes. An input failure
// also stops monitoring, but requires a successful retry before activation.
type controls struct {
	manualPause bool
	pauseUntil  uint64
	failed      bool
}

func (c controls) canStart(session sessionState, connected, selecting, exiting bool) bool {
	return connected && !selecting && !exiting && !session.paused() && !c.failed
}

func (c controls) automatic(p preferences) bool {
	return !c.manualPause && p.Timeout != "manual"
}

type mouseGuard struct {
	origin point
	armed  bool
}

// Only a manual start under the pointer needs a dead zone. Ignore the
// mouse-up that selected the menu item, but always honor a new press.
func (g *mouseGuard) accept(p point, bounds rect, buttons uint16) bool {
	if !pointInsideRect(p, bounds) {
		g.armed = false
		return false
	}
	if g.armed {
		const downOrWheel = 0x0155 | 0x0C00 // five buttons, vertical and horizontal wheel
		const threshold = 6
		dx, dy := p.X-g.origin.X, p.Y-g.origin.Y
		if buttons&downOrWheel == 0 && dx > -threshold && dx < threshold && dy > -threshold && dy < threshold {
			return false
		}
		g.armed = false
	}
	return true
}

func sameDisplay(a, b monitorCandidate) bool {
	return a.IdentityKey == b.IdentityKey && a.Rect == b.Rect && a.Monitor == b.Monitor
}

func (c *controls) expire(now uint64) bool {
	if !c.manualPause || c.pauseUntil == 0 || now < c.pauseUntil {
		return false
	}
	c.manualPause = false
	c.pauseUntil = 0
	return true
}
