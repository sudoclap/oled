package main

import "math"

// A small reusable top-down BGRX tile. Recompose intersecting trails together
// so an overlap never erases the first comet or adds their brightness.
type cometTile struct {
	pixels []uint32
}

func (t *cometTile) render(a *cometAnimator, area rect) []uint32 {
	n := int(area.Right-area.Left) * int(area.Bottom-area.Top)
	if n > cap(t.pixels) {
		t.pixels = make([]uint32, n)
	}
	pixels := t.pixels[:n]
	clear(pixels)
	for _, c := range a.comets {
		// Use the nearest image for this clipped tile.
		c.X += math.Round((float64(area.Left+area.Right)/2-c.X)/a.width) * a.width
		c.Y += math.Round((float64(area.Top+area.Bottom)/2-c.Y)/a.height) * a.height
		bounds := cometBounds(c)
		if rectIntersects(bounds, area) {
			fade := c.brightness()
			drawComet(pixels, area, bounds, c, fade)
		}
	}
	return pixels
}

// Project each pixel onto the travel axis. The tail follows the local
// quadratic approximation of the path behind the head.
func drawComet(pixels []uint32, area, bounds rect, c comet, fade float64) {
	if fade <= 0 {
		return
	}
	speed := math.Hypot(c.VelocityX, c.VelocityY)
	ux, uy := c.VelocityX/speed, c.VelocityY/speed
	curvature := c.Turn / (2 * speed)

	r, length := c.Radius, c.TailLength
	lanes := [3]trailLane{
		{0, segment{.27 * length, .63 * length, .78}, segment{.70 * length, length, .70}},
		{.79 * r, segment{.24 * length, .49 * length, .59}, segment{.56 * length, .69 * length, .50}},
		{-.79 * r, segment{.29 * length, .46 * length, .54}, segment{}},
	}
	// Clip each scanline to a strip around the arc's chord. This skips the
	// empty corners of diagonal tiles. Horizontal trails already have short tiles.
	slope := curvature * c.TailLength
	chordX, chordY := -ux-uy*slope, -uy+ux*slope
	halfStrip := max(2*c.Radius, c.Radius+math.Abs(slope)*c.TailLength/4) + 2
	left, right := max(bounds.Left, area.Left), min(bounds.Right, area.Right)
	for y := max(bounds.Top, area.Top); y < min(bounds.Bottom, area.Bottom); y++ {
		dy := float64(y) - c.Y
		row := (y - area.Top) * (area.Right - area.Left)
		start, end := left, right
		if math.Abs(chordY) > .1 {
			center := c.X + dy*chordX/chordY
			span := halfStrip / math.Abs(chordY)
			start = max(left, int32(math.Floor(center-span)))
			end = min(right, int32(math.Ceil(center+span))+1)
		}
		for x := start; x < end; x++ {
			dx := float64(x) - c.X
			front := dx*ux + dy*uy
			side := dy*ux - dx*uy
			var light float64
			if front >= -2*r {
				if front > 2*r || math.Abs(side) > 2*r {
					continue
				}
				// Open ring and one detached satellite. The gap faces the direction of travel.
				u, v := .60*front-.80*side, .80*front+.60*side
				distance := math.Sqrt(front*front + side*side)
				width := .88 * r * (.37 - .125*front/r)
				ring := clamp(width+.5-math.Abs(distance-1.38*r), 0, 1) * clamp(math.Abs(v)-.56*u+.5, 0, 1)
				dot := clamp(.39*r+.5-math.Hypot(u-1.52*r, v), 0, 1)
				light = max(.84*ring, dot)
			} else {
				back := -front
				f := back / c.TailLength
				offset := side - curvature*back*back
				if math.Abs(offset) > 1.16*r || f > 1.02 || f < .20 {
					continue
				}
				// Sample the closest of the three parallel trails.
				lane := 0
				if offset > .395*r {
					lane = 1
				} else if offset < -.395*r {
					lane = 2
				}
				line := lanes[lane]
				edge := clamp(.17*r+.5-math.Abs(offset-line.offset), 0, 1)
				light = edge * max(line.first.at(back), line.second.at(back)) * (1 - .63*f)
			}
			if light == 0 {
				continue
			}
			v := light * fade
			rgb := uint32(float64(c.Color.R)*v+.5)<<16 | uint32(float64(c.Color.G)*v+.5)<<8 | uint32(float64(c.Color.B)*v+.5)
			i := row + x - area.Left
			if pixels[i] == 0 || luma(rgb) > luma(pixels[i]) {
				pixels[i] = rgb
			}
		}
	}
}

type trailLane struct {
	offset        float64
	first, second segment
}
type segment struct{ start, end, gain float64 }

func (s segment) at(back float64) float64 {
	return s.gain * clamp(min(back-s.start, s.end-back)+.5, 0, 1)
}

// Compare approximate perceived brightness, never the packed RGB integer.
// Keep one original color so crossing trails cannot add brightness.
func luma(rgb uint32) uint32 {
	return 54*((rgb>>16)&255) + 183*((rgb>>8)&255) + 19*(rgb&255)
}
