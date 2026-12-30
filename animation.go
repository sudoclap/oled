package main

import (
	"math"
	"math/rand"
	"time"
)

const (
	cometCount        = 4
	cometTrailSamples = 5
	cometFadeIn       = 1.4
	cometFadeOut      = 2.0
)

// colorRGB stores the deliberately muted colors used by the ambient animation.
// Every palette channel is capped at 28/255 before animation fading is applied.
type colorRGB struct {
	R, G, B uint8
}

type comet struct {
	X, Y        float64
	VelocityX   float64
	VelocityY   float64
	AgeSeconds  float64
	LifeSeconds float64
	TailLength  float64
	Radius      float64
	Color       colorRGB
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
}

var ambientPalette = [...]colorRGB{
	{R: 12, G: 27, B: 25}, // muted teal
	{R: 19, G: 15, B: 28}, // muted violet
	{R: 28, G: 21, B: 12}, // muted amber
	{R: 11, G: 19, B: 28}, // muted blue
	{R: 26, G: 14, B: 21}, // muted rose
}

// newCometAnimator creates a small, allocation-free animation state for one display.
func newCometAnimator(width, height int32) *cometAnimator {
	return newCometAnimatorWithSeed(width, height, time.Now().UnixNano())
}

// newCometAnimatorWithSeed keeps animation tests deterministic without affecting runtime behavior.
func newCometAnimatorWithSeed(width, height int32, seed int64) *cometAnimator {
	a := &cometAnimator{
		width:  math.Max(1, float64(width)),
		height: math.Max(1, float64(height)),
		rng:    rand.New(rand.NewSource(seed)),
	}
	for i := range a.comets {
		a.comets[i] = a.spawnComet(i)
	}
	return a
}

// advance moves each comet and returns only the old/new screen regions that need repainting.
func (a *cometAnimator) advance(delta time.Duration) [cometCount * 2]rect {
	var dirty [cometCount * 2]rect
	seconds := delta.Seconds()
	if seconds <= 0 || seconds > 0.5 {
		return dirty
	}

	for i := range a.comets {
		c := &a.comets[i]
		oldBounds := cometBounds(*c, a.width, a.height)
		c.AgeSeconds += seconds
		c.X += c.VelocityX * seconds
		c.Y += c.VelocityY * seconds

		if c.X < 0 || c.X >= a.width || c.Y < 0 || c.Y >= a.height || c.AgeSeconds >= c.LifeSeconds {
			dirty[i*2] = oldBounds
			a.comets[i] = a.spawnComet(i)
			dirty[i*2+1] = cometBounds(a.comets[i], a.width, a.height)
			continue
		}

		dirty[i*2] = unionRects(oldBounds, cometBounds(*c, a.width, a.height))
	}
	return dirty
}

// cometBounds includes the head, trail and glow margin, clipped to the display.
func cometBounds(c comet, width, height float64) rect {
	speed := math.Hypot(c.VelocityX, c.VelocityY)
	if speed <= 0 {
		return rect{}
	}
	dx := c.VelocityX / speed
	dy := c.VelocityY / speed
	tailX := c.X - dx*c.TailLength
	tailY := c.Y - dy*c.TailLength
	margin := int32(5)
	bounds := rect{
		Left:   int32(math.Floor(math.Min(c.X, tailX))) - margin,
		Top:    int32(math.Floor(math.Min(c.Y, tailY))) - margin,
		Right:  int32(math.Ceil(math.Max(c.X, tailX))) + margin + 1,
		Bottom: int32(math.Ceil(math.Max(c.Y, tailY))) + margin + 1,
	}
	return clampRect(bounds, int32(width), int32(height))
}

func clampRect(r rect, width, height int32) rect {
	if r.Left < 0 {
		r.Left = 0
	}
	if r.Top < 0 {
		r.Top = 0
	}
	if r.Right > width {
		r.Right = width
	}
	if r.Bottom > height {
		r.Bottom = height
	}
	if r.Right < r.Left {
		r.Right = r.Left
	}
	if r.Bottom < r.Top {
		r.Bottom = r.Top
	}
	return r
}

func unionRects(a, b rect) rect {
	return rect{
		Left:   minInt32(a.Left, b.Left),
		Top:    minInt32(a.Top, b.Top),
		Right:  maxInt32(a.Right, b.Right),
		Bottom: maxInt32(a.Bottom, b.Bottom),
	}
}

func minInt32(a, b int32) int32 {
	if a < b {
		return a
	}
	return b
}

func maxInt32(a, b int32) int32 {
	if a > b {
		return a
	}
	return b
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
			nearest = math.Min(nearest, math.Hypot(x-previous.X, y-previous.Y))
		}
		for other := range a.comets {
			if other == index || a.comets[other].LifeSeconds <= 0 {
				continue
			}
			active := a.comets[other]
			nearest = math.Min(nearest, math.Hypot(x-active.X, y-active.Y))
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

	angle := a.rng.Float64() * 2 * math.Pi
	speed := 16.0 + a.rng.Float64()*12.0
	baseTail := clamp(minDimension*0.05, 32, 44)
	return comet{
		X:           bestX,
		Y:           bestY,
		VelocityX:   math.Cos(angle) * speed,
		VelocityY:   math.Sin(angle) * speed,
		LifeSeconds: 9.0 + a.rng.Float64()*7.0,
		TailLength:  baseTail * (0.80 + a.rng.Float64()*0.20),
		Radius:      1.8 + a.rng.Float64()*0.4,
		Color:       ambientPalette[a.rng.Intn(len(ambientPalette))],
	}
}

func (c comet) brightness() float64 {
	fadeIn := clamp(c.AgeSeconds/cometFadeIn, 0, 1)
	remaining := c.LifeSeconds - c.AgeSeconds
	fadeOut := clamp(remaining/cometFadeOut, 0, 1)
	return math.Min(fadeIn, fadeOut)
}

func cometTrailPoint(c comet, fraction float64) point {
	speed := math.Hypot(c.VelocityX, c.VelocityY)
	if speed <= 0 {
		return point{X: int32(math.Round(c.X)), Y: int32(math.Round(c.Y))}
	}
	dx := c.VelocityX / speed
	dy := c.VelocityY / speed
	return point{
		X: int32(math.Round(c.X - dx*c.TailLength*fraction)),
		Y: int32(math.Round(c.Y - dy*c.TailLength*fraction)),
	}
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

func scaledColor(c colorRGB, factor float64) colorRGB {
	return colorRGB{
		R: uint8(clamp(math.Round(float64(c.R)*factor), 0, 255)),
		G: uint8(clamp(math.Round(float64(c.G)*factor), 0, 255)),
		B: uint8(clamp(math.Round(float64(c.B)*factor), 0, 255)),
	}
}

func colorRef(c colorRGB) uintptr {
	return uintptr(uint32(c.R) | uint32(c.G)<<8 | uint32(c.B)<<16)
}

// estimatedLitPixelsPerFrame is a conservative geometric estimate used by tests.
// It intentionally excludes overlap, so the result is an upper-bound estimate.
func estimatedLitPixelsPerFrame() int {
	trailPixelsPerComet := int(math.Ceil(44 * math.Sqrt2)) // conservative diagonal one-pixel trail bound
	headPixelsPerComet := 49                               // 7 x 7 bound for the outer 3 px head disc
	return cometCount * (trailPixelsPerComet + headPixelsPerComet)
}
