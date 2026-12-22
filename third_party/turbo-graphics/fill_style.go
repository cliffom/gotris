package graphics

import "encoding/binary"

// FillPattern selects pixels in canvas coordinates, starting at (0,0).
type FillPattern uint8

// Fill patterns repeat every eight pixels along both axes.
const (
	FillSolid        FillPattern = iota // Every pixel.
	FillHorizontal                      // Every fourth row, starting at y = 0.
	FillVertical                        // Every fourth column, starting at x = 0.
	FillHatch                           // Diagonals where x+y is divisible by four.
	FillCrossHatch                      // Both diagonals where x+y or x-y is divisible by four.
	FillCheckerboard                    // Alternating 4×4 squares, starting with ink at (0,0).
	FillCustom                          // Use the eight rows in FillStyle.
)

// FillStyle controls one fill, including its boundary. The zero value is
// solid. Gaps preserve the previous pixel, including transparency. Clipping
// and moving a shape leave the tile anchored at the canvas origin.
// Unknown patterns draw nothing.
type FillStyle struct {
	Pattern FillPattern
	// Rows is used only by FillCustom. The first byte is the top row.
	// Its high bit selects the leftmost pixel. A set bit paints opaque ink.
	Rows [8]byte
}

// Store the top row in the low byte so a tile can be passed by value.
type fillTile uint64

const solidTile fillTile = ^fillTile(0)

func (s FillStyle) tile() fillTile {
	switch s.Pattern {
	case FillSolid:
		return solidTile
	case FillHorizontal:
		return 0x000000ff000000ff
	case FillVertical:
		return 0x8888888888888888
	case FillHatch:
		return 0x4422118844221188
	case FillCrossHatch:
		return 0x5522558855225588
	case FillCheckerboard:
		return 0x0f0f0f0ff0f0f0f0
	case FillCustom:
		return fillTile(binary.LittleEndian.Uint64(s.Rows[:]))
	default:
		return 0
	}
}

// FillRectangleWithStyle paints the pixels of [Canvas.FillRectangle] selected
// by style. Opposite corners are inclusive and may be in either order.
func (c *Canvas) FillRectangleWithStyle(x0, y0, x1, y1 int, style FillStyle, ink Color) {
	c.fillBox(x0, y0, x1, y1, style.tile(), ink)
}

func (c *Canvas) fillBox(x0, y0, x1, y1 int, tile fillTile, ink Color) {
	if tile == solidTile {
		c.FillRectangle(x0, y0, x1, y1, ink)
		return
	}
	if tile == 0 {
		return
	}
	size := c.Size()
	left, right := max(0, min(x0, x1)), min(size.X-1, max(x0, x1))
	top, bottom := max(0, min(y0, y1)), min(size.Y-1, max(y0, y1))
	if left > right {
		return
	}
	for y := top; y <= bottom; y++ {
		row := byte(tile >> (8 * (y & 7)))
		if row == 0xff {
			c.FillRectangle(left, y, right, y, ink)
			continue
		}
		if row == 0 {
			continue
		}
		for x := left; x <= right; x++ {
			if row&(0x80>>(x&7)) != 0 {
				c.Pixel(x, y, ink)
			}
		}
	}
}

// Boundary samples can lie outside the canvas. Pixel clips after selection.
func (c *Canvas) fillPixel(x, y int, tile fillTile, ink Color) {
	if tile.selected(x, y) {
		c.Pixel(x, y, ink)
	}
}

func (tile fillTile) selected(x, y int) bool {
	return tile == solidTile || byte(tile>>(8*(y&7)))&(0x80>>(x&7)) != 0
}
