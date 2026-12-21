package main

import (
	"image"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
)

const (
	width, height           = 900, 612
	cell                    = 28
	left, top               = (width - cols*cell) / 2, (height - visibleRows*cell) / 2
	frameInset              = 10
	titleLeft, titleTop     = 34, 73
	titleWidth, titleHeight = 220, 50

	night graphics.Color = 0x10132d
	ivory graphics.Color = 0xfff3d4
	gold  graphics.Color = 0xffcf62
	lilac graphics.Color = 0xb8baf9
)

// Each view shares the screen's pixels for the lifetime of the renderer.
// Only the root screen is presented to the window.
type renderer struct {
	screen      *graphics.Canvas
	title       *graphics.Canvas
	frame       *graphics.Canvas
	field       *graphics.Canvas
	score       *graphics.Canvas
	helpOverlay *graphics.Canvas
	prompt      *graphics.Canvas
	nextPanel   *graphics.Canvas
	holdPanel   *graphics.Canvas
	nextSlots   [previewCount]*graphics.Canvas
	holdSlot    *graphics.Canvas
	muteButton  *graphics.Canvas
	helpButton  *graphics.Canvas
}

func newRenderer(screen *graphics.Canvas) *renderer {
	// All bounds come from the fixed layout. An invalid view is a programming error.
	view := func(parent *graphics.Canvas, x, y, w, h int) *graphics.Canvas {
		v, err := parent.View(image.Rect(x, y, x+w, y+h))
		if err != nil {
			panic(err)
		}
		return v
	}
	button := func(y int) *graphics.Canvas {
		return view(screen, 82, y, 124, 44)
	}
	frame := view(screen, left-frameInset, top-frameInset, cols*cell+2*frameInset, visibleRows*cell+2*frameInset)
	field := view(frame, frameInset, frameInset, cols*cell, visibleRows*cell)
	// Both overlays are centered in playfield coordinates.
	overlay := func(w, h int) *graphics.Canvas {
		size := field.Size()
		return view(field, (size.X-w)/2, (size.Y-h)/2, w, h)
	}
	r := &renderer{
		screen:      screen,
		title:       view(screen, titleLeft, titleTop, titleWidth, titleHeight),
		frame:       frame,
		field:       field,
		score:       view(screen, 38, 166, 212, 232),
		helpOverlay: overlay(field.Size().X, 412),
		prompt:      overlay(274, 104),
		nextPanel:   view(screen, 650, 36, 212, 416),
		holdPanel:   view(screen, 650, 468, 212, 108),
		muteButton:  button(480),
		helpButton:  button(532),
	}
	// Center each four-column, two-row slot within its preview panel.
	slot := func(parent *graphics.Canvas, centerY, size int) *graphics.Canvas {
		return view(parent, parent.Size().X/2-2*size, centerY-size, 4*size, 2*size)
	}
	r.holdSlot = slot(r.holdPanel, 66, holdPreview)
	r.nextSlots[0] = slot(r.nextPanel, 86, largePreview)
	for i := 1; i < len(r.nextSlots); i++ {
		r.nextSlots[i] = slot(r.nextPanel, 166+(i-1)*previewSpacing, smallPreview)
	}
	return r
}

var colors = [...]struct{ light, face, shade graphics.Color }{
	shapeT: {0xffefa1, 0xffbc45, 0xcd642c},
	shapeS: {0xa3fff3, 0x45dfcf, 0x168da3},
	shapeO: {0xffb2dc, 0xf960a2, 0xae366f},
	shapeJ: {0xe0c6ff, 0xb184fa, 0x7042b3},
	shapeI: {0xb9e9ff, 0x5eb0ff, 0x3455bf},
	shapeZ: {0xffc698, 0xff7c60, 0xcc3d4b},
	shapeL: {0xe4ffae, 0x99e86a, 0x459856},
}

func block(s *graphics.Canvas, x, y, size int, kind shape) {
	c := colors[kind]
	right, bottom := x+size, y+size
	// The wide bands form the side edges. The center extends two pixels
	// above and below them, leaving the corners open.
	s.FillRectangle(x+2, y+4, right-3, bottom-10, c.light)
	s.FillRectangle(x+2, bottom-9, right-3, bottom-5, c.shade)
	s.FillRectangle(x+4, bottom-4, right-5, bottom-3, c.shade)
	s.FillRectangle(x+4, y+2, right-5, bottom-8, c.light)
	s.FillRectangle(x+5, y+6, right-6, bottom-8, c.face)
	s.FillRectangle(x+7, y+6, x+12, y+8, ivory)
}

// Sprite dimensions are fixed by the artwork. Invalid sizes are programming errors.
func newSpriteCanvas(w, h int) *graphics.Canvas {
	canvas, err := graphics.New(w, h)
	if err != nil {
		panic(err)
	}
	return canvas
}

