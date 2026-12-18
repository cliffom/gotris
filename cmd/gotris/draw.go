package main

import (
	"strings"
	"time"

	"github.com/cliffom/turbo-go/graphics"
)

const (
	width, height                = 900, 612
	cell                         = 28
	left, top                    = (width - cols*cell) / 2, (height - visibleRows*cell) / 2
	night         graphics.Color = 0x10132d
	ivory         graphics.Color = 0xfff3d4
	gold          graphics.Color = 0xffcf62
	lilac         graphics.Color = 0xb8baf9
)

var colors = [...]struct{ light, face, shade graphics.Color }{
	shapeT: {0xffefa1, 0xffbc45, 0xcd642c},
	shapeS: {0xa3fff3, 0x45dfcf, 0x168da3},
	shapeO: {0xffb2dc, 0xf960a2, 0xae366f},
	shapeJ: {0xe0c6ff, 0xb184fa, 0x7042b3},
	shapeI: {0xb9e9ff, 0x5eb0ff, 0x3455bf},
	shapeZ: {0xffc698, 0xff7c60, 0xcc3d4b},
	shapeL: {0xe4ffae, 0x99e86a, 0x459856},
}

// Use direct pixel writes for tiny details and FillRectangle for large areas.
func pixels(s *graphics.Canvas, x, y, w, h int, ink graphics.Color) {
	for dy := range h {
		for dx := range w {
			s.Pixel(x+dx, y+dy, ink)
		}
	}
}

func block(s *graphics.Canvas, x, y, size int, kind shape) {
	c := colors[kind]
	right, bottom := x+size, y+size
	s.FillRectangle(x+4, bottom-7, right-5, bottom-3, c.shade)
	s.FillRectangle(x+4, y+2, right-5, bottom-8, c.light)
	s.FillRectangle(x+5, y+6, right-6, bottom-8, c.face)
	for py := y + 4; py <= bottom-5; py++ {
		ink := c.light
		if py >= bottom-9 {
			ink = c.shade
		}
		s.Pixel(x+2, py, ink)
		s.Pixel(x+3, py, ink)
		s.Pixel(right-4, py, ink)
		s.Pixel(right-3, py, ink)
	}
	pixels(s, x+7, y+6, 6, 3, ivory)
}

// The artwork is fixed at build time, so a malformed sprite is a programming error.
func monochromeSprite(rows []string, ink graphics.Color) *graphics.Sprite {
	sprite, err := graphics.NewSprite(rows, map[rune]graphics.Color{'#': ink})
	if err != nil {
		panic(err)
	}
	return sprite
}

const ghostInset, ghostScale = 3, 2

var ghostSprites = func() [len(colors)]*graphics.Sprite {
	const side = (cell - 2*ghostInset) / ghostScale
	var rows [side]string
	edge := strings.Repeat("#", side)
	middle := "#" + strings.Repeat(" ", side-2) + "#"
	for i := range rows {
		rows[i] = middle
	}
	rows[0], rows[side-1] = edge, edge
	var sprites [len(colors)]*graphics.Sprite
	for _, kind := range allShapes {
		sprites[kind] = monochromeSprite(rows[:], colors[kind].shade)
	}
	return sprites
}()

// Flash together, then collapse each pair of tiles from the center out.
func flashHalfHeight(x int, elapsed time.Duration) int {
	const flash = 80 * time.Millisecond
	const shrink = 100 * time.Millisecond
	const radius = (cols - 1) / 2
	distance := radius - min(x, cols-1-x)
	delay := (clearDuration - flash - shrink) * time.Duration(distance) / radius
	progress := max(0, elapsed-flash-delay)
	const half = cell/2 - 2
	return half - int(min(progress, shrink)*half/shrink)
}

func clearTile(s *graphics.Canvas, px, py, halfHeight int) {
	mid := py + cell/2
	s.FillRectangle(px+2, mid-halfHeight, px+cell-3, mid+halfHeight-1, gold)
	s.FillRectangle(px+4, mid-halfHeight+1, px+cell-5, mid+halfHeight-2, ivory)
}

