package main

import "math"

// cometBounds includes the head, trail and padding, before splitting at display edges.
func cometBounds(c comet) rect {
	speed := math.Hypot(c.VelocityX, c.VelocityY)
	if speed <= 0 {
		return rect{}
	}
	dx := c.VelocityX / speed
	dy := c.VelocityY / speed
	// A quadratic arc deviates from its endpoint chord by at most
	// one quarter of the terminal offset. Include the full ring as well.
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
	return bounds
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

// Split an unwrapped rectangle into at most four clipped pieces.
func (a *cometAnimator) pieces(r rect, visit func(rect)) {
	w, h := int32(a.width), int32(a.height)
	var sx, sy int32
	if r.Left < 0 {
		sx = w
	} else if r.Right > w {
		sx = -w
	}
	if r.Top < 0 {
		sy = h
	} else if r.Bottom > h {
		sy = -h
	}
	emit := func(x, y int32) {
		p := clampRect(rect{r.Left + x, r.Top + y, r.Right + x, r.Bottom + y}, w, h)
		if p.Left < p.Right && p.Top < p.Bottom {
			visit(p)
		}
	}
	emit(0, 0)
	if sx != 0 {
		emit(sx, 0)
	}
	if sy != 0 {
		emit(0, sy)
	}
	if sx != 0 && sy != 0 {
		emit(sx, sy)
	}
}

// Opposite edges meet, so spawns across a seam may be close together.
func (a *cometAnimator) distance(dx, dy float64) float64 {
	dx, dy = math.Abs(dx), math.Abs(dy)
	return math.Hypot(min(dx, a.width-dx), min(dy, a.height-dy))
}

func bannerBounds(target rect, w, h, dpi int32, center bool) rect {
	margin := 28 * dpi / 96
	width, height := target.Right-target.Left, target.Bottom-target.Top
	w, h = min(w*dpi/96, width), min(h*dpi/96, height)
	x, y := target.Left+min(margin, width-w), target.Top+min(margin, height-h)
	if center {
		x = target.Left + (width-w)/2
	}
	return rect{x, y, x + w, y + h}
}
