package main

import (
	"math"
	"os"
	"testing"
	"time"
)

func TestOrbitSilhouette(t *testing.T) {
	a := newCometAnimatorWithSeed(400, 120, 9)
	a.comets = [cometCount]comet{{X: 220, Y: 60, VelocityX: 40, Radius: 7, TailLength: 170, Turn: .05, FadeIn: 2, FadeOut: 3, AgeSeconds: 5, LifeSeconds: 25, Color: ambientPalette[0]}}
	p := a.tile.render(a, rect{0, 0, 400, 120})
	if p[60*400+220] != 0 || p[60*400+210] == 0 || p[52*400+226] == 0 || p[60*400+190] != 0 || p[60*400+240] != 0 {
		t.Fatal("invalid ring, satellite or gap")
	}
	if p[69*400+100] == 0 || p[60*400+100] != 0 {
		t.Fatal("trail did not follow the bend")
	}
}

func TestRasterBounds(t *testing.T) {
	a := newCometAnimatorWithSeed(384, 384, 1)
	all := rect{0, 0, 384, 384}
	ref := make([]uint32, 384*384)
	for i := range 36 {
		angle := float64(i) * math.Pi / 18
		c := comet{X: 192.4, Y: 192.2, VelocityX: 36 * math.Cos(angle), VelocityY: 36 * math.Sin(angle), Turn: .058, Radius: 7, TailLength: 180, FadeIn: 2, FadeOut: 3, AgeSeconds: 5, LifeSeconds: 22, Color: ambientPalette[0]}
		if i%2 == 0 {
			c.Turn = -c.Turn
		}
		clear(ref)
		drawComet(ref, all, all, c, 1)
		a.comets = [cometCount]comet{c, c}
		got := a.tile.render(a, all)
		for j, v := range ref {
			if got[j] != v {
				t.Fatalf("clipped or brightened pixel at angle %d, pixel %d", i*10, j)
			}
		}
	}
}

// Count non-black pixels before presentation. Counting overlaps in both tiles
// deliberately overestimates the illuminated area.
func litPixels(t *testing.T, a *cometAnimator) int {
	count := 0
	for _, c := range a.comets {
		a.pieces(cometBounds(c), func(b rect) {
			for _, p := range a.tile.render(a, b) {
				if p == 0 {
					continue
				}
				if p>>16 > 64 || p>>8&255 > 64 || p&255 > 64 {
					t.Fatalf("overbright pixel %#x", p)
				}
				count++
			}
		})
	}
	return count
}

func TestPixelBudget(t *testing.T) {
	for _, size := range [][2]int32{{1280, 720}, {1920, 1080}, {3440, 1440}, {3024, 1440}, {5120, 1440}, {1440, 2560}, {3840, 2160}} {
		a := newCometAnimatorWithSeed(size[0], size[1], 42)
		peak := 0
		for i := range 480 {
			a.advance(66 * time.Millisecond)
			if i%12 == 0 {
				peak = max(peak, litPixels(t, a))
			}
		}
		coverage := 100 * float64(peak) / (a.width * a.height)
		t.Logf("%dx%d peak %d (%.4f%%)", size[0], size[1], peak, coverage)
		if peak == 0 || coverage > .25 {
			t.Errorf("invalid footprint %.4f%%", coverage)
		}
	}
}

func renderStep(a *cometAnimator) {
	a.advance(66 * time.Millisecond)
	for _, c := range a.comets {
		a.pieces(cometBounds(c), func(b rect) { a.tile.render(a, b) })
	}
}

func TestFrameAllocations(t *testing.T) {
	a := newCometAnimatorWithSeed(3440, 1440, 7)
	if n := testing.AllocsPerRun(100, func() { renderStep(a) }); n != 0 {
		t.Fatalf("allocations per frame %g", n)
	}
}

func BenchmarkRaster(b *testing.B) {
	a := newCometAnimatorWithSeed(3440, 1440, 42)
	for b.Loop() {
		renderStep(a)
	}
}

