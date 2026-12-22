// Package blit copies scaled, optionally reflected RGBA pixels into a canvas.
package blit

import (
	"encoding/binary"
	"image"
)

// PixelBytes is the size of a single RGBA pixel in both buffers.
const PixelBytes = 4
const alphaOffset = PixelBytes - 1
const pairBytes = 2 * PixelBytes

// In each little-endian RGBA pair, alpha occupies bytes 3 and 7.
const alphaMask = 0xff000000ff000000

// Flip mirrors the source region along either axis before clipping.
type Flip struct{ X, Y bool }

// MinWidth2x is the first width that uses the grouped 2× path.
// One full group is enough to amortize the per-draw setup.
const MinWidth2x = 4

// Draw sets *dirty on a pixel write, even when the color is unchanged.
// It never clears a pending upload. The canvas owns both dst and dirty.
// The destination starts at (0, 0). The non-overlapping source starts at the
// first pixel of the selected region, with srcStride bytes between rows.
// Both images have positive, canvas-bounded dimensions and binary alpha.
// The caller validates that scale is positive.
func Draw(dst *image.RGBA, dirty *bool, x, y, width, height int, src []byte, srcStride, scale int, flip Flip) {
	size := dst.Rect.Max
	// Two pixel pairs cover at most four pixels. Bound scale before
	// multiplying, and compare remaining space without adding to x or y.
	const maxPairScale = 4
	if scale <= maxPairScale && x >= 0 && y >= 0 &&
		x <= size.X-width*scale && y <= size.Y-height*scale {
		if scale == 2 && width >= MinWidth2x && !flip.X && !flip.Y {
			drawPixels2x(dst, dirty, x, y, width, height, src, srcStride)
			return
		}
		drawPixelsInBounds(dst, dirty, x, y, width, height, src, srcStride, scale, flip)
		return
	}
	col, left := spriteStart(x, scale, width)
	row, top := spriteStart(y, scale, height)
	if col == width || row == height || left >= size.X || top >= size.Y {
		return
	}
	// At 1× there are no partial cells. Clip a scrolling strip once
	// and draw the visible rectangle as a region of the original sheet.
	if scale == 1 {
		w, h := min(width-col, size.X-left), min(height-row, size.Y-top)
		if flip.X {
			col = width - col - w
		}
		if flip.Y {
			row = height - row - h
		}
		drawPixelsInBounds(dst, dirty, left, top, w, h, src[row*srcStride+col*PixelBytes:], srcStride, scale, flip)
		return
	}
	// Walk the visible cells in destination order. Reverse the source
	// steps after skipping clipped cells, even for extreme origins.
	step := PixelBytes
	if flip.X {
		col = width - 1 - col
		step = -step
	}
	srcStart := row * srcStride
	if flip.Y {
		srcStart = (height - 1 - row) * srcStride
		srcStride = -srcStride
	}
	for ; row < height && top < size.Y; row++ {
		bottom := spriteEnd(top, scale, size.Y)
		line := src[srcStart : srcStart+width*PixelBytes]
		srcStart += srcStride
		x0 := left
		for i := col * PixelBytes; uint(i) < uint(len(line)) && x0 < size.X; i += step {
			x1 := spriteEnd(x0, scale, size.X)
			if line[i+alphaOffset] != 0 {
				pixel := binary.LittleEndian.Uint32(line[i:])
				*dirty = true
				start := dst.PixOffset(max(0, x0), max(0, top))
				span := (x1 - max(0, x0)) * PixelBytes
				for py := max(0, top); py < bottom; py++ {
					p := dst.Pix[start : start+span]
					start += dst.Stride
					for len(p) >= PixelBytes {
						binary.LittleEndian.PutUint32(p, pixel)
						p = p[PixelBytes:]
					}
				}
			}
			x0 = x1
		}
		top = bottom
	}
}

// drawPixels2x expands four fully visible source pixels at a time.
func drawPixels2x(target *image.RGBA, dirty *bool, x, y, width, height int, src []byte, srcStride int) {
	const groupBytes = 4 * PixelBytes
	dst, stride := target.Pix, target.Stride
	// Offset the second view by one row. Matching lengths and capacities
	// let both writes share the same index and bounds check.
	next := dst[stride:len(dst):len(dst)]
	dst = dst[:len(next):len(next)]
	start := target.PixOffset(x, y)
	rowBytes := width * PixelBytes
	for rowIndex := range height {
		offset := rowIndex * srcStride
		line := src[offset : offset+rowBytes]
		i := 0
		for ; i <= len(line)-groupBytes; i += groupBytes {
			a := binary.LittleEndian.Uint64(line[i:])
			b := binary.LittleEndian.Uint64(line[i+pairBytes:])
			if (a|b)&alphaMask == 0 {
				continue
			}
			*dirty = true
			pos := start + 2*i
			// Bound both spans once for all four potential writes.
			end := pos + 2*groupBytes
			top := dst[pos:end:end]
			bottom := next[pos:end:end]
			// Write the high pixel of each pair first. The spans are disjoint.
			putPixel2x(top, bottom, pairBytes, uint32(a>>32))
			putPixel2x(top, bottom, 0, uint32(a))
			putPixel2x(top, bottom, 3*pairBytes, uint32(b>>32))
			putPixel2x(top, bottom, 2*pairBytes, uint32(b))
		}
		for ; i <= len(line)-PixelBytes; i += PixelBytes {
			if putPixel2x(dst, next, start+2*i, binary.LittleEndian.Uint32(line[i:])) {
				*dirty = true
			}
		}
		start += 2 * stride
	}
}

