package main

const (
	workIdleMs        = 120_000
	quietIdleMs       = 300_000
	recentInputMs     = 30_000
	fullscreenCheckMs = 5_000
)

func idleDescription() string { return "2 min while working elsewhere, 5 min when idle" }

// Times use the same monotonic millisecond clock as the Windows controller.
type idleTracker struct {
	target, anyInput uint64
	fullscreen       bool
	nextCheck        uint64
}

func (i *idleTracker) reset(now uint64) {
	*i = idleTracker{target: now, anyInput: now}
}

func (i *idleTracker) input(now uint64, onTarget bool) {
	i.anyInput = now
	if onTarget {
		i.target = now
	}
}

// Only automatic starts consult this policy. A blocked start keeps checking
// even when input resumes, so leaving fullscreen always gets a fresh delay.
func (i *idleTracker) shouldStart(now uint64, p preferences, fullscreen func() bool) bool {
	if p.Timeout == "manual" {
		return false
	}
	if i.fullscreen {
		if now >= i.nextCheck {
			if !fullscreen() {
				i.reset(now)
			} else {
				i.nextCheck = now + fullscreenCheckMs
			}
		}
		return false
	}
	idle := now - i.target
	if !p.due(idle, now-i.anyInput) {
		return false
	}
	if p.RespectFullscreen && fullscreen() {
		i.fullscreen = true
		i.nextCheck = now + fullscreenCheckMs
		return false
	}
	return true
}
