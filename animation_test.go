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
		if c.LifeSeconds < 9 || c.LifeSeconds > 16 {
			t.Fatalf("comet %d lifetime out of bounds: %.2f", i, c.LifeSeconds)
		}
		if c.TailLength < 28 || c.TailLength > 44 {
			t.Fatalf("comet %d tail length out of bounds: %.2f", i, c.TailLength)
		}
		if c.Radius < 1.8 || c.Radius > 2.2 {
			t.Fatalf("comet %d radius out of bounds: %.2f", i, c.Radius)
		}
		if speed := math.Hypot(c.VelocityX, c.VelocityY); speed < 16 || speed > 28 {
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
	c := comet{AgeSeconds: 0, LifeSeconds: 12}
	if got := c.brightness(); got != 0 {
		t.Fatalf("new comet brightness = %.2f, want 0", got)
	}
	c.AgeSeconds = cometFadeIn
	if got := c.brightness(); math.Abs(got-1) > 0.0001 {
		t.Fatalf("brightness after fade-in = %.2f, want 1", got)
	}
	c.AgeSeconds = c.LifeSeconds - cometFadeOut/2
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
		if c.R > 28 || c.G > 28 || c.B > 28 {
			t.Fatalf("palette entry %d exceeds the 28/255 channel ceiling: %+v", i, c)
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
		if region.Right-region.Left > 180 || region.Bottom-region.Top > 100 {
			t.Fatalf("damage region %d is unexpectedly large: %+v", i, region)
		}
	}
}

func TestCometRespawnInvalidatesOldAndNewLocations(t *testing.T) {
	animator := newCometAnimatorWithSeed(1000, 700, 1234)
	animator.comets[0] = comet{
		X: 0.1, Y: 300, VelocityX: -20, VelocityY: 0,
		AgeSeconds: 1, LifeSeconds: 10, TailLength: 40, Color: ambientPalette[0],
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
	bounds := cometBounds(c, 100, 80)
	if bounds.Left < 0 || bounds.Top < 0 || bounds.Right > 100 || bounds.Bottom > 80 {
		t.Fatalf("comet bounds were not clipped: %+v", bounds)
	}
}

func TestCometTrailIsBehindDirection(t *testing.T) {
	c := comet{X: 100, Y: 100, VelocityX: 10, VelocityY: 0, TailLength: 50}
	p := cometTrailPoint(c, 1)
	if p.X >= int32(c.X) || p.Y != int32(c.Y) {
		t.Fatalf("trail point is not behind comet: %+v", p)
	}
}

func TestEstimatedIlluminatedFootprintIsSmall(t *testing.T) {
	const width, height = 1280, 720
	coverage := float64(estimatedLitPixelsPerFrame()) / float64(width*height) * 100
	if coverage > 0.05 {
		t.Fatalf("estimated lit footprint is %.4f%%, want <= 0.05%%", coverage)
	}
}

// estimatedLitPixelsPerFrame is a conservative geometric estimate used by tests.
// It intentionally excludes overlap, so the result is an upper-bound estimate.
func estimatedLitPixelsPerFrame() int {
	trailPixelsPerComet := int(math.Ceil(44 * math.Sqrt2)) // conservative diagonal one-pixel trail bound
	headPixelsPerComet := 49                               // 7 x 7 bound for the outer 3 px head disc
	return cometCount * (trailPixelsPerComet + headPixelsPerComet)
}
