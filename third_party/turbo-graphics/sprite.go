package graphics

import (
	"fmt"
	"image"
	"unicode/utf8"

	"github.com/cliffom/turbo-graphics/internal/blit"
)

// Sprite is an immutable pixel image. Its zero value is empty.
type Sprite struct {
	width, height int
	pixels        []byte // tightly packed RGBA, like a canvas from New
}

const (
	transparentCell = ' '
	pixelBytes      = blit.PixelBytes
)

// NewSprite copies rectangular artwork with one cell per rune. Spaces are
// transparent and must not appear in palette. Every other rune must map to
// an opaque color. Both dimensions must be in [1, MaxDimension]. Errors
// count rows and columns from one. For built-in artwork that must be
// valid at startup, see [MustNewSprite].
func NewSprite(rows []string, palette map[rune]Color) (*Sprite, error) {
	if _, ok := palette[transparentCell]; ok {
		return nil, fmt.Errorf("graphics: space is reserved for transparency")
	}
	if len(rows) < 1 || len(rows) > MaxDimension {
		return nil, fmt.Errorf("graphics: sprite height must be 1 to %d, got %d", MaxDimension, len(rows))
	}
	width := utf8.RuneCountInString(rows[0])
	if width < 1 || width > MaxDimension {
		return nil, fmt.Errorf("graphics: sprite row 1 width must be 1 to %d, got %d", MaxDimension, width)
	}
	for i, row := range rows[1:] {
		if n := utf8.RuneCountInString(row); n != width {
			return nil, fmt.Errorf("graphics: sprite row %d, column %d: got %d cells, want %d", i+2, min(n, width)+1, n, width)
		}
	}
	s := &Sprite{width: width, height: len(rows), pixels: make([]byte, width*len(rows)*pixelBytes)}
	offset := 0
	for y, row := range rows {
		x := 0
		for _, r := range row {
			if r != transparentCell {
				ink, ok := palette[r]
				if !ok {
					return nil, fmt.Errorf("graphics: no color for %q at row %d, column %d", r, y+1, x+1)
				}
				p := s.pixels[offset : offset+pixelBytes]
				v := ink.rgba()
				p[0], p[1], p[2], p[3] = v.R, v.G, v.B, v.A
			}
			offset += pixelBytes
			x++
		}
	}
	return s, nil
}

// MustNewSprite calls [NewSprite] and panics with the returned error if
// the artwork or palette is invalid. Use it for built-in artwork where a
// mistake is a programming error. For artwork supplied at runtime, use
// [NewSprite] so you can handle the error.
func MustNewSprite(rows []string, palette map[rune]Color) *Sprite {
	s, err := NewSprite(rows, palette)
	if err != nil {
		panic(err)
	}
	return s
}

// Sprite copies the entire canvas at its original size, including transparent
// margins and gaps. Later drawing and clearing leave the snapshot unchanged.
// Each snapshot stores four bytes per pixel. Keep it for repeated draws.
func (c *Canvas) Sprite() *Sprite {
	size := c.pixels.Rect.Max
	return &Sprite{width: size.X, height: size.Y, pixels: blit.Clone(c.pixels)}
}

// Width returns the unscaled width including transparent columns.
func (s *Sprite) Width() int { return s.width }

// Height returns the unscaled height including transparent rows.
func (s *Sprite) Height() int { return s.height }

// DrawSprite places the top left of s, including transparent margins, at
// (x,y). Each opaque cell covers a scale by scale square clipped to the
// canvas. Transparent cells leave earlier drawing intact. A nil or empty
// sprite or a nonpositive scale draws nothing.
func (c *Canvas) DrawSprite(x, y int, s *Sprite, scale int) {
	if s == nil || s.width == 0 {
		return
	}
	c.drawPixels(x, y, s.width, s.height, s.pixels, s.width*pixelBytes, scale, blit.Flip{})
}

// Flip selects the axes to mirror when drawing a sprite. Combine flags with
// | for both axes. Zero keeps the original orientation.
type Flip uint8

// Sprite reflections include transparent margins.
const (
	FlipHorizontal Flip = 1 << iota // Exchange left and right.
	FlipVertical                    // Exchange top and bottom.
	FlipNone       Flip = 0         // Keep the original orientation.
)

func (flip Flip) axes() blit.Flip {
	return blit.Flip{X: flip&FlipHorizontal != 0, Y: flip&FlipVertical != 0}
}

// DrawSpriteFlipped works like [Canvas.DrawSprite] but mirrors the artwork
// within the same destination bounds, leaving s unchanged.
func (c *Canvas) DrawSpriteFlipped(x, y int, s *Sprite, scale int, flip Flip) {
	if s == nil || s.width == 0 {
		return
	}
	c.drawPixels(x, y, s.width, s.height, s.pixels, s.width*pixelBytes, scale, flip.axes())
}

// DrawSpriteRegion draws only the rectangle src of s, without copying it.
// Min is inclusive and Max exclusive, in unscaled sprite pixels. Flips
// apply within src before scaling and clipping. The top left stays at (x,y).
// Empty or partially out-of-bounds rectangles draw nothing, as do a nil
// sprite and a nonpositive scale. Transparent pixels leave the canvas intact.
func (c *Canvas) DrawSpriteRegion(x, y int, s *Sprite, src image.Rectangle, scale int, flip Flip) {
	if s == nil || src.Empty() || !src.In(image.Rect(0, 0, s.width, s.height)) {
		return
	}
	start := (src.Min.Y*s.width + src.Min.X) * pixelBytes
	c.drawPixels(x, y, src.Dx(), src.Dy(), s.pixels[start:], s.width*pixelBytes, scale, flip.axes())
}

// DrawCanvas draws the current pixels of source with its top left at (x,y).
//
// DrawCanvas does nothing when source and destination share backing storage,
// even for disjoint sibling views. This includes root and child, shallow
// copies, nested views and overlapping views. To copy within one canvas:
//
//	snap := src.Sprite()
//	dst.DrawSprite(x, y, snap, 1)
//
// Each opaque pixel fills a clipped scale by scale square. Transparent
// pixels leave the destination unchanged. Drawing neither changes nor
// retains source. Later edits affect only future draws. A nil source or
// nonpositive scale draws nothing.
func (c *Canvas) DrawCanvas(x, y int, source *Canvas, scale int) {
	if source == nil || source.pixels == nil || source.state == c.state {
		return
	}
	size := source.pixels.Rect.Max
	c.drawPixels(x, y, size.X, size.Y, source.pixels.Pix, source.pixels.Stride, scale, blit.Flip{})
}

func (c *Canvas) drawPixels(x, y, width, height int, src []byte, srcStride, scale int, axes blit.Flip) {
	if scale <= 0 {
		return
	}
	blit.Draw(c.pixels, &c.state.dirty, x, y, width, height, src, srcStride, scale, axes)
}
