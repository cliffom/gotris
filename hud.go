package main

import (
	"strconv"

	"github.com/cliffom/turbo-go/graphics"
)

const (
	titleStart = "GO"
	titleEnd   = "TRIS"
	gameTitle  = titleStart + titleEnd

	scoreLabel = "SCORE"
	rowsLabel  = "ROWS"
	levelLabel = "LEVEL"
	nextLabel  = "NEXT"
	holdLabel  = "HOLD"

	comboPrefix   = "COMBO "
	backToBackOn  = "B2B ON"
	backToBackOff = "B2B OFF"
	perfectLabel  = "PERFECT"
	spinLabel     = "T-SPIN"
	miniLabel     = "MINI T"

	readyTitle    = "PRESS ENTER"
	readyHelp     = "TO START"
	pausedTitle   = "PAUSED"
	pausedHelp    = "P TO RESUME"
	gameOverTitle = "GAME OVER"
	gameOverHelp  = "R TO RESTART"
)

var clearNames = [...]string{1: "SINGLE", 2: "DOUBLE", 3: "TRIPLE", 4: "QUAD"}

var keyHints = [...]struct{ key, action string }{
	{"< >", "MOVE"}, {"^ X", "TURN CW"}, {"Z", "TURN CCW"},
	{"v", "LOWER"}, {"SPACE", "DROP"},
	{"C", holdLabel}, {"P", "PAUSE"}, {"R", "RESET"}, {"ESC", "QUIT"},
}

func backdrop(s *graphics.Canvas) {
	landscape(s)
	panel(s, left-10, top-10, cols*cell+20, visibleRows*cell+20)
	label(s, 144, 81, 6, gameTitle, night)
	label(s, 144, 77, 6, gameTitle, 0xd66556)
	label(s, 72, 73, 6, titleStart, ivory)
	label(s, 180, 73, 6, titleEnd, gold)
	panel(s, 38, 166, 212, 232)
	label(s, 144, 185, 2, scoreLabel, lilac)
	s.Line(60, 245, 227, 245, 0x38375f)
	label(s, 98, 260, 2, rowsLabel, lilac)
	label(s, 190, 260, 2, levelLabel, lilac)
	s.Line(60, 319, 227, 319, 0x38375f)

	panel(s, 650, 36, 212, 136)
	label(s, 756, 56, 2, nextLabel, lilac)
	panel(s, 650, 188, 212, 136)
	panel(s, 650, 340, 212, 236)
	for i, hint := range keyHints {
		y := 359 + i*23
		label(s, 703, y, 2, hint.key, gold)
		label(s, 798, y, 2, hint.action, ivory)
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
	return strconv.AppendInt(append(buf[:0], comboPrefix...), int64(max(0, streak-1)), 10)
}

func (buf *scoreText) award(a award) []byte {
	name := clearNames[a.lines]
	switch {
	case a.perfect:
		name = perfectLabel
	case a.spin == fullSpin:
		name = spinLabel
	case a.spin == miniSpin:
		name = miniLabel
	}
	text := append(buf[:0], name...)
	if a.lines > 0 && (a.perfect || a.spin != noSpin) {
		text = strconv.AppendInt(append(text, ' '), int64(a.lines), 10)
	}
	return strconv.AppendInt(append(text, ' ', '+'), int64(a.points), 10)
}

// Keep long counters and awards inside the area erased on the next update.
func scoreField(s *graphics.Canvas, center, y, maxScale, fieldWidth int, text string, ink graphics.Color) {
	scale := min(maxScale, max(1, fieldWidth/textWidth(text)))
	label(s, center, y, scale, text, ink)
}

func drawScore(s *graphics.Canvas, g, prev *game) {
	const (
		scoreLeft, scoreRight = 52, 236
		statsLeft, statsRight = 48, 240
		bonusLeft, bonusRight = 46, 241
		comboCenter           = 96
	)
	var buf scoreText
	if prev == nil || g.score != prev.score {
		s.FillRectangle(scoreLeft, 206, scoreRight, 236, night)
		scoreField(s, 144, 211, 3, scoreRight-scoreLeft+1, string(buf.number(g.score, 6)), ivory)
	}
	if prev == nil || g.lines != prev.lines {
		s.FillRectangle(statsLeft, 278, statsRight, 310, night)
		scoreField(s, 98, 285, 3, (statsRight-statsLeft)/2, string(buf.number(g.lines, 2)), ivory)
		label(s, 190, 285, 3, string(buf.number(g.level(), 2)), gold)
	}
	if prev != nil && g.clearStreak == prev.clearStreak &&
		g.backToBack == prev.backToBack && g.lastAward == prev.lastAward {
		return
	}
	s.FillRectangle(bonusLeft, 327, bonusRight, 387, night)
	scoreField(s, comboCenter, 335, 2, 2*(comboCenter-bonusLeft), string(buf.combo(g.clearStreak)), lilac)
	if g.backToBack {
		label(s, 198, 335, 2, backToBackOn, gold)
	} else {
		label(s, 198, 335, 2, backToBackOff, lilac)
	}
	if g.lastAward.points > 0 {
		scoreField(s, 144, 364, 2, bonusRight-bonusLeft+1, string(buf.award(g.lastAward)), gold)
	}
}

func drawMessage(s *graphics.Canvas, g *game) {
	switch {
	case g.ready:
		message(s, readyTitle, readyHelp)
	case g.paused:
		message(s, pausedTitle, pausedHelp)
	case g.over:
		message(s, gameOverTitle, gameOverHelp)
	}
}

func message(s *graphics.Canvas, title, help string) {
	panel(s, width/2-137, 254, 274, 104)
	label(s, width/2, 278, 3, title, gold)
	label(s, width/2, 319, 2, help, ivory)
}

func drawPanels(s *graphics.Canvas, g, prev *game) {
	drawScore(s, g, prev)
	if prev == nil || g.holdUsed != prev.holdUsed {
		holdInk := lilac
		if g.holdUsed {
			holdInk = 0x7376a4
		}
		label(s, 756, 208, 2, holdLabel, holdInk)
	}
	if prev == nil || g.next != prev.next {
		preview(s, 36, g.next)
	}
	if prev == nil || g.held != prev.held {
		preview(s, 188, g.held)
	}
}