// Run explicitly with go test -run TestHour -v -count=1 after setting OLED_LONG_TEST=1.
func TestHour(t *testing.T) {
	duration := time.Hour
	if os.Getenv("OLED_LONG_TEST") == "8" {
		duration *= 8
	} else if os.Getenv("OLED_LONG_TEST") != "1" {
		t.Skip("optional one- or eight-hour simulation")
	}
	a := newCometAnimatorWithSeed(3440, 1440, 42)
	initial := cap(a.tile.pixels)
	peak, total, frames, empty := 0, 0, 0, 0
	var bins [9][21]int
	// Per-pixel histories are allocated only by this opt-in test.
	type exposure struct{ last, streak, visits int32 }
	history := make([]exposure, 3440*1440)
	var longest, most int32
	for elapsed := time.Duration(0); elapsed < duration; elapsed += 66 * time.Millisecond {
		a.advance(66 * time.Millisecond)
		n := 0
		frame := int32(frames + 1)
		for _, c := range a.comets {
			a.pieces(cometBounds(c), func(b rect) {
				width := b.Right - b.Left
				for i, rgb := range a.tile.render(a, b) {
					if rgb == 0 {
						continue
					}
					pixel := &history[(b.Top+int32(i)/width)*3440+b.Left+int32(i)%width]
					if pixel.last == frame {
						continue
					}
					if pixel.last != frame-1 {
						pixel.streak = 0
					}
					pixel.last = frame
					pixel.streak++
					pixel.visits++
					longest = max(longest, pixel.streak)
					most = max(most, pixel.visits)
					n++
				}
			})
		}
		if n == 0 {
			empty++
		}
		total += n
		peak = max(peak, n)
		frames++
		for _, c := range a.comets {
			bins[int(c.Y*9/a.height)][int(c.X*21/a.width)]++
		}
	}
	cells := 0
	for _, row := range bins {
		for _, samples := range row {
			if samples != 0 {
				cells++
			}
		}
	}
	t.Logf("%d frames, peak %d (%.5f%%), mean %.1f, %d blank, %d/189 cells visited", frames, peak, 100*float64(peak)/(a.width*a.height), float64(total)/float64(frames), empty, cells)
	t.Logf("Longest continuous exposure %d frames, highest cumulative exposure %d frames", longest, most)
	if empty > 0 || peak > 12384 || initial != cap(a.tile.pixels) || cells < 160 {
		t.Fatal("footprint, storage or movement regression")
	}
}

func TestSeamsAudit(t *testing.T) {
	const w, h = 3440, 1440
	a := newCometAnimatorWithSeed(w, h, 42)
	count := 0
	for _, x := range []float64{.25, w / 2, w - .25} {
		for _, y := range []float64{.25, h / 2, h - .25} {
			if x == w/2 && y == h/2 {
				continue
			}
			for i := range 16 {
				theta := float64(i) * math.Pi / 8
				for _, tail := range []float64{96, 115.2} {
					c := comet{X: x, Y: y, VelocityX: 40 * math.Cos(theta), VelocityY: 40 * math.Sin(theta), Turn: .055, Radius: 7, TailLength: tail, FadeIn: 2, FadeOut: 3, AgeSeconds: 5, LifeSeconds: 30, Color: ambientPalette[0]}
					a.comets = [4]comet{c}
					b := cometBounds(c)
					ref := map[int32]uint32{}
					loop := func(b rect, compare bool) {
						for i, v := range a.tile.render(a, b) {
							if v == 0 {
								continue
							}
							width := b.Right - b.Left
							j := ((b.Top+int32(i)/width+h)%h)*w + (b.Left+int32(i)%width+w)%w
							if compare {
								if ref[j] != v {
									t.Fatalf("mismatch %v", j)
								}
								delete(ref, j)
							} else {
								ref[j] = v
							}
						}
					}
					loop(b, false)
					a.pieces(b, func(r rect) { loop(r, true) })
					if len(ref) != 0 {
						t.Fatal("missing pixels", len(ref))
					}
					count++
				}
			}
		}
	}
	t.Log(count)
}

func TestBrighterCometSurvivesCrossing(t *testing.T) {
	a := newCometAnimatorWithSeed(3440, 1440, 42)
	bright := comet{X: 200, Y: 200, VelocityX: 40, Radius: 7, TailLength: 110, LifeSeconds: 30, AgeSeconds: 5, FadeIn: 2, FadeOut: 3, Color: ambientPalette[0]}
	dim := bright
	dim.Color = ambientPalette[2]
	dim.AgeSeconds = .2
	for _, pair := range [][cometCount]comet{{bright, dim}, {dim, bright}} {
		a.comets = pair
		got := a.tile.render(a, rect{190, 190, 211, 211})[2*21+16]
		if got != 0x004039 {
			t.Fatalf("unexpected crossing color %06x", got)
		}
	}
}
