package main

import (
	"math"
	"math/rand"
	"time"
)

const (
	cometCount   = 4
	cometFadeIn  = 2.0
	cometFadeOut = 3.0
)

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
	Turn        float64 // signed radians per second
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
	tile          cometTile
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
	return newCometAnimatorWithSeed(width, height, time.Now().UnixNano())
}

// newCometAnimatorWithSeed keeps animation tests deterministic without affecting runtime behavior.
func newCometAnimatorWithSeed(width, height int32, seed int64) *cometAnimator {
	a := &cometAnimator{
		width:  math.Max(1, float64(width)),
		height: math.Max(1, float64(height)),
		rng:    rand.New(rand.NewSource(seed)),
	}
	// The longest trail spans at most 180 scaled pixels plus bend and padding.
	side := int(math.Ceil(240*cometScale(a.width, a.height))) + 8
	a.tile.pixels = make([]uint32, side*side)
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
		sin, cos := math.Sincos(c.Turn * seconds)
		c.VelocityX, c.VelocityY = c.VelocityX*cos-c.VelocityY*sin, c.VelocityX*sin+c.VelocityY*cos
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
	// A quadratic arc deviates from its endpoint chord by at most
	// one quarter of the terminal offset. Include the full halo as well.
	bend := c.Turn * c.TailLength * c.TailLength / (2 * speed)
	tailX := c.X - dx*c.TailLength - dy*bend
	tailY := c.Y - dy*c.TailLength + dx*bend
	margin := int32(math.Ceil(2*c.Radius+math.Abs(bend)/4)) + 2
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
		Left:   min(a.Left, b.Left),
		Top:    min(a.Top, b.Top),
		Right:  max(a.Right, b.Right),
		Bottom: max(a.Bottom, b.Bottom),
	}
}

func (a *cometAnimator) spawnComet(index int) comet {
	minDimension := math.Min(a.width, a.height)
	inset := minDimension * .10
	minimumDistance := math.Max(64, minDimension*0.14)
	bestX, bestY := 0.0, 0.0
	bestScore := -1.0

	for attempt := 0; attempt < 24; attempt++ {
		x := inset + a.rng.Float64()*(a.width-2*inset)
		y := inset + a.rng.Float64()*(a.height-2*inset)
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

	scale := cometScale(a.width, a.height)
	// One foreground comet, two at middle distance and one farther away.
	depth := [cometCount]float64{1, .84, .79, .68}[index]
	size := scale * depth
	radius := 7 * size
	tail := (164 + 16*a.rng.Float64()) * size
	speed := (36 + 6*a.rng.Float64()) * size
	turn := .039 + .019*a.rng.Float64()
	if a.rng.Intn(2) == 0 {
		turn = -turn
	}
	angle := a.rng.Float64() * 2 * math.Pi
	// Start away from the edge and point inward on short approaches.
	x, y := bestX, bestY
	if x < 2*inset && math.Cos(angle) < 0 || x > a.width-2*inset && math.Cos(angle) > 0 {
		angle = math.Pi - angle
	}
	if y < 2*inset && math.Sin(angle) < 0 || y > a.height-2*inset && math.Sin(angle) > 0 {
		angle = -angle
	}
	return comet{
		X: x, Y: y, VelocityX: math.Cos(angle) * speed, VelocityY: math.Sin(angle) * speed,
		AgeSeconds: 0, LifeSeconds: 18 + 14*a.rng.Float64(),
		TailLength: tail, Radius: radius, Turn: turn, Color: a.spawnColor(index),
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
	fadeIn := clamp(c.AgeSeconds/cometFadeIn, 0, 1)
	remaining := c.LifeSeconds - c.AgeSeconds
	fadeOut := clamp(remaining/cometFadeOut, 0, 1)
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
