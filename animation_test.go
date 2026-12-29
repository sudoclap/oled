package main

import (
	"math"
	"testing"
	"time"
)

func TestParticleAnimatorCreatesThreeParticlesInsideDisplay(t *testing.T) {
	animator := newParticleAnimator(3440, 1440)
	if len(animator.particles) != particleCount {
		t.Fatalf("particle count = %d, want %d", len(animator.particles), particleCount)
	}
	for i, p := range animator.particles {
		if p.X < 0 || p.X >= 3440 || p.Y < 0 || p.Y >= 1440 {
			t.Fatalf("particle %d spawned outside the display: %+v", i, p)
		}
		if p.LifeSeconds < 7 || p.LifeSeconds > 15 {
			t.Fatalf("particle %d lifetime out of bounds: %.2f", i, p.LifeSeconds)
		}
	}
}

func TestParticleBrightnessFadesInAndOut(t *testing.T) {
	p := particle{AgeSeconds: 0, LifeSeconds: 10}
	if got := p.brightness(); got != 0 {
		t.Fatalf("new particle brightness = %.2f, want 0", got)
	}
	p.AgeSeconds = 1.8
	if got := p.brightness(); math.Abs(got-1) > 0.0001 {
		t.Fatalf("particle brightness after fade-in = %.2f, want 1", got)
	}
	p.AgeSeconds = 9.5
	if got := p.brightness(); math.Abs(got-0.2) > 0.0001 {
		t.Fatalf("particle brightness during fade-out = %.2f, want 0.2", got)
	}
}

func TestParticleAnimatorAdvances(t *testing.T) {
	animator := newParticleAnimator(1920, 1080)
	before := animator.particles[0]
	animator.advance(250 * time.Millisecond)
	after := animator.particles[0]
	if before.X == after.X && before.Y == after.Y {
		t.Fatal("particle did not move after an animation step")
	}
}

func TestAmbientPaletteIsSubdued(t *testing.T) {
	for i, c := range ambientPalette {
		if c.R > 40 || c.G > 40 || c.B > 40 {
			t.Fatalf("palette entry %d exceeds the low-intensity ceiling: %+v", i, c)
		}
	}
}

func TestParticleAnimatorAdaptsToCommonAspectRatios(t *testing.T) {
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
			animator := newParticleAnimator(format.width, format.height)
			animator.advance(500 * time.Millisecond)
			for i, p := range animator.particles {
				if p.X < 0 || p.X >= float64(format.width) || p.Y < 0 || p.Y >= float64(format.height) {
					t.Fatalf("particle %d outside %s bounds: %+v", i, format.name, p)
				}
			}
		})
	}
}

func TestParticleDamageRegionsStayLocal(t *testing.T) {
	animator := newParticleAnimator(3440, 1440)
	regions := animator.advance(66 * time.Millisecond)
	for i, region := range regions {
		if region.Right == 0 && region.Bottom == 0 {
			continue
		}
		if region.Right-region.Left > 100 || region.Bottom-region.Top > 100 {
			t.Fatalf("damage region %d is unexpectedly large: %+v", i, region)
		}
	}
}

func TestParticleRespawnInvalidatesOldAndNewLocations(t *testing.T) {
	animator := newParticleAnimator(1000, 700)
	animator.particles[0].X = 0.1
	animator.particles[0].Y = 300
	animator.particles[0].VelocityX = -8
	animator.particles[0].VelocityY = 0
	regions := animator.advance(66 * time.Millisecond)
	if regions[0].Right <= regions[0].Left || regions[0].Bottom <= regions[0].Top {
		t.Fatal("old particle location was not marked dirty")
	}
	if regions[1].Right <= regions[1].Left || regions[1].Bottom <= regions[1].Top {
		t.Fatal("new particle location was not marked dirty")
	}
}
