package main

import (
	"strconv"

	graphics "github.com/cliffom/turbo-graphics"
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

	// Column centers shared by the score headings and their values.
	scoreCenter = 106
	rowsCenter  = 60
	levelCenter = 152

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
	nightFont     = newFont(night, gameTitle)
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

func (r *renderer) backdrop(scene scenery) {
	s := r.screen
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
	drawScoreFrame(r.score)

	panel(s, 650, 36, 212, 416)
	label(s, previewX, 54, 3, nextLabel, goldFont)
	s.Line(672, 170, 839, 170, 0x38375f)
	panel(s, 650, 468, 212, 108)

	panel(s, 82, 532, 124, 44)
	label(s, 107, 547, 2, helpKey, goldFont)
	label(s, 157, 547, 2, "HELP", ivoryFont)
}

func drawScoreFrame(s *graphics.Canvas) {
	size := s.Size()
	panel(s, 0, 0, size.X, size.Y)
	label(s, scoreCenter, 19, 2, scoreLabel, lilacFont)
	s.Line(22, 79, size.X-23, 79, 0x38375f)
	label(s, rowsCenter, 94, 2, rowsLabel, lilacFont)
	label(s, levelCenter, 94, 2, levelLabel, lilacFont)
	s.Line(22, 153, size.X-23, 153, 0x38375f)
}

func muteAction(muted bool) string {
	if muted {
		return "UNMUTE"
	}
	return "MUTE"
}

func drawHelp(s *graphics.Canvas, muted bool) {
	size := s.Size()
	panel(s, 0, 0, size.X, size.Y)
	label(s, size.X/2, 25, 3, helpTitle, goldFont)
	s.Line(32, 62, size.X-33, 62, 0x38375f)
	for i, hint := range keyHints {
		y := 76 + i*23
		if hint.key == muteKey {
			hint.action = muteAction(muted)
		}
		label(s, 73, y, 2, hint.key, goldFont)
		label(s, 185, y, 2, hint.action, ivoryFont)
	}
	s.Line(32, 357, size.X-33, 357, 0x38375f)
	label(s, size.X/2, 374, 2, helpKey+" TO CLOSE", lilacFont)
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
		scoreLeft, scoreRight = 14, 198
		statsLeft, statsRight = 10, 202
		bonusLeft, bonusRight = 8, 203
		comboCenter           = 58
	)
	var buf scoreText
	if prev == nil || g.score != prev.score {
		s.FillRectangle(scoreLeft, 40, scoreRight, 70, night)
		scoreField(s, scoreCenter, 45, 3, scoreRight-scoreLeft+1, string(buf.number(g.score, 6)), ivoryFont)
	}
	if prev == nil || g.lines != prev.lines {
		s.FillRectangle(statsLeft, 112, statsRight, 144, night)
		scoreField(s, rowsCenter, 119, 3, (statsRight-statsLeft)/2, string(buf.number(g.lines, 2)), ivoryFont)
		scoreField(s, levelCenter, 119, 3, (statsRight-statsLeft)/2, string(buf.number(g.level(), 2)), goldFont)
	}
	if prev != nil && g.clearStreak == prev.clearStreak &&
		g.backToBack == prev.backToBack && g.lastAward == prev.lastAward {
		return
	}
	s.FillRectangle(bonusLeft, 161, bonusRight, 221, night)
	scoreField(s, comboCenter, 169, 2, 2*(comboCenter-bonusLeft), string(buf.combo(g.clearStreak)), lilacFont)
	if g.backToBack {
		label(s, 160, 169, 2, backToBackOn, goldFont)
	} else {
		label(s, 160, 169, 2, backToBackOff, lilacFont)
	}
	if g.lastAward.points > 0 {
		scoreField(s, scoreCenter, 198, 2, bonusRight-bonusLeft+1, string(buf.award(g.lastAward)), goldFont)
	}
}

func (r *renderer) drawOverlay(g *game) {
	switch {
	case g.help:
		drawHelp(r.help, g.muted)
	case g.ready:
		message(r.prompt, readyTitle, readyHelp)
	case g.paused:
		message(r.prompt, pausedTitle, pausedHelp)
	case g.over:
		message(r.prompt, gameOverTitle, gameOverHelp)
	}
}

func message(s *graphics.Canvas, title, help string) {
	size := s.Size()
	panel(s, 0, 0, size.X, size.Y)
	label(s, size.X/2, 24, 3, title, goldFont)
	label(s, size.X/2, 65, 2, help, ivoryFont)
}

func (r *renderer) drawPanels(g, prev *game) {
	s := r.screen
	drawScore(r.score, g, prev)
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
	r.drawPreviews(g, prev)
}

func (r *renderer) drawPreviews(g, prev *game) {
	if prev == nil || g.held != prev.held {
		preview(r.hold, g.held)
	}
	for i, kind := range g.next {
		if prev == nil || kind != prev.next[i] {
			preview(r.next[i], kind)
		}
	}
}
