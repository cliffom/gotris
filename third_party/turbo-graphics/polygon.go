package graphics

import (
	"image"
	"slices"
)

// Polyline joins consecutive points with Line. Fewer than two points or
// any coordinate outside ±MaxCoordinate leave the canvas unchanged.
// The points are neither modified nor retained.
func (c *Canvas) Polyline(points []image.Point, ink Color) {
	if validPath(points, 2) {
		c.path(points, solidTile, ink, false)
	}
}

// Polygon draws a closed Polyline, joining the last point to the first.
// It requires at least three entries and accepts repeated points.
func (c *Canvas) Polygon(points []image.Point, ink Color) {
	if validPath(points, 3) {
		c.path(points, solidTile, ink, true)
	}
}

func validPath(points []image.Point, minimum int) bool {
	if len(points) < minimum {
		return false
	}
	for _, p := range points {
		if !validPoint(p.X, p.Y) {
			return false
		}
	}
	return true
}

func (c *Canvas) path(points []image.Point, tile fillTile, ink Color, closed bool) {
	prev := points[0]
	for _, p := range points[1:] {
		c.tileLine(prev.X, prev.Y, p.X, p.Y, tile, ink)
		prev = p
	}
	if closed {
		c.tileLine(prev.X, prev.Y, points[0].X, points[0].Y, tile, ink)
	}
}

// FillPolygon draws the Polygon boundary and fills its interior using
// the even–odd rule. It accepts the same points as Polygon.
func (c *Canvas) FillPolygon(points []image.Point, ink Color) {
	c.fillPolygon(points, solidTile, ink)
}

// FillPolygonWithStyle selects pixels of [Canvas.FillPolygon] on both
// the boundary and the even–odd interior. It neither changes nor retains
// points. Fewer than three points or any invalid coordinate cancel the fill.
func (c *Canvas) FillPolygonWithStyle(points []image.Point, style FillStyle, ink Color) {
	c.fillPolygon(points, style.tile(), ink)
}

func (c *Canvas) fillPolygon(points []image.Point, tile fillTile, ink Color) {
	if tile == 0 || !validPath(points, 3) {
		return
	}
	c.path(points, tile, ink, true)
	top, bottom := points[0].Y, points[0].Y
	for _, p := range points[1:] {
		top = min(top, p.Y)
		bottom = max(bottom, p.Y)
	}
	var crossings []int
	for y := max(top, 0); y < min(bottom, c.Size().Y); y++ {
		crossings = crossings[:0]
		prev := points[len(points)-1]
		for _, p := range points {
			a, b := prev, p
			prev = p
			if a.Y > b.Y {
				a, b = b, a
			}
			// Count the upper end only. Horizontal edges never cross.
			if y < a.Y || y >= b.Y {
				continue
			}
			// Shift x to make division round down even left of the canvas.
			dy := int64(b.Y - a.Y)
			x := int64(a.X+MaxCoordinate)*dy + int64(y-a.Y)*int64(b.X-a.X)
			crossings = append(crossings, int(x/dy)-MaxCoordinate)
		}
		slices.Sort(crossings)
		for i := 1; i < len(crossings); i += 2 {
			left, right := crossings[i-1]+1, crossings[i]
			if left <= right {
				c.fillBox(left, y, right, y, tile, ink)
			}
		}
	}
}
