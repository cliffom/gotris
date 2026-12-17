package main

import (
	"strconv"
	"time"

	"github.com/cliffom/turbo-go/graphics"
)

const (
	width, height                = 900, 612
	cell                         = 28
	previewCell                  = 36
	left, top                    = (width - cols*cell) / 2, (height - visibleRows*cell) / 2
	night         graphics.Color = 0x10132d
	ivory         graphics.Color = 0xfff3d4
	gold          graphics.Color = 0xffcf62
	lilac         graphics.Color = 0xb8baf9
)

var colors = [...]struct{ light, face, shade graphics.Color }{
	{},
	{0xffefa1, 0xffbc45, 0xcd642c},
	{0xa3fff3, 0x45dfcf, 0x168da3},
	{0xffb2dc, 0xf960a2, 0xae366f},
	{0xe0c6ff, 0xb184fa, 0x7042b3},
	{0xb9e9ff, 0x5eb0ff, 0x3455bf},
	{0xffc698, 0xff7c60, 0xcc3d4b},
	{0xe4ffae, 0x99e86a, 0x459856},
}

// Pixel avoids the uniform image that Turbo allocates for each FillRectangle.
// Use it for tiny details and keep the faster bulk fill for large areas.
func pixels(s *graphics.Canvas, x, y, w, h int, ink graphics.Color) {
	for dy := range h {
		for dx := range w {
			s.Pixel(x+dx, y+dy, ink)
		}
	}
}

