package graphics

import "math"

// Arc draws the curved part of a circle using the angles and limits of
// EllipticalArc. Radius zero draws a point for any nonempty sweep.
func (c *Canvas) Arc(x, y, radius, start, end int, ink Color) {
	c.EllipticalArc(x, y, radius, radius, start, end, ink)
}

// EllipticalArc draws an ellipse from start to end, including both ends.
// Degrees increase counterclockwise from the right (90 is up), following
// (x + rx*cos(angle), y - ry*sin(angle)). Equal angles draw nothing.
// Otherwise the sweep wraps at 360 and equivalent angles draw a full turn.
// Ellipse limits apply. A zero radius projects the curve onto the other
// axis. Two zero radii give a point.
func (c *Canvas) EllipticalArc(x, y, rx, ry, start, end int, ink Color) {
	c.sweep(x, y, rx, ry, start, end, solidTile, ink, false)
}

// PieSlice fills a circular Sector, including the center and both radii.
// It uses the same angles and limits as Arc.
func (c *Canvas) PieSlice(x, y, radius, start, end int, ink Color) {
	c.Sector(x, y, radius, radius, start, end, ink)
}

// Sector fills the area between an EllipticalArc and the two lines from
// its endpoints to the center, including all three edges. Equal angles
// draw nothing. A collapsed axis gives a segment reaching the center.
func (c *Canvas) Sector(x, y, rx, ry, start, end int, ink Color) {
	c.sweep(x, y, rx, ry, start, end, solidTile, ink, true)
}

// PieSliceWithStyle applies style to [Canvas.PieSlice], including the
// center, both radii and the curved edge.
func (c *Canvas) PieSliceWithStyle(x, y, radius, start, end int, style FillStyle, ink Color) {
	c.SectorWithStyle(x, y, radius, radius, start, end, style, ink)
}

// SectorWithStyle applies style to [Canvas.Sector]. Adjoining sweeps use
// the same canvas origin. Gaps leave earlier marks on shared edges intact.
func (c *Canvas) SectorWithStyle(x, y, rx, ry, start, end int, style FillStyle, ink Color) {
	c.sweep(x, y, rx, ry, start, end, style.tile(), ink, true)
}

func (c *Canvas) sweep(x, y, rx, ry, start, end int, tile fillTile, ink Color, fill bool) {
	if tile == 0 || start == end || rx < 0 || ry < 0 || !validPoint(x, y) || !validPoint(rx, ry) {
		return
	}
	// Reduce before subtracting to handle even MinInt and MaxInt.
	start = (start%360 + 360) % 360
	end = (end%360 + 360) % 360
	if start == end {
		c.ellipse(x, y, rx, ry, tile, ink, fill)
		return
	}
	if end < start {
		end += 360
	}
	// Within each quadrant both coordinates vary monotonically. Reflect
	// into the upper right so each piece runs from right to top.
	for start < end {
		q := start / 90
		stop := min(end, (q+1)*90)
		a, b := start-q*90, stop-q*90
		sx, sy := 1, -1
		if q%4 == 1 || q%4 == 2 {
			sx = -1
		}
		if q%4 >= 2 {
			sy = 1
		}
		if q%2 != 0 {
			a, b = 90-b, 90-a
		}
		c.arcQuadrant(x, y, rx, ry, sx, sy, a, b, tile, ink, fill)
		start = stop
	}
}

func arcOffset(radius, degrees int) int {
	// Avoid rounding an exact half down due to floating-point error.
	if degrees == 30 {
		return (radius + 1) / 2
	}
	return int(math.Round(float64(radius) * math.Sin(float64(degrees)*math.Pi/180)))
}

func (c *Canvas) arcQuadrant(x, y, rx, ry, sx, sy, a, b int, tile fillTile, ink Color, fill bool) {
	right, top := arcOffset(rx, 90-a), arcOffset(ry, b)
	left, bottom := arcOffset(rx, 90-b), arcOffset(ry, a)
	x0, x1 := x+sx*right, x+sx*left
	y0, y1 := y+sy*bottom, y+sy*top
	if rx == 0 || ry == 0 {
		if fill {
			c.fillBox(x, y, x0, y1, tile, ink)
		} else {
			c.FillRectangle(x0, y0, x1, y1, ink)
		}
		return
	}
	if fill {
		// A radius can end beyond MaxCoordinate even with a valid center.
		c.tileLine(x, y, x0, y0, tile, ink)
		c.tileLine(x, y, x1, y1, tile, ink)
		// From the center to the first endpoint, both sides are radii.
		// Beyond it the outer side follows the ellipse.
		for row := max(0, min(y, y1)); row <= min(c.Size().Y-1, max(y, y1)); row++ {
			h := sy * (row - y)
			lo, hi := 0, extent(h, ry, rx)
			if top > 0 {
				lo = int((int64(h)*int64(left) + int64(top) - 1) / int64(top))
			}
			if h == bottom {
				hi = right
			} else if h < bottom {
				hi = int(int64(h) * int64(right) / int64(bottom))
			}
			if lo <= hi {
				if tile == solidTile {
					c.FillRectangle(x+sx*lo, row, x+sx*hi, row, ink)
				} else {
					c.fillBox(x+sx*lo, row, x+sx*hi, row, tile, ink)
				}
			}
		}
	}
	c.fillPixel(x0, y0, tile, ink)
	c.fillPixel(x1, y1, tile, ink)
	// Sample both axes as Ellipse does, keeping only the part between
	// the endpoints. Clip before iterating, even for very large radii.
	size := c.Size()
	for row := max(0, min(y0, y1)); row <= min(size.Y-1, max(y0, y1)); row++ {
		dx := extent(row-y, ry, rx)
		if dx >= left && dx <= right && tile.selected(x+sx*dx, row) {
			c.Pixel(x+sx*dx, row, ink)
		}
	}
	for col := max(0, min(x0, x1)); col <= min(size.X-1, max(x0, x1)); col++ {
		dy := extent(col-x, rx, ry)
		if dy >= bottom && dy <= top && tile.selected(col, y+sy*dy) {
			c.Pixel(col, y+sy*dy, ink)
		}
	}
}
