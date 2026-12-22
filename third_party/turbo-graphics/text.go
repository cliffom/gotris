package graphics

import (
	"image"
	"math"
	"unicode/utf8"

	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

// TextSize returns the width and height of one line in canvas pixels.
// Each rune occupies a scaled 7×13 cell, including spaces and the gap
// after the final glyph. Controls, non-ASCII runes and malformed bytes
// each count as one replacement cell. Lines can exceed [MaxDimension].
// Empty text, a nonpositive scale or a dimension that overflows int
// returns the zero point.
func TextSize(text string, scale int) image.Point {
	face := basicfont.Face7x13
	if text == "" || scale <= 0 || scale > math.MaxInt/face.Height || scale > math.MaxInt/face.Advance {
		return image.Point{}
	}
	advance := face.Advance * scale
	cells := utf8.RuneCountInString(text)
	if cells > math.MaxInt/advance {
		return image.Point{}
	}
	return image.Pt(cells*advance, face.Height*scale)
}

// TextScaled draws one line at (x, y), the top left of the first cell.
// Each ink pixel of [Canvas.Text] becomes a scale by scale square. Gaps
// leave the background untouched. Drawing clips to the canvas and does
// nothing if [TextSize] returns the zero point.
func (c *Canvas) TextScaled(x, y int, text string, scale int, ink Color) {
	line := TextSize(text, scale)
	size := c.Size()
	if line.X == 0 || x <= -line.X || y <= -line.Y || y >= size.Y {
		return
	}
	face := basicfont.Face7x13
	advance := face.Advance * scale
	for _, r := range text {
		if x >= size.X {
			return
		}
		if x <= -face.Width*scale {
			x += advance
			continue
		}
		// Request the mask at a fixed origin, even for extreme canvas
		// coordinates. Missing runes still return a replacement mask.
		_, mask, p, _, _ := face.Glyph(fixed.P(0, face.Ascent), r)
		for row := 0; row < face.Height; row++ {
			top := y + row*scale
			if top >= size.Y {
				break
			}
			if top <= -scale {
				continue
			}
			for col := 0; col < face.Width; col++ {
				left := x + col*scale
				if left >= size.X {
					break
				}
				if left <= -scale {
					continue
				}
				if _, _, _, a := mask.At(p.X+col, p.Y+row).RGBA(); a != 0 {
					c.FillRectangle(left, top, left+scale-1, top+scale-1, ink)
				}
			}
		}
		x += advance
	}
}
