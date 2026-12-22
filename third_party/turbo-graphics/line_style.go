package graphics

import "image"

// LinePattern selects which centers along a line receive ink.
type LinePattern uint8

// Line patterns count centers in units of the effective stroke width.
const (
	LineSolid  LinePattern = iota // Paint every center.
	LineDashed                    // Paint four widths of centers, then skip four widths.
	LineDotted                    // Paint one center every four widths.
)

// LineStyle controls one stroke. Its zero value draws a one-pixel solid line.
// Width is in canvas pixels, from 0 through MaxDimension. Zero means one.
// Invalid widths and unknown patterns draw nothing.
type LineStyle struct {
	Width   int
	Pattern LinePattern
}

func (s LineStyle) valid() bool {
	return s.Width >= 0 && s.Width <= MaxDimension && s.Pattern <= LineDotted
}

// LineWithStyle stamps squares on selected pixels of [Canvas.Line].
// Count one step per pixel on the longer axis from (x0,y0), even outside
// the canvas. The first center is selected. The last can fall in a gap.
// Apply the pattern before widening, so squares may reach into gaps.
// A point gets one square. For width w each square covers offsets
// -(w-1)/2 through w/2 on both axes, so even widths extend farther right
// and down. Centers outside the canvas can still contribute visible ink.
// Coordinates outside ±MaxCoordinate cancel the call.
func (c *Canvas) LineWithStyle(x0, y0, x1, y1 int, style LineStyle, ink Color) {
	if !style.valid() || !validPoint(x0, y0) || !validPoint(x1, y1) {
		return
	}
	c.styledLine(x0, y0, x1, y1, style, ink, 0)
}

// PolylineWithStyle joins consecutive points with [Canvas.LineWithStyle].
// The pattern starts once per call and continues through square joins and
// hidden segments. Shared vertices count once and repeats add no steps.
// Fewer than two entries, an invalid style or any coordinate outside
// ±MaxCoordinate cancel the whole path. Points are neither changed nor kept.
func (c *Canvas) PolylineWithStyle(points []image.Point, style LineStyle, ink Color) {
	if !style.valid() || !validPath(points, 2) {
		return
	}
	// Both patterns repeat after eight widths. Reduce after each leg,
	// including legs too far away to draw a single center.
	period := int64(8 * max(style.Width, 1))
	var phase int64
	a := points[0]
	for _, b := range points[1:] {
		c.styledLine(a.X, a.Y, b.X, b.Y, style, ink, phase)
		d := b.Sub(a)
		phase = (phase + int64(max(d.X, -d.X, d.Y, -d.Y))) % period
		a = b
	}
}

func (c *Canvas) styledLine(x0, y0, x1, y1 int, style LineStyle, ink Color, phase int64) {
	w := max(1, style.Width)
	if style.Pattern == LineSolid && w == 1 {
		c.line(x0, y0, x1, y1, ink)
		return
	}
	lo, hi := (w-1)/2, w/2
	if x0 == x1 && y0 == y1 {
		if style.Pattern.selected(phase, w) {
			c.FillRectangle(x0-lo, y0-lo, x0+hi, y0+hi, ink)
		}
		return
	}
	if style.Pattern == LineSolid && (x0 == x1 || y0 == y1) {
		c.FillRectangle(min(x0, x1)-lo, min(y0, y1)-lo, max(x0, x1)+hi, max(y0, y1)+hi, ink)
		return
	}

	// As in line, interpolate on the original segment with ties rounded
	// toward the larger minor coordinate. Extend the clip by the brush reach.
	size := c.Size()
	steep := max(y1-y0, y0-y1) > max(x1-x0, x0-x1)
	limit := size.X
	if steep {
		x0, y0, x1, y1 = y0, x0, y1, x1
		limit = size.Y
	}
	start := x0
	if x1 < x0 {
		x0, y0, x1, y1 = x1, y1, x0, y0
	}
	n := int64(x1 - x0)
	base := (int64(y0)+MaxCoordinate)*n + n/2
	for x := max(x0, -hi); x <= min(x1, limit-1+lo); x++ {
		k := phase + int64(max(x-start, start-x))
		if !style.Pattern.selected(k, w) {
			continue
		}
		y := int((base+int64(x-x0)*int64(y1-y0))/n) - MaxCoordinate
		if steep {
			c.FillRectangle(y-lo, x-lo, y+hi, x+hi, ink)
		} else {
			c.FillRectangle(x-lo, y-lo, x+hi, y+hi, ink)
		}
	}
}

func (p LinePattern) selected(k int64, width int) bool {
	w := int64(width)
	switch p {
	case LineDashed:
		return k%(8*w) < 4*w
	case LineDotted:
		return k%(4*w) == 0
	default:
		return true
	}
}
