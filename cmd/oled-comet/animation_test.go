package main

import (
	"math"
	"testing"
	"time"
)

func TestCometAnimatorCreatesFourCometsInsideDisplay(t *testing.T) {
	animator := newCometAnimatorWithSeed(3440, 1440, 42)
	if len(animator.comets) != cometCount {
		t.Fatalf("comet count = %d, want %d", len(animator.comets), cometCount)
	}
	for i, c := range animator.comets {
		if c.X < 0 || c.X >= 3440 || c.Y < 0 || c.Y >= 1440 {
			t.Fatalf("comet %d spawned outside display: %+v", i, c)
		}
		if c.LifeSeconds < 24 || c.LifeSeconds > 45 {
			t.Fatalf("comet %d lifetime out of bounds: %.2f", i, c.LifeSeconds)
		}
		if c.TailLength < 69 || c.TailLength > 117 {
			t.Fatalf("comet %d tail length out of bounds: %.2f", i, c.TailLength)
		}
		if c.Radius < 4.7 || c.Radius > 7 {
			t.Fatalf("comet %d radius out of bounds: %.2f", i, c.Radius)
		}
		if speed := math.Hypot(c.VelocityX, c.VelocityY); speed < 24 || speed > 42 {
			t.Fatalf("comet %d speed out of bounds: %.2f", i, speed)
		}
	}
}

func TestCometSpawnPointsAreDistributed(t *testing.T) {
	animator := newCometAnimatorWithSeed(3440, 1440, 42)
	minimumDistance := 100.0
	for i := range animator.comets {
		for j := i + 1; j < len(animator.comets); j++ {
			a := animator.comets[i]
			b := animator.comets[j]
			distance := math.Hypot(a.X-b.X, a.Y-b.Y)
			if distance < minimumDistance {
				t.Fatalf("comets %d and %d spawned too close: %.1f px", i, j, distance)
			}
		}
	}
}

func TestCometBrightnessFadesInAndOut(t *testing.T) {
	c := comet{AgeSeconds: 0, LifeSeconds: 12, FadeIn: 2, FadeOut: 3}
	if got := c.brightness(); got != 0 {
		t.Fatalf("new comet brightness = %.2f, want 0", got)
	}
	c.AgeSeconds = c.FadeIn
	if got := c.brightness(); math.Abs(got-1) > 0.0001 {
		t.Fatalf("brightness after fade-in = %.2f, want 1", got)
	}
	c.AgeSeconds = c.LifeSeconds - c.FadeOut/2
	if got := c.brightness(); math.Abs(got-0.5) > 0.0001 {
		t.Fatalf("brightness during fade-out = %.2f, want 0.5", got)
	}
}

func TestCometAnimatorAdvances(t *testing.T) {
	animator := newCometAnimatorWithSeed(1920, 1080, 7)
	before := animator.comets[0]
	animator.advance(250 * time.Millisecond)
	after := animator.comets[0]
	if before.X == after.X && before.Y == after.Y {
		t.Fatal("comet did not move after an animation step")
	}
}

func TestAmbientPaletteIsMuted(t *testing.T) {
	for i, c := range ambientPalette {
		if c.R > 64 || c.G > 64 || c.B > 64 {
			t.Fatalf("palette entry %d exceeds the 64/255 channel ceiling: %+v", i, c)
		}
	}
}

func TestCometAnimatorAdaptsToCommonAspectRatios(t *testing.T) {
	formats := []struct {
		name          string
		width, height int32
	}{
		{"16:9", 2560, 1440},
		{"21:9", 3440, 1440},
		{"21:10", 3024, 1440},
		{"32:9", 5120, 1440},
	}
	for _, format := range formats {
		t.Run(format.name, func(t *testing.T) {
			animator := newCometAnimatorWithSeed(format.width, format.height, 99)
			for range 100 {
				animator.advance(66 * time.Millisecond)
			}
			for i, c := range animator.comets {
				if c.X < 0 || c.X >= float64(format.width) || c.Y < 0 || c.Y >= float64(format.height) {
					t.Fatalf("comet %d outside %s bounds: %+v", i, format.name, c)
				}
			}
		})
	}
}

