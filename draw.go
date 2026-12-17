package main

import (
	"fmt"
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

func block(s *graphics.Canvas, x, y, size, color int) {
	c := colors[color]
	right, bottom := x+size, y+size
	s.FillRectangle(x+2, y+4, right-3, bottom-5, c.shade)
	s.FillRectangle(x+4, y+2, right-5, bottom-3, c.shade)
	s.FillRectangle(x+2, y+4, right-3, bottom-10, c.light)
	s.FillRectangle(x+4, y+2, right-5, bottom-8, c.light)
	s.FillRectangle(x+5, y+6, right-6, bottom-8, c.face)
	s.FillRectangle(x+7, y+6, x+12, y+8, ivory)
}

// Flash together, then collapse each pair of tiles from the center out.
func clearTile(s *graphics.Canvas, x, y int, elapsed time.Duration) {
	const flash = 80 * time.Millisecond
	const shrink = 100 * time.Millisecond
	const radius = (cols - 1) / 2
	distance := radius - min(x, cols-1-x)
	delay := (clearDuration - flash - shrink) * time.Duration(distance) / radius
	progress := max(0, elapsed-flash-delay)
	if progress >= shrink {
		return
	}
	px, py := left+x*cell, top+y*cell
	inset := int(progress * (cell/2 - 2) / shrink)
	s.FillRectangle(px+2, py+2+inset, px+cell-3, py+cell-3-inset, gold)
	s.FillRectangle(px+4, py+3+inset, px+cell-5, py+cell-4-inset, ivory)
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

func drawScore(s *graphics.Canvas, g *game) {
	s.FillRectangle(52, 206, 236, 236, night)
	label(s, 144, 211, 3, fmt.Sprintf("%06d", g.score), ivory)
	s.FillRectangle(48, 278, 240, 310, night)
	label(s, 98, 285, 3, fmt.Sprintf("%02d", g.lines), ivory)
	label(s, 190, 285, 3, fmt.Sprintf("%02d", g.level()), gold)

	s.FillRectangle(46, 327, 241, 387, night)
	label(s, 96, 335, 2, fmt.Sprintf("COMBO %d", max(0, g.clearStreak-1)), lilac)
	if g.backToBack {
		label(s, 198, 335, 2, "B2B ON", gold)
	} else {
		label(s, 198, 335, 2, "B2B OFF", lilac)
	}
	a := g.lastAward
	if a.points > 0 {
		name := [...]string{"", "SINGLE", "DOUBLE", "TRIPLE", "QUAD"}[a.lines]
		switch {
		case a.perfect:
			name = "PERFECT"
		case a.spin == fullSpin:
			name = "T-SPIN"
		case a.spin == miniSpin:
			name = "MINI T"
		}
		if a.lines > 0 && (a.perfect || a.spin != noSpin) {
			name += fmt.Sprintf(" %d", a.lines)
		}
		label(s, 144, 364, 2, fmt.Sprintf("%s +%d", name, a.points), gold)
	}
}

func draw(s *graphics.Canvas, g *game) {
	drawScore(s, g)
	holdInk := lilac
	if g.holdUsed {
		holdInk = 0x7376a4
	}
	label(s, 756, 208, 2, "HOLD", holdInk)
	preview(s, 36, g.next)
	preview(s, 188, g.held)

	s.FillRectangle(left, top, width-left-1, height-top-1, 0x1b2040)
	for y, r := range g.board[hiddenRows:] {
		clearing := g.clearLeft > 0 && r.full()
		for x, color := range r {
			px, py := left+x*cell, top+y*cell
			s.FillRectangle(px+1, py+1, px+cell-1, py+cell-1, night)
			if clearing {
				clearTile(s, x, y, clearDuration-g.clearLeft)
			} else if color != 0 {
				block(s, px, py, cell, color)
			}
		}
	}
	if g.ready {
		message(s, "PRESS ENTER", "TO START")
		return
	}
	if !g.over && g.clearLeft == 0 {
		ghost := g.landing()
		for i := range ghost.blocks {
			b := ghost.position(i)
			if b.y < hiddenRows {
				continue
			}
			x, y := left+b.x*cell, top+(b.y-hiddenRows)*cell
			s.Rectangle(x+3, y+3, x+cell-4, y+cell-4, colors[ghost.color].shade)
			s.Rectangle(x+4, y+4, x+cell-5, y+cell-5, colors[ghost.color].shade)
		}
		for i := range g.active.blocks {
			b := g.active.position(i)
			if b.y >= hiddenRows {
				block(s, left+b.x*cell, top+(b.y-hiddenRows)*cell, cell, g.active.color)
			}
		}
	}
	switch {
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
