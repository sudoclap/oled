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
		bounds := cometBounds(c, a.width, a.height)
		if rectIntersects(bounds, area) {
			edge := min(c.X, c.Y, a.width-c.X, a.height-c.Y)
			fade := c.brightness() * clamp(edge/(12*c.Radius), 0, 1)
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
	gap := 2.4 * c.Radius
	radius2 := c.Radius * c.Radius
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
			distance2 := dx*dx + dy*dy
			var light float64
			if distance2 < 4*radius2 {
				r := math.Sqrt(distance2) / c.Radius
				light = .82*clamp((1-r)*4, 0, 1) + .18*(2-r)*(2-r)/4
			} else {
				back := -dx*ux - dy*uy
				if back < gap-1 || back > c.TailLength {
					continue
				}
				side := math.Abs(dy*ux - dx*uy - curvature*back*back)
				remaining := min(1, (c.TailLength-back)/(c.TailLength-gap))
				halfWidth := .35 + .44*c.Radius*remaining
				if side >= halfWidth+.5 {
					continue
				}
				if back < gap+halfWidth {
					side = math.Hypot(side, gap+halfWidth-back)
				}
				light = .82 * remaining * clamp(halfWidth+.5-side, 0, 1) * clamp(back-gap+1, 0, 1)
			}
			v := light * fade
			rgb := uint32(float64(c.Color.R)*v+.5)<<16 | uint32(float64(c.Color.G)*v+.5)<<8 | uint32(float64(c.Color.B)*v+.5)
			i := row + x - area.Left
			pixels[i] = max(pixels[i], rgb)
		}
	}
}