func TestCometDamageRegionsStayLocal(t *testing.T) {
	animator := newCometAnimatorWithSeed(3440, 1440, 123)
	regions := animator.advance(66 * time.Millisecond)
	for i, region := range regions {
		if region.Right == 0 && region.Bottom == 0 {
			continue
		}
		if region.Right-region.Left > 250 || region.Bottom-region.Top > 250 {
			t.Fatalf("damage region %d is unexpectedly large: %+v", i, region)
		}
	}
}

func TestCometRespawnInvalidatesOldAndNewLocations(t *testing.T) {
	animator := newCometAnimatorWithSeed(1000, 700, 1234)
	animator.comets[0] = comet{
		X: 0.1, Y: 300, VelocityX: -20, VelocityY: 0,
		AgeSeconds: 9.99, LifeSeconds: 10, TailLength: 40, Color: ambientPalette[0],
	}
	regions := animator.advance(66 * time.Millisecond)
	for _, index := range []int{0, 1} {
		region := regions[index]
		if region.Right <= region.Left || region.Bottom <= region.Top {
			t.Fatalf("respawn region %d was not marked dirty: %+v", index, region)
		}
	}
}

func TestCometBoundsAreClippedToDisplay(t *testing.T) {
	c := comet{X: 1, Y: 1, VelocityX: -20, VelocityY: -20, TailLength: 60}
	a := newCometAnimatorWithSeed(100, 80, 1)
	n := 0
	a.pieces(cometBounds(c), func(b rect) {
		if b.Left < 0 || b.Top < 0 || b.Right > 100 || b.Bottom > 80 {
			t.Fatal(b)
		}
		n++
	})
	if n != 4 {
		t.Fatal(n)
	}
}
func BenchmarkMotion(b *testing.B) {
	a := newCometAnimatorWithSeed(3440, 1440, 42)
	for b.Loop() {
		a.advance(66 * time.Millisecond)
	}
}

func TestSignaturePersistsAcrossRespawns(t *testing.T) {
	a := newCometAnimatorWithSeed(3440, 1440, 19)
	for range 2400 {
		a.advance(66 * time.Millisecond)
		if a.comets[0].Color != ambientPalette[0] {
			t.Fatal("lost signature color")
		}
		for i, c := range a.comets {
			for _, other := range a.comets[:i] {
				if c.Color == other.Color {
					t.Fatal("duplicate color")
				}
			}
		}
	}
}

func TestTickLimitsDelayedFrames(t *testing.T) {
	a := newCometAnimatorWithSeed(3440, 1440, 8)
	if a.comets[0].brightness() != 1 {
		t.Fatal("no immediate feedback")
	}
	start := time.Now()
	a.lastTick = start
	before := a.comets[0].AgeSeconds
	a.tick(start.Add(time.Minute))
	a.tick(start.Add(time.Minute + 30*time.Millisecond))
	if got := a.comets[0].AgeSeconds - before; math.Abs(got-.155) > 1e-9 {
		t.Fatalf("elapsed %.6f", got)
	}
}

func TestCornerDamage(t *testing.T) {
	const w, h = 3440, 1440
	for _, dx := range []float64{-1, 1} {
		for _, dy := range []float64{-1, 1} {
			a := newCometAnimatorWithSeed(w, h, 99)
			c := &a.comets[0]
			c.X, c.Y = w/2+dx*(w/2-.3), h/2+dy*(h/2-.3)
			c.VelocityX, c.VelocityY = 27*dx, 27*dy
			old := cometBounds(*c)
			dirty := a.advance(66 * time.Millisecond)
			if c.X < 0 || c.X >= w || c.Y < 0 || c.Y >= h {
				t.Fatal("head left display")
			}
			var regions []rect
			a.pieces(dirty[0], func(r rect) {
				if r.Right-r.Left > 180 || r.Bottom-r.Top > 180 {
					t.Fatal("oversized repaint", r)
				}
				regions = append(regions, r)
			})
			for _, bounds := range []rect{old, cometBounds(*c)} {
				a.pieces(bounds, func(b rect) {
					for _, r := range regions {
						if unionRects(r, b) == r {
							return
						}
					}
					t.Fatal("unpainted region", b)
				})
			}
		}
	}
}