const ghostInset = 3

var ghostSprite = newDashedGhost()

func newDashedGhost() *graphics.Sprite {
	const side = cell - 2*ghostInset
	canvas := newSpriteCanvas(side, side)
	canvas.ClearTransparent()
	style := graphics.LineStyle{Pattern: graphics.LineDashed}
	// Pair one-pixel strokes to keep three short dashes on each side.
	for _, edge := range []int{0, 1, side - 2, side - 1} {
		canvas.LineWithStyle(1, edge, side-2, edge, style, ivory)
		canvas.LineWithStyle(edge, 1, edge, side-2, style, ivory)
	}
	return canvas.Sprite()
}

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

const panelCorner = 5

var panelColors = [...]graphics.Color{0x0e0d28, 0x7b78bb, 0x302c5b, night}

func panel(s *graphics.Canvas) {
	size := s.Size()
	for i, c := range panelColors {
		d := 2 * i
		right, bottom := size.X-1-d, size.Y-1-d
		s.FillRectangle(d+panelCorner, d, right-panelCorner, bottom, c)
		s.FillRectangle(d, d+panelCorner, right, bottom-panelCorner, c)
	}
}

// Keep the same stepped corners as panel, but stop each strip at the
// playfield edge. Only drawField clears the interior for a full repaint.
func drawFrame(s *graphics.Canvas) {
	size := s.Size()
	for i, c := range panelColors {
		d := 2 * i
		right, bottom := size.X-1-d, size.Y-1-d
		s.FillRectangle(d+panelCorner, d, right-panelCorner, frameInset-1, c)
		s.FillRectangle(d+panelCorner, size.Y-frameInset, right-panelCorner, bottom, c)
		s.FillRectangle(d, d+panelCorner, frameInset-1, bottom-panelCorner, c)
		s.FillRectangle(size.X-frameInset, d+panelCorner, right, bottom-panelCorner, c)
	}
}

func preview(s *graphics.Canvas, kind shape) {
	s.Clear(night)
	if kind == empty {
		return
	}
	p := kind.piece()
	slot := s.Size()
	size := slot.Y / 2
	x, y := (slot.X-p.size*size)/2, 0
	if kind == shapeI {
		y = -size / 2 // The I occupies only the second row.
	}
	for _, b := range p.blocks {
		block(s, x+b.x*size, y+b.y*size, size, kind)
	}
}

// Keep the ghost and the solid block separate. They can overlap at touchdown.
type tile struct {
	kind  shape
	ghost bool
	flash int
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
				tiles[b.y-hiddenRows][b.x].ghost = true
			}
			if b := g.active.position(i); b.y >= hiddenRows {
				tiles[b.y-hiddenRows][b.x].kind = g.active.kind
			}
		}
	}
	return tiles
}

func (r *renderer) draw(g *game) {
	r.drawChanges(g, nil)
}

// The canvas retains pixels. A nil previous state requests a full repaint.
func (r *renderer) drawChanges(g, prev *game) {
	if prev == nil || g.scenery() != prev.scenery() {
		r.backdrop(g.scenery())
		prev = nil // The new backdrop also covered every tile and panel.
	}
	r.drawForeground(g, prev)
}

func (r *renderer) drawForeground(g, prev *game) {
	r.drawPanels(g, prev)
	if muteOnly(g, prev) {
		// drawPanels updated the button. Only Help also shows the action.
		if g.help {
			redrawMuteHint(r.helpOverlay, g.muted)
		}
		return
	}
	drawField(r.field, g, prev)
	r.drawOverlay(g)
}

// A draw can cover several ticks. Keep the normal repaint path if any
// other state changed, or if the backdrop invalidated the previous frame.
func muteOnly(g, prev *game) bool {
	if prev == nil || g.muted == prev.muted {
		return false
	}
	before := *prev
	before.muted = g.muted
	return before == *g
}

func drawField(s *graphics.Canvas, g, prev *game) {
	// Clear the whole playfield on a full repaint or after a message.
	var old [visibleRows][cols]tile
	if prev == nil || prev.ready || prev.paused || prev.over || prev.help {
		s.Clear(night)
	} else {
		old = prev.visibleTiles()
	}
	for y, row := range g.visibleTiles() {
		for x, t := range row {
			if t == old[y][x] {
				continue
			}
			px, py := x*cell, y*cell
			if old[y][x] != (tile{}) {
				s.FillRectangle(px, py, px+cell-1, py+cell-1, night)
			}
			if t.flash > 0 {
				clearTile(s, px, py, t.flash)
			}
			if t.ghost {
				s.DrawSprite(px+ghostInset, py+ghostInset, ghostSprite, 1)
			}
			if t.kind != empty {
				block(s, px, py, cell, t.kind)
			}
		}
	}
}
