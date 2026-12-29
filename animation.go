package main

import (
	"math"
	"math/rand"
	"time"
)

const particleCount = 3

// colorRGB stores a deliberately muted color. The brightest channel used by
// the renderer remains low to keep the illuminated OLED area unobtrusive.
type colorRGB struct {
	R, G, B uint8
}

type particle struct {
	X, Y        float64
	VelocityX   float64
	VelocityY   float64
	AgeSeconds  float64
	LifeSeconds float64
	Radius      float64
	Color       colorRGB
}

type particleAnimator struct {
	width, height float64
	particles     [particleCount]particle
	rng           *rand.Rand
}

var ambientPalette = [...]colorRGB{
	{R: 13, G: 30, B: 34}, // dim teal
	{R: 27, G: 20, B: 34}, // dim violet
	{R: 38, G: 28, B: 14}, // dim amber
	{R: 14, G: 24, B: 38}, // dim blue
	{R: 34, G: 17, B: 24}, // dim rose
}

func newParticleAnimator(width, height int32) *particleAnimator {
	seed := time.Now().UnixNano()
	a := &particleAnimator{
		width:  math.Max(1, float64(width)),
		height: math.Max(1, float64(height)),
		rng:    rand.New(rand.NewSource(seed)),
	}
	for i := range a.particles {
		a.particles[i] = a.spawnParticle(i)
	}
	return a
}

func (a *particleAnimator) advance(delta time.Duration) [particleCount * 2]rect {
	var dirty [particleCount * 2]rect
	seconds := delta.Seconds()
	if seconds <= 0 || seconds > 0.5 {
		return dirty
	}

	for i := range a.particles {
		p := &a.particles[i]
		oldBounds := particleBounds(*p)
		p.AgeSeconds += seconds
		p.X += p.VelocityX * seconds
		p.Y += p.VelocityY * seconds

		// Respawn at a new random location when a particle reaches an edge.
		if p.X < 0 || p.X >= a.width || p.Y < 0 || p.Y >= a.height || p.AgeSeconds >= p.LifeSeconds {
			dirty[i*2] = oldBounds
			*p = a.spawnParticle(i)
			dirty[i*2+1] = particleBounds(*p)
			continue
		}
		dirty[i*2] = unionRects(oldBounds, particleBounds(*p))
	}
	return dirty
}

func particleBounds(p particle) rect {
	radius := int32(math.Max(1, math.Round(p.Radius))) * 3
	centerX := int32(math.Round(p.X))
	centerY := int32(math.Round(p.Y))
	return rect{
		Left:   centerX - radius - 2,
		Top:    centerY - radius - 2,
		Right:  centerX + radius + 3,
		Bottom: centerY + radius + 3,
	}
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

func (a *particleAnimator) spawnParticle(index int) particle {
	// Try to avoid respawning near the previous positions. This reduces
	// repeated illumination of the same small screen area.
	var x, y float64
	for attempt := 0; attempt < 12; attempt++ {
		x = a.rng.Float64() * a.width
		y = a.rng.Float64() * a.height
		farEnough := true
		minDistance := math.Min(a.width, a.height) * 0.10
		for other := range a.particles {
			if other == index {
				continue
			}
			p := a.particles[other]
			if p.LifeSeconds > 0 && math.Hypot(x-p.X, y-p.Y) < minDistance {
				farEnough = false
				break
			}
		}
		if farEnough {
			break
		}
	}

	angle := a.rng.Float64() * 2 * math.Pi
	speed := 5.0 + a.rng.Float64()*10.0 // 5–15 physical pixels per second
	return particle{
		X:           x,
		Y:           y,
		VelocityX:   math.Cos(angle) * speed,
		VelocityY:   math.Sin(angle) * speed,
		LifeSeconds: 7.0 + a.rng.Float64()*8.0,
		Radius:      1.5 + a.rng.Float64()*1.2,
		Color:       ambientPalette[a.rng.Intn(len(ambientPalette))],
	}
}

func (p particle) brightness() float64 {
	fadeIn := clamp(p.AgeSeconds/1.8, 0, 1)
	remaining := p.LifeSeconds - p.AgeSeconds
	fadeOut := clamp(remaining/2.5, 0, 1)
	return math.Min(fadeIn, fadeOut)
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
