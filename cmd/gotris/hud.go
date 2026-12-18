package main

import (
	"strconv"

	"github.com/cliffom/turbo-go/graphics"
)

const (
	titleStart = "GO"
	titleEnd   = "TRIS"
	gameTitle  = titleStart + titleEnd

	scoreLabel     = "SCORE"
	rowsLabel      = "ROWS"
	levelLabel     = "LEVEL"
	nextLabel      = "NEXT"
	holdLabel      = "HOLD"
	previewX       = 756
	largePreview   = 40
	smallPreview   = 24
	holdPreview    = 26
	previewSpacing = 54

	helpKey   = "H"
	helpTitle = "CONTROLS"
	muteKey   = "M"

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

var (
	nightFont     = newFont(night, gameTitle+glitchTiles)
	titleEdgeFont = newFont(0xd66556, gameTitle)
	dimHoldFont   = newFont(0x7376a4, holdLabel)
)

var clearNames = [...]string{1: "SINGLE", 2: "DOUBLE", 3: "TRIPLE", 4: "QUAD"}

var keyHints = [...]struct{ key, action string }{
	{"ENTER", "START"}, {"A", "MOVE LEFT"}, {"D", "MOVE RIGHT"},
	{"S v", "SOFT DROP"}, {"SPACE", "HARD DROP"},
	{"W ^ >", "TURN CW"}, {"Z <", "TURN CCW"},
	{"C", holdLabel}, {"P", "PAUSE"}, {muteKey, ""}, {"R", "RESET"}, {"ESC", "QUIT"},
}

func backdrop(s *graphics.Canvas, scene scenery) {
	landscape(s, scene)
	if scene == glitch {
		label(s, 139, 73, 6, gameTitle, glitchCyanFont)
		label(s, 149, 73, 6, gameTitle, glitchRedFont)
	}
	label(s, 144, 81, 6, gameTitle, nightFont)
	label(s, 144, 77, 6, gameTitle, titleEdgeFont)
	label(s, 72, 73, 6, titleStart, ivoryFont)
	label(s, 180, 73, 6, titleEnd, goldFont)
	if scene == glitch {
		corruptSky(s)
	}
	panel(s, left-10, top-10, cols*cell+20, visibleRows*cell+20)
	panel(s, 38, 166, 212, 232)
	label(s, 144, 185, 2, scoreLabel, lilacFont)
	s.Line(60, 245, 227, 245, 0x38375f)
	label(s, 98, 260, 2, rowsLabel, lilacFont)
	label(s, 190, 260, 2, levelLabel, lilacFont)
	s.Line(60, 319, 227, 319, 0x38375f)

	panel(s, 650, 36, 212, 416)
	label(s, previewX, 54, 3, nextLabel, goldFont)
	s.Line(672, 170, 839, 170, 0x38375f)
	panel(s, 650, 468, 212, 108)

	panel(s, 82, 532, 124, 44)
	label(s, 107, 547, 2, helpKey, goldFont)
	label(s, 157, 547, 2, "HELP", ivoryFont)
}

func muteAction(muted bool) string {
	if muted {
		return "UNMUTE"
	}
	return "MUTE"
}

func drawHelp(s *graphics.Canvas, muted bool) {
	panel(s, left, 100, cols*cell, 412)
	label(s, width/2, 125, 3, helpTitle, goldFont)
	s.Line(342, 162, 557, 162, 0x38375f)
	for i, hint := range keyHints {
		y := 176 + i*23
		if hint.key == muteKey {
			hint.action = muteAction(muted)
		}
		label(s, 383, y, 2, hint.key, goldFont)
		label(s, 495, y, 2, hint.action, ivoryFont)
	}
	s.Line(342, 457, 557, 457, 0x38375f)
	label(s, width/2, 474, 2, helpKey+" TO CLOSE", lilacFont)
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
func scoreField(s *graphics.Canvas, center, y, maxScale, fieldWidth int, text string, font *spriteFont) {
	scale := min(maxScale, max(1, fieldWidth/textWidth(text)))
	label(s, center, y, scale, text, font)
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
		scoreField(s, 144, 211, 3, scoreRight-scoreLeft+1, string(buf.number(g.score, 6)), ivoryFont)
	}
	if prev == nil || g.lines != prev.lines {
		s.FillRectangle(statsLeft, 278, statsRight, 310, night)
		scoreField(s, 98, 285, 3, (statsRight-statsLeft)/2, string(buf.number(g.lines, 2)), ivoryFont)
		scoreField(s, 190, 285, 3, (statsRight-statsLeft)/2, string(buf.number(g.level(), 2)), goldFont)
	}
	if prev != nil && g.clearStreak == prev.clearStreak &&
		g.backToBack == prev.backToBack && g.lastAward == prev.lastAward {
		return
	}
	s.FillRectangle(bonusLeft, 327, bonusRight, 387, night)
	scoreField(s, comboCenter, 335, 2, 2*(comboCenter-bonusLeft), string(buf.combo(g.clearStreak)), lilacFont)
	if g.backToBack {
		label(s, 198, 335, 2, backToBackOn, goldFont)
	} else {
		label(s, 198, 335, 2, backToBackOff, lilacFont)
	}
	if g.lastAward.points > 0 {
		scoreField(s, 144, 364, 2, bonusRight-bonusLeft+1, string(buf.award(g.lastAward)), goldFont)
	}
}

func drawMessage(s *graphics.Canvas, g *game) {
	switch {
	case g.help:
		drawHelp(s, g.muted)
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
	label(s, width/2, 278, 3, title, goldFont)
	label(s, width/2, 319, 2, help, ivoryFont)
}

func drawPanels(s *graphics.Canvas, g, prev *game) {
	drawScore(s, g, prev)
	if prev == nil || g.muted != prev.muted {
		panel(s, 82, 480, 124, 44)
		label(s, 107, 495, 2, muteKey, goldFont)
		label(s, 157, 495, 2, muteAction(g.muted), ivoryFont)
	}
	if prev == nil || g.holdUsed != prev.holdUsed {
		holdFont := lilacFont
		if g.holdUsed {
			holdFont = dimHoldFont
		}
		label(s, previewX, 486, 2, holdLabel, holdFont)
	}
	if prev == nil || g.held != prev.held {
		preview(s, 534, holdPreview, g.held)
	}
	for i, kind := range g.next {
		if prev != nil && kind == prev.next[i] {
			continue
		}
		if i == 0 {
			preview(s, 122, largePreview, kind)
		} else {
			preview(s, 202+(i-1)*previewSpacing, smallPreview, kind)
		}
	}
}