func panel(s *graphics.Canvas, x, y, w, h int) {
	for i, c := range []graphics.Color{0x0e0d28, 0x7b78bb, 0x302c5b, night} {
		d := 2 * i
		s.FillRectangle(x+d+5, y+d, x+w-d-6, y+h-d-1, c)
		s.FillRectangle(x+d, y+d+5, x+w-d-1, y+h-d-6, c)
	}
}

func preview(s *graphics.Canvas, centerY, size int, kind shape) {
	// All spawn orientations fit in four columns and two rows.
	s.FillRectangle(previewX-2*size, centerY-size, previewX+2*size-1, centerY+size-1, night)
	if kind == empty {
		return
	}
	p := kind.piece()
	y := centerY - size
	if kind == shapeI {
		y -= size / 2
	}
	for _, b := range p.blocks {
		block(s, previewX-p.size*size/2+b.x*size, y+b.y*size, size, kind)
	}
}

// Keep the ghost and the solid block separate. They can overlap at touchdown.
type tile struct {
	kind, ghost shape
	flash       int
}

func (g *game) visibleTiles() [visibleRows][cols]tile {
	var tiles [visibleRows][cols]tile
	for y, r := range g.board[hiddenRows:] {
		clearing := g.clearLeft > 0 && r.full()
		for x, kind := range r {
			if clearing {
				tiles[y][x].flash = flashHalfHeight(x, clearDuration-g.clearLeft)
			} else {
				tiles[y][x].kind = kind
			}
		}
	}
	if !g.ready && !g.over && g.clearLeft == 0 {
		ghost := g.landing()
		for i := range g.active.blocks {
			if b := ghost.position(i); b.y >= hiddenRows {
				tiles[b.y-hiddenRows][b.x].ghost = ghost.kind
			}
			if b := g.active.position(i); b.y >= hiddenRows {
				tiles[b.y-hiddenRows][b.x].kind = g.active.kind
			}
		}
	}
	return tiles
}

func grid(s *graphics.Canvas) {
	const line = 0x1b2040
	s.FillRectangle(left, top, width-left-1, height-top-1, night)
	for x := left; x < width-left; x += cell {
		s.FillRectangle(x, top, x, height-top-1, line)
	}
	for y := top; y < height-top; y += cell {
		s.FillRectangle(left, y, width-left-1, y, line)
	}
}

func draw(s *graphics.Canvas, g *game) {
	drawChanges(s, g, nil)
}

// The canvas retains pixels. A nil previous state requests a full repaint.
func drawChanges(s *graphics.Canvas, g, prev *game) {
	if prev == nil || g.scenery() != prev.scenery() {
		backdrop(s, g.scenery())
		prev = nil // The new backdrop also covered every tile and panel.
	}
	drawForeground(s, g, prev)
}

func drawForeground(s *graphics.Canvas, g, prev *game) {
	drawPanels(s, g, prev)

	// A message covers both the tiles and the grid lines underneath it.
	var old [visibleRows][cols]tile
	if prev == nil || prev.ready || prev.paused || prev.over || prev.help {
		grid(s)
	} else {
		old = prev.visibleTiles()
	}
	for y, row := range g.visibleTiles() {
		for x, t := range row {
			if t == old[y][x] {
				continue
			}
			px, py := left+x*cell, top+y*cell
			if old[y][x] != (tile{}) {
				s.FillRectangle(px+1, py+1, px+cell-1, py+cell-1, night)
			}
			if t.flash > 0 {
				clearTile(s, px, py, t.flash)
			}
			if t.ghost != empty {
				s.DrawSprite(px+ghostInset, py+ghostInset, ghostSprites[t.ghost], ghostScale)
			}
			if t.kind != empty {
				block(s, px, py, cell, t.kind)
			}
		}
	}
	drawMessage(s, g)
}