// putPixel2x duplicates a nontransparent RGBA pixel across both rows and
// reports whether it wrote anything.
func putPixel2x(top, bottom []byte, offset int, pixel uint32) bool {
	// Alpha is either 0 or 255, so its high bit is enough.
	const opaqueBit = 1 << 31
	if pixel&opaqueBit == 0 {
		return false
	}
	pair := pixelPair(pixel)
	binary.LittleEndian.PutUint64(top[offset:], pair)
	binary.LittleEndian.PutUint64(bottom[offset:], pair)
	return true
}

func pixelPair(pixel uint32) uint64 {
	return uint64(pixel) | uint64(pixel)<<32
}

// drawPixelsInBounds writes small, fully visible cells directly into RGBA
// rows. Explicit byte order keeps the pixel layout independent of the CPU.
func drawPixelsInBounds(target *image.RGBA, dirty *bool, x, y, width, height int, src []byte, srcStride, scale int, flip Flip) {
	dst, stride := target.Pix, target.Stride
	start := target.PixOffset(x, y)
	xScale, rowStep := scale, stride*scale
	// Read the sheet forwards and reverse the destination cell order.
	if flip.X {
		start += (width - 1) * scale * PixelBytes
		xScale = -scale
	}
	if flip.Y {
		start += (height - 1) * rowStep
		rowStep = -rowStep
	}
	rowBytes := width * PixelBytes
	// At native scale, choose the loop once per draw and use the same
	// pixel load for the alpha check and the copy.
	if scale == 1 {
		for rowIndex := range height {
			offset := rowIndex * srcStride
			line := src[offset : offset+rowBytes]

			j := skipTransparentPairs(line)
			// Copy the first opaque run in pairs when the destination
			// advances left to right. Leave mixed pairs and odd tails
			// to the pixel loop below.
			if !flip.X {
				for ; j <= len(line)-pairBytes; j += pairBytes {
					pair := binary.LittleEndian.Uint64(line[j:])
					if pair&alphaMask != alphaMask {
						break
					}
					*dirty = true
					binary.LittleEndian.PutUint64(dst[start+j:], pair)
				}
			}
			pos := start + j*xScale
			for ; j <= len(line)-PixelBytes; j, pos = j+PixelBytes, pos+xScale*PixelBytes {
				pixel := binary.LittleEndian.Uint32(line[j:])
				if pixel>>(8*alphaOffset) == 0 {
					continue
				}
				*dirty = true
				binary.LittleEndian.PutUint32(dst[pos:], pixel)
			}
			start += rowStep
		}
		return
	}
	if scale == 4 {
		drawPixels4x(target, dirty, start, xScale, rowStep, rowBytes, height, src, srcStride)
		return
	}

	for rowIndex := range height {
		offset := rowIndex * srcStride
		line := src[offset : offset+rowBytes]
		for j := 0; j <= len(line)-PixelBytes; j += PixelBytes {
			pixel := binary.LittleEndian.Uint32(line[j:])
			if pixel>>(8*alphaOffset) == 0 {
				continue
			}
			*dirty = true
			pos := start + j*xScale
			pair := pixelPair(pixel)
			if scale == 2 {
				binary.LittleEndian.PutUint64(dst[pos:], pair)
				binary.LittleEndian.PutUint64(dst[pos+stride:], pair)
				continue
			}
			putRow(dst, pos, pair, 3)
			putRow(dst, pos+stride, pair, 3)
			putRow(dst, pos+2*stride, pair, 3)
		}
		start += rowStep
	}
}

// Skip the transparent left margin two pixels at a time. The caller
// checks individual pixels in the first nonempty pair and any odd tail.
func skipTransparentPairs(line []byte) int {
	j := 0
	for j <= len(line)-pairBytes && binary.LittleEndian.Uint64(line[j:])&alphaMask == 0 {
		j += pairBytes
	}
	return j
}

// drawPixels4x addresses all four rows from the origin of each visible cell.
// Only the steps between cells change sign when the image is flipped.
func drawPixels4x(target *image.RGBA, dirty *bool, start, xScale, rowStep, rowBytes, height int, src []byte, srcStride int) {
	dst, stride := target.Pix, target.Stride
	for rowIndex := range height {
		offset := rowIndex * srcStride
		line := src[offset : offset+rowBytes]
		for j := skipTransparentPairs(line); j <= len(line)-PixelBytes; j += PixelBytes {
			pixel := binary.LittleEndian.Uint32(line[j:])
			if pixel>>(8*alphaOffset) == 0 {
				continue
			}
			*dirty = true
			pos := start + j*xScale
			pair := pixelPair(pixel)
			putRow(dst, pos, pair, 4)
			putRow(dst, pos+stride, pair, 4)
			putRow(dst, pos+2*stride, pair, 4)
			putRow(dst, pos+3*stride, pair, 4)
		}
		start += rowStep
	}
}

// Bound each row once for both stores. At 3× the pairs overlap on the
// middle pixel. At 4× they abut.
func putRow(dst []byte, pos int, pair uint64, scale int) {
	end := pos + scale*PixelBytes
	row := dst[pos:end:end]
	binary.LittleEndian.PutUint64(row, pair)
	binary.LittleEndian.PutUint64(row[scale*PixelBytes-pairBytes:], pair)
}

// Skip whole cells before the canvas. Unsigned distance also covers MinInt.
// The first remaining cell may straddle zero, so retain its signed offset.
func spriteStart(origin, scale, cells int) (int, int) {
	if origin >= 0 {
		return 0, origin
	}
	skip := -uint(origin) / uint(scale)
	return int(min(skip, uint(cells))), origin % scale
}

// A negative start can safely advance by any positive scale. For positive
// starts, bound the step before adding to avoid overflowing at MaxInt.
func spriteEnd(start, scale, limit int) int {
	if start >= 0 && scale >= limit-start {
		return limit
	}
	return min(start+scale, limit)
}
