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
	largePreview   = 40
	smallPreview   = 24
	holdPreview    = 26
	previewSpacing = 54

	// Column centers shared by the score headings and their values.
	scoreCenter = 106
	rowsCenter  = 60
	levelCenter = 152

	helpTitle = "CONTROLS"

	comboPrefix   = "COMBO "
	backToBackOn  = "B2B ON"
	backToBackOff = "B2B OFF"
	perfectLabel  = "PERFECT"
	spinLabel     = "T-SPIN"
	miniLabel     = "MINI T"

	readyTitle    = "PRESS ENTER"
	readyHelp     = "TO START"
	pausedTitle   = "PAUSED"
	gameOverTitle = "GAME OVER"
)

var (
	nightFont     = newFont(night, gameTitle+"ONF")
	titleEdgeFont = newFont(0xd66556, gameTitle)
	dimHoldFont   = newFont(0x7376a4, holdLabel)
)

var clearNames = [...]string{1: "SINGLE", 2: "DOUBLE", 3: "TRIPLE", 4: "QUAD"}

var keyHints = [...]struct{ key, action string }{
	{"ENTER", "START"}, {"A", "MOVE LEFT"}, {"D", "MOVE RIGHT"},
	{"S v", "SOFT DROP"}, {"SPACE", "HARD DROP"},
	{"W ^ >", "TURN CW"}, {"Z <", "TURN CCW"},
	{"C", holdLabel}, {"P", "PAUSE"}, {"R", "MAIN MENU"}, {"ESC", "QUIT"},
}

func (r *renderer) backdrop(scene scenery) {
	landscape(r.screen, scene)
	drawTitle(r.title, scene)
	if scene == glitch {
		corruptSky(r.screen)
	}
	r.portrait.saveSky(scene)
	r.pauseButton.saveSky(scene)
	drawFrame(r.frame)
	drawScoreFrame(r.score)
	drawNextFrame(r.nextPanel)
	panel(r.holdPanel)
	drawButton(r.menuButton, "R", padY, "MENU", r.connected)
}

func drawTitle(s *graphics.Canvas, scene scenery) {
	drawLogo(s, scene, 6)
}

func drawLogo(s *graphics.Canvas, scene scenery, scale int) {
	advance := (glyphWidth + 1) * scale
	center := s.Size().X / 2
	if scene == glitch {
		label(s, center-5, 0, scale, gameTitle, glitchCyanFont)
		label(s, center+5, 0, scale, gameTitle, glitchRedFont)
	}
	label(s, center, 8, scale, gameTitle, nightFont)
	label(s, center, 4, scale, gameTitle, titleEdgeFont)
	// Align both colors with the full title underneath.
	label(s, center-len(titleEnd)*advance/2, 0, scale, titleStart, ivoryFont)
	label(s, center+len(titleStart)*advance/2, 0, scale, titleEnd, goldFont)
}

func drawNextFrame(s *graphics.Canvas) {
	panel(s)
	w := s.Size().X
	label(s, w/2, 18, 3, nextLabel, goldFont)
	s.Line(22, 134, w-23, 134, 0x38375f)
}

func drawButton(s *graphics.Canvas, key string, button padButtons, action string, connected bool) {
	panel(s)
	if connected {
		drawPadIcon(s, 25, 22, button)
	} else {
		label(s, 25, 15, 2, key, goldFont)
	}
	label(s, 75, 15, 2, action, ivoryFont)
}

func drawScoreFrame(s *graphics.Canvas) {
	size := s.Size()
	panel(s)
	label(s, scoreCenter, 19, 2, scoreLabel, lilacFont)
	s.Line(22, 79, size.X-23, 79, 0x38375f)
	label(s, rowsCenter, 94, 2, rowsLabel, lilacFont)
	label(s, levelCenter, 94, 2, levelLabel, lilacFont)
	s.Line(22, 153, size.X-23, 153, 0x38375f)
}

const hintActionX = 185

func hintY(row int) int { return 76 + row*25 }

func drawHelp(s *graphics.Canvas) {
	size := s.Size()
	panel(s)
	label(s, size.X/2, 25, 3, helpTitle, goldFont)
	s.Line(32, 62, size.X-33, 62, 0x38375f)
	for i, hint := range keyHints {
		y := hintY(i)
		label(s, 73, y, 2, hint.key, goldFont)
		label(s, hintActionX, y, 2, hint.action, ivoryFont)
	}
	s.Line(32, 357, size.X-33, 357, 0x38375f)
	label(s, size.X/2, 374, 2, "ENTER TO GO BACK", lilacFont)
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
	case g.dialog.showingHelp():
		if r.connected {
			drawPadHelp(r.helpOverlay, 1)
		} else {
			drawHelp(r.helpOverlay)
		}
	case g.ready:
		title := readyTitle
		if r.connected {
			title = "PRESS START"
		}
		panel(r.readyPanel)
		center := r.readyPanel.Size().X / 2
		label(r.readyPanel, center, 24, 3, title, goldFont)
		label(r.readyPanel, center, 65, 2, readyHelp, ivoryFont)
	case g.paused:
		g.dialog.draw(r.pausePanel, r.connected, g.muted)
	case g.over:
		g.dialog.drawResult(r.result, gameOverTitle, r.connected)
	}
}

func (r *renderer) drawPanels(g, prev *game) {
	drawScore(r.score, g, prev)
	if action := pauseLabel(g, g.over); prev == nil || action != pauseLabel(prev, prev.over) {
		drawPauseButton(&r.pauseButton, action, r.connected)
	}
	r.drawPreviewPanels(g, prev)
}

func pauseLabel(g *game, over bool) string {
	switch {
	case over:
		return gameOverTitle
	case g.dialog.prompt != noPrompt:
		return ""
	case g.paused:
		return "RESUME"
	default:
		return "PAUSE"
	}
}

func drawPauseButton(button *skyPatch, action string, connected bool) {
	s := button.area
	switch action {
	case "":
		button.restoreSky()
	case gameOverTitle:
		panel(s)
		label(s, s.Size().X/2, 15, 2, gameOverTitle, goldFont)
	default:
		drawButton(s, "P", padStart, action, connected)
	}
}

func (r *boardViews) drawPreviewPanels(g, prev *game) {
	if prev == nil || g.paused != prev.paused {
		prev = nil // Repaint every slot even if the queue hasn't changed.
	}
	if g.paused {
		if prev == nil {
			label(r.holdPanel, r.holdPanel.Size().X/2, 18, 2, holdLabel, lilacFont)
			r.holdSlot.Clear(night)
			for _, slot := range r.nextSlots {
				slot.Clear(night)
			}
		}
		return
	}
	if prev == nil || g.holdUsed != prev.holdUsed {
		holdFont := lilacFont
		if g.holdUsed {
			holdFont = dimHoldFont
		}
		label(r.holdPanel, r.holdPanel.Size().X/2, 18, 2, holdLabel, holdFont)
	}
	r.drawPreviews(g, prev)
}

func (r *boardViews) drawPreviews(g, prev *game) {
	if prev == nil || g.held != prev.held {
		preview(r.holdSlot, g.held)
	}
	for i, kind := range g.next {
		if prev == nil || kind != prev.next[i] {
			preview(r.nextSlots[i], kind)
		}
	}
}
