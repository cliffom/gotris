// Package graphics draws on a canvas with opaque colors. The origin is the top
// left, x increases to the right and y increases downward. Draw from one
// goroutine. From main, call Show for a picture, Animate for display-paced
// animation or AnimateFixed for a fixed number of updates per second.
package graphics

import (
	"fmt"
	"image"
	"image/color"

	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"

	"github.com/cliffom/turbo-graphics/internal/blit"
)

// Color is an opaque RGB color in 0xRRGGBB order.
type Color uint32

// The 16 classic VGA colors.
const (
	Black        Color = 0x000000
	Blue         Color = 0x0000aa
	Green        Color = 0x00aa00
	Cyan         Color = 0x00aaaa
	Red          Color = 0xaa0000
	Magenta      Color = 0xaa00aa
	Brown        Color = 0xaa5500
	LightGray    Color = 0xaaaaaa
	DarkGray     Color = 0x555555
	LightBlue    Color = 0x5555ff
	LightGreen   Color = 0x55ff55
	LightCyan    Color = 0x55ffff
	LightRed     Color = 0xff5555
	LightMagenta Color = 0xff55ff
	Yellow       Color = 0xffff55
	White        Color = 0xffffff
)

// RGB combines three intensities from 0 to 255.
func RGB(r, g, b uint8) Color {
	return Color(r)<<16 | Color(g)<<8 | Color(b)
}

func (ink Color) rgba() color.RGBA {
	return color.RGBA{R: byte(ink >> 16), G: byte(ink >> 8), B: byte(ink), A: 255}
}

// MaxDimension bounds each side so a canvas uses at most 64 MiB of pixels.
const MaxDimension = 4096

// Canvas retains its pixels until they are overwritten. Create one with New.
type Canvas struct {
	pixels *image.RGBA
	state  *canvasState
	view   bool
}

// Views and shallow copies share the pixels and pending writes.
type canvasState struct {
	dirty bool
}

// New returns an opaque black canvas or an error if either dimension is outside
// [1, MaxDimension]. Valid coordinates run from (0, 0) to (width-1, height-1).
func New(width, height int) (*Canvas, error) {
	if width < 1 || height < 1 || width > MaxDimension || height > MaxDimension {
		return nil, fmt.Errorf("graphics: dimensions must be 1 to %d, got %d×%d", MaxDimension, width, height)
	}
	c := &Canvas{
		pixels: image.NewRGBA(image.Rect(0, 0, width, height)),
		state:  &canvasState{},
	}
	c.Clear(Black)
	return c, nil
}

// Size returns the canvas dimensions in pixels, or zero for an uninitialized canvas.
func (c *Canvas) Size() image.Point {
	if c == nil || c.pixels == nil || c.state == nil {
		return image.Point{}
	}
	return c.pixels.Bounds().Size()
}

// View returns a canvas that shares pixels with c. Drawing on either canvas
// changes the other immediately.
//
// DrawCanvas does nothing when source and destination share backing storage,
// even for disjoint sibling views. This includes root and child, shallow
// copies, nested views and overlapping views. To copy within one canvas:
//
//	snap := src.Sprite()
//	dst.DrawSprite(x, y, snap, 1)
//
// Bounds must be nonempty and entirely inside c, with Min inclusive and
// Max exclusive. An invalid rectangle or uninitialized canvas returns an
// error. Local (0,0) maps to bounds.Min in c. Drawing clips to the view.
// Nested bounds are local to their immediate parent. Even a small view
// keeps the backing pixels alive. Draw on one goroutine and call Show or
// Animate (including their variants) only on the original canvas.
func (c *Canvas) View(bounds image.Rectangle) (*Canvas, error) {
	if c == nil || c.pixels == nil || c.state == nil {
		return nil, fmt.Errorf("graphics: create a canvas with New before taking a view")
	}
	p := c.pixels
	if bounds.Empty() || !bounds.In(p.Rect) {
		return nil, fmt.Errorf("graphics: view %v must be nonempty and inside %v", bounds, p.Rect)
	}
	start := p.PixOffset(bounds.Min.X, bounds.Min.Y)
	end := p.PixOffset(bounds.Max.X, bounds.Max.Y-1)
	local := &image.RGBA{Pix: p.Pix[start:end:end], Stride: p.Stride, Rect: bounds.Sub(bounds.Min)}
	return &Canvas{pixels: local, state: c.state, view: true}, nil
}

