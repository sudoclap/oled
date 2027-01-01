package main

import (
	"math"
	"math/rand"
	"time"
)

const (
	cometCount    = 4
	maxFrameDelay = 125 * time.Millisecond
)

type colorRGB struct {
	R, G, B uint8
}

type comet struct {
	X, Y            float64
	VelocityX       float64
	VelocityY       float64
	AgeSeconds      float64
	LifeSeconds     float64
	TailLength      float64
	Radius          float64
	Turn            float64 // signed radians per second
	BaseTurn, Phase float64
	FadeIn, FadeOut float64
	Color           colorRGB
}

type spawnPoint struct {
	X, Y float64
}

type cometAnimator struct {
	width, height float64
	comets        [cometCount]comet
	lastSpawn     [cometCount]spawnPoint
	hasLastSpawn  [cometCount]bool
	rng           *rand.Rand
	tile          cometTile
	lastTick      time.Time
}

var ambientPalette = [...]colorRGB{
	{0, 64, 57},  // Orbit teal, reserved for the signature comet
	{47, 34, 62}, // violet
	{62, 44, 22}, // amber
	{22, 42, 64}, // blue
	{57, 29, 43}, // rose
}

// Scale with the short edge, even in portrait. Bound the cost on large panels.
func cometScale(width, height float64) float64 {
	return min(1.5, math.Min(width, height)/1440)
}

func newCometAnimator(width, height int32) *cometAnimator {
	now := time.Now()
	a := newCometAnimatorWithSeed(width, height, now.UnixNano())
	a.lastTick = now
	return a
}

func (a *cometAnimator) tick(now time.Time) [cometCount * 2]rect {
	delta := now.Sub(a.lastTick)
	a.lastTick = now
	return a.advance(delta)
}

// newCometAnimatorWithSeed keeps animation tests deterministic without affecting runtime behavior.
func newCometAnimatorWithSeed(width, height int32, seed int64) *cometAnimator {
	a := &cometAnimator{
		width:  math.Max(1, float64(width)),
		height: math.Max(1, float64(height)),
		rng:    rand.New(rand.NewSource(seed)),
	}
	// The longest trail spans at most 117 scaled pixels before bend and padding.
	side := int(math.Ceil(150*cometScale(a.width, a.height))) + 8
	a.tile.pixels = make([]uint32, side*side)
	for i := range a.comets {
		a.comets[i] = a.spawnComet(i)
	}
	// Give immediate visual feedback while the companions fade in.
	a.comets[0].AgeSeconds = a.comets[0].FadeIn
	return a
}

// advance moves each comet and returns only the old/new screen regions that need repainting.
func (a *cometAnimator) advance(delta time.Duration) [cometCount * 2]rect {
	var dirty [cometCount * 2]rect
	seconds := min(delta, maxFrameDelay).Seconds()
	if seconds <= 0 {
		return dirty
	}

	for i := range a.comets {
		c := &a.comets[i]
		oldBounds := cometBounds(*c)
		c.AgeSeconds += seconds
		// Vary curvature slowly without reversing or spinning in place.
		c.Turn = c.BaseTurn * (1 + .2*math.Sin(c.Phase+.32*c.AgeSeconds))
		sin, cos := math.Sincos(c.Turn * seconds)
		c.VelocityX, c.VelocityY = c.VelocityX*cos-c.VelocityY*sin, c.VelocityX*sin+c.VelocityY*cos
		c.X += c.VelocityX * seconds
		c.Y += c.VelocityY * seconds

		if c.AgeSeconds >= c.LifeSeconds {
			dirty[i*2] = oldBounds
			a.comets[i] = a.spawnComet(i)
			dirty[i*2+1] = cometBounds(a.comets[i])
			continue
		}

		dirty[i*2] = unionRects(oldBounds, cometBounds(*c))
		if c.X < 0 {
			c.X += a.width
		} else if c.X >= a.width {
			c.X -= a.width
		}
		if c.Y < 0 {
			c.Y += a.height
		} else if c.Y >= a.height {
			c.Y -= a.height
		}
	}
	return dirty
}

func (a *cometAnimator) spawnComet(index int) comet {
	minDimension := math.Min(a.width, a.height)

	minimumDistance := math.Max(64, minDimension*0.14)
	bestX, bestY := 0.0, 0.0
	bestScore := -1.0

	for attempt := 0; attempt < 24; attempt++ {
		x := a.rng.Float64() * a.width
		y := a.rng.Float64() * a.height
		nearest := math.Inf(1)

		if a.hasLastSpawn[index] {
			previous := a.lastSpawn[index]
			nearest = math.Min(nearest, a.distance(x-previous.X, y-previous.Y))
		}
		for other := range a.comets {
			if other == index || a.comets[other].LifeSeconds <= 0 {
				continue
			}
			active := a.comets[other]
			nearest = math.Min(nearest, a.distance(x-active.X, y-active.Y))
		}

		if nearest > bestScore {
			bestX, bestY, bestScore = x, y, nearest
		}
		if nearest >= minimumDistance {
			break
		}
	}

	a.lastSpawn[index] = spawnPoint{X: bestX, Y: bestY}
	a.hasLastSpawn[index] = true

	scale := cometScale(a.width, a.height)
	// One foreground comet, two at middle distance and one farther away.
	depth := [cometCount]float64{1, .84, .79, .68}[index]
	size := scale * depth
	radius := 7 * size
	tail := (85 + 12*a.rng.Float64()) * size * 1.2
	speed := (36 + 6*a.rng.Float64()) * size
	turn := .039 + .019*a.rng.Float64()
	if a.rng.Intn(2) == 0 {
		turn = -turn
	}
	angle := a.rng.Float64() * 2 * math.Pi
	return comet{
		X: bestX, Y: bestY, VelocityX: math.Cos(angle) * speed, VelocityY: math.Sin(angle) * speed,
		AgeSeconds: 0, LifeSeconds: 24 + 21*a.rng.Float64(),
		TailLength: tail, Radius: radius, Turn: turn, BaseTurn: turn, Phase: a.rng.Float64() * 2 * math.Pi,
		FadeIn: 1.5 + a.rng.Float64(), FadeOut: 2.5 + 1.5*a.rng.Float64(), Color: a.spawnColor(index),
	}
}

// Reserve teal for the foreground. Choose a distinct accent for each companion.
func (a *cometAnimator) spawnColor(index int) colorRGB {
	if index == 0 {
		return ambientPalette[0]
	}
	available := ambientPalette
	n := 1
	for _, color := range ambientPalette[1:] {
		used := false
		for i, other := range a.comets {
			if i != index && other.Color == color {
				used = true
				break
			}
		}
		if !used {
			available[n] = color
			n++
		}
	}
	return available[1+a.rng.Intn(n-1)]
}

func (c comet) brightness() float64 {
	fadeIn := clamp(c.AgeSeconds/c.FadeIn, 0, 1)
	remaining := c.LifeSeconds - c.AgeSeconds
	fadeOut := clamp(remaining/c.FadeOut, 0, 1)
	t := min(fadeIn, fadeOut)
	return t * t * (3 - 2*t)
}

func clamp(value, minimum, maximum float64) float64 {
	if value < minimum {
		return minimum
	}
	if value > maximum {
		return maximum
	}
	return value
}

func colorRef(c colorRGB) uintptr {
	return uintptr(uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16)
}