func block(s *graphics.Canvas, x, y, size, color int) {
	c := colors[color]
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

func outline(s *graphics.Canvas, x, y int, ink graphics.Color) {
	pixels(s, x+3, y+3, cell-6, 2, ink)
	pixels(s, x+3, y+cell-5, cell-6, 2, ink)
	pixels(s, x+3, y+5, 2, cell-10, ink)
	pixels(s, x+cell-5, y+5, 2, cell-10, ink)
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

func panel(s *graphics.Canvas, x, y, w, h int) {
	for i, c := range []graphics.Color{0x0e0d28, 0x7b78bb, 0x302c5b, night} {
		d := 2 * i
		s.FillRectangle(x+d+5, y+d, x+w-d-6, y+h-d-1, c)
		s.FillRectangle(x+d, y+d+5, x+w-d-1, y+h-d-6, c)
	}
}

func backdrop(s *graphics.Canvas) {
	landscape(s)
	panel(s, left-10, top-10, cols*cell+20, visibleRows*cell+20)
	label(s, 144, 81, 6, "GOTRIS", night)
	label(s, 144, 77, 6, "GOTRIS", 0xd66556)
	label(s, 72, 73, 6, "GO", ivory)
	label(s, 180, 73, 6, "TRIS", gold)
	panel(s, 38, 166, 212, 232)
	label(s, 144, 185, 2, "SCORE", lilac)
	s.Line(60, 245, 227, 245, 0x38375f)
	label(s, 98, 260, 2, "ROWS", lilac)
	label(s, 190, 260, 2, "LEVEL", lilac)
	s.Line(60, 319, 227, 319, 0x38375f)

	panel(s, 650, 36, 212, 136)
	label(s, 756, 56, 2, "NEXT", lilac)
	panel(s, 650, 188, 212, 136)
	panel(s, 650, 340, 212, 236)
	keys := [][2]string{
		{"< >", "MOVE"}, {"^ X", "TURN CW"}, {"Z", "TURN CCW"},
		{"v", "LOWER"}, {"SPACE", "DROP"},
		{"C", "HOLD"}, {"P", "PAUSE"}, {"R", "RESET"}, {"ESC", "QUIT"},
	}
	for i, key := range keys {
		y := 359 + i*23
		label(s, 703, y, 2, key[0], gold)
		label(s, 798, y, 2, key[1], ivory)
	}
}

func preview(s *graphics.Canvas, y int, p piece) {
	s.FillRectangle(660, y+40, 850, y+124, night)
	if p.color == 0 {
		return
	}
	y += 48
	if p.size == 4 {
		y -= previewCell / 2
	}
	for _, b := range p.blocks {
		block(s, 756-p.size*previewCell/2+b.x*previewCell, y+b.y*previewCell, previewCell, p.color)
	}
}

// One label at a time, with room for "PERFECT 4 +" and a 64-bit score.
// The renderer consumes the text before the next call reuses the buffer.
type scoreText [32]byte

func (buf *scoreText) number(value, width int) []byte {
	digits := strconv.AppendInt(buf[:0], int64(value), 10)
	pad := width - len(digits)
	if pad <= 0 {
		return digits
	}
	start := 0
	if value < 0 {
		start = 1 // Keep the sign ahead of the padding.
	}
	copy(buf[start+pad:], digits[start:])
	for i := range pad {
		buf[start+i] = '0'
	}
	return buf[:width]
}

func (buf *scoreText) combo(streak int) []byte {
	return strconv.AppendInt(append(buf[:0], "COMBO "...), int64(max(0, streak-1)), 10)
}

func (buf *scoreText) award(a award) []byte {
	name := [...]string{"", "SINGLE", "DOUBLE", "TRIPLE", "QUAD"}[a.lines]
	switch {
	case a.perfect:
		name = "PERFECT"
	case a.spin == fullSpin:
		name = "T-SPIN"
	case a.spin == miniSpin:
		name = "MINI T"
	}
	text := append(buf[:0], name...)
	if a.lines > 0 && (a.perfect || a.spin != noSpin) {
		text = strconv.AppendInt(append(text, ' '), int64(a.lines), 10)
	}
	return strconv.AppendInt(append(text, ' ', '+'), int64(a.points), 10)
}

func drawScore(s *graphics.Canvas, g, prev *game) {
	var buf scoreText
	if prev == nil || g.score != prev.score {
		s.FillRectangle(52, 206, 236, 236, night)
		label(s, 144, 211, 3, string(buf.number(g.score, 6)), ivory)
	}
	if prev == nil || g.lines != prev.lines {
		s.FillRectangle(48, 278, 240, 310, night)
		label(s, 98, 285, 3, string(buf.number(g.lines, 2)), ivory)
		label(s, 190, 285, 3, string(buf.number(g.level(), 2)), gold)
	}
	if prev != nil && g.clearStreak == prev.clearStreak &&
		g.backToBack == prev.backToBack && g.lastAward == prev.lastAward {
		return
	}
	s.FillRectangle(46, 327, 241, 387, night)
	label(s, 96, 335, 2, string(buf.combo(g.clearStreak)), lilac)
	if g.backToBack {
		label(s, 198, 335, 2, "B2B ON", gold)
	} else {
		label(s, 198, 335, 2, "B2B OFF", lilac)
	}
	if g.lastAward.points > 0 {
		label(s, 144, 364, 2, string(buf.award(g.lastAward)), gold)
	}
}

// Keep the ghost and the solid block separate. They can overlap at touchdown.
type tile struct {
	color, ghost, flash int
}

func (g *game) visibleTiles() [visibleRows][cols]tile {
	var tiles [visibleRows][cols]tile
	for y, r := range g.board[hiddenRows:] {
		clearing := g.clearLeft > 0 && r.full()
		for x, color := range r {
			if clearing {
				tiles[y][x].flash = flashHalfHeight(x, clearDuration-g.clearLeft)
			} else {
				tiles[y][x].color = color
			}
		}
	}
	if !g.ready && !g.over && g.clearLeft == 0 {
		ghost := g.landing()
		for i := range g.active.blocks {
			if b := ghost.position(i); b.y >= hiddenRows {
				tiles[b.y-hiddenRows][b.x].ghost = ghost.color
			}
			if b := g.active.position(i); b.y >= hiddenRows {
				tiles[b.y-hiddenRows][b.x].color = g.active.color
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
	drawScore(s, g, prev)
	if prev == nil || g.holdUsed != prev.holdUsed {
		holdInk := lilac
		if g.holdUsed {
			holdInk = 0x7376a4
		}
		label(s, 756, 208, 2, "HOLD", holdInk)
	}
	if prev == nil || g.next != prev.next {
		preview(s, 36, g.next)
	}
	if prev == nil || g.held != prev.held {
		preview(s, 188, g.held)
	}

	// A message covers both the tiles and the grid lines underneath it.
	var old [visibleRows][cols]tile
	if prev == nil || prev.ready || prev.paused || prev.over {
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
			if t.ghost != 0 {
				outline(s, px, py, colors[t.ghost].shade)
			}
			if t.color != 0 {
				block(s, px, py, cell, t.color)
			}
		}
	}
	switch {
	case g.ready:
		message(s, "PRESS ENTER", "TO START")
	case g.paused:
		message(s, "PAUSED", "P TO RESUME")
	case g.over:
		message(s, "GAME OVER", "R TO RESTART")
	}
}

func message(s *graphics.Canvas, title, help string) {
	panel(s, width/2-137, 254, 274, 104)
	label(s, width/2, 278, 3, title, gold)
	label(s, width/2, 319, 2, help, ivory)
}