// Clear replaces every pixel with opaque ink, even for Black.
func (c *Canvas) Clear(ink Color) {
	size := c.pixels.Bounds().Max
	c.FillRectangle(0, 0, size.X-1, size.Y-1, ink)
}

// ClearTransparent makes every pixel transparent. Draw on the cleared
// canvas and use DrawCanvas or Sprite to preserve gaps. Transparent
// pixels appear black in Show and Animate.
func (c *Canvas) ClearTransparent() {
	c.state.dirty = true
	p := c.pixels
	row := p.Rect.Dx() * pixelBytes
	if row == p.Stride {
		clear(p.Pix[:row*p.Rect.Dy()])
		return
	}
	for y := range p.Rect.Dy() {
		i := y * p.Stride
		clear(p.Pix[i : i+row])
	}
}

// Pixel sets one pixel. Writes outside the canvas are ignored.
func (c *Canvas) Pixel(x, y int, ink Color) {
	p := c.pixels
	if !image.Pt(x, y).In(p.Rect) {
		return
	}
	// Check clipping once for both the dirty flag and the RGBA write.
	c.state.dirty = true
	i := p.PixOffset(x, y)
	dst := p.Pix[i : i+4 : i+4]
	v := ink.rgba()
	dst[0], dst[1], dst[2], dst[3] = v.R, v.G, v.B, v.A
}

// GetPixel returns the RGB color at (x, y). Transparent pixels and
// coordinates outside the canvas both return Black.
func (c *Canvas) GetPixel(x, y int) Color {
	p := c.pixels.RGBAAt(x, y)
	return RGB(p.R, p.G, p.B)
}

// ReadPixels copies the entire canvas into dst as tightly packed RGBA bytes,
// left to right and top to bottom. Alpha is 0 for transparent pixels and 255
// for opaque pixels, including black. The copy is independent of later drawing.
// ReadPixels panics before copying unless len(dst) is exactly 4*width*height.
func (c *Canvas) ReadPixels(dst []byte) {
	size := c.pixels.Rect.Size()
	want := size.X * size.Y * pixelBytes
	if len(dst) != want {
		panic(fmt.Sprintf("graphics: ReadPixels got %d bytes, want %d", len(dst), want))
	}
	blit.Pack(dst, c.pixels)
}

// FloodFill replaces pixels connected to the seed by horizontal and
// vertical steps of the same color. Transparent pixels form a separate
// region from opaque black. An off-canvas seed has no effect.
func (c *Canvas) FloodFill(x, y int, ink Color) {
	bounds := c.pixels.Bounds()
	seed := image.Pt(x, y)
	from, to := c.pixels.RGBAAt(x, y), ink.rgba()
	if !seed.In(bounds) || from == to {
		return
	}
	c.state.dirty = true
	// Mark on enqueue so each pixel is queued at most once. Check bounds
	// because RGBAAt also returns transparent black outside the canvas.
	c.pixels.SetRGBA(x, y, to)
	front := []image.Point{seed}
	var next []image.Point
	for len(front) > 0 {
		for _, p := range front {
			for _, q := range [...]image.Point{{p.X - 1, p.Y}, {p.X + 1, p.Y}, {p.X, p.Y - 1}, {p.X, p.Y + 1}} {
				if q.In(bounds) && c.pixels.RGBAAt(q.X, q.Y) == from {
					c.pixels.SetRGBA(q.X, q.Y, to)
					next = append(next, q)
				}
			}
		}
		front, next = next, front[:0]
	}
}

// Text draws one line of 7×13 cells with the top left at (x,y). Non-printable
// and non-ASCII runes use a replacement glyph. The background is untouched.
// Face7x13 is Go's basicfont adaptation of the public domain X11 misc-fixed font.
func (c *Canvas) Text(x, y int, text string, ink Color) {
	face := basicfont.Face7x13
	size := c.pixels.Bounds().Max
	if y <= -face.Height || y >= size.Y {
		return
	}
	d := font.Drawer{Dst: c.pixels, Src: image.NewUniform(ink.rgba()), Face: face}
	for _, r := range text {
		if x >= size.X {
			return
		}
		// Only convert visible glyph positions to fixed-point coordinates.
		if x > -face.Width {
			d.Dot = fixed.P(x, y+face.Ascent)
			c.state.dirty = true
			d.DrawString(string(r))
		}
		x += face.Advance
	}
}
