package blit

import (
	"bytes"
	"image"
)

// Pack copies the visible RGBA rows into an exact-size packed buffer.
func Pack(dst []byte, src *image.RGBA) {
	row := src.Rect.Dx() * PixelBytes
	if row == src.Stride {
		copy(dst, src.Pix)
		return
	}
	for y := range src.Rect.Dy() {
		i := y * src.Stride
		copy(dst[y*row:], src.Pix[i:i+row])
	}
}

// Clone returns an independent packed copy, including transparent pixels.
func Clone(src *image.RGBA) []byte {
	row := src.Rect.Dx() * PixelBytes
	n := row * src.Rect.Dy()
	if row == src.Stride {
		return bytes.Clone(src.Pix[:n])
	}
	dst := make([]byte, n)
	Pack(dst, src)
	return dst
}
