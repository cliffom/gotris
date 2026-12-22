package main

import graphics "github.com/cliffom/turbo-graphics"

const (
	versusWidth, versusHeight = 1160, 660
	sideWidth                 = 468
	centerWidth               = versusWidth - 2*sideWidth
)

type versusRenderer struct {
	screen, center, logo *graphics.Canvas
	attacks              *graphics.Canvas
	action               skyPatch
	menu, pausePanel     *graphics.Canvas
	countdown            *graphics.Canvas
	sides                [2]playerViews
	padPlayer            int // One-based, zero for keyboard only.
	drawn                match
	painted              bool
}

type playerViews struct {
	boardViews
	header, stats *graphics.Canvas
	accent        *spriteFont
	portrait      playerPortrait
}

func newVersusRenderer(screen *graphics.Canvas) *versusRenderer {
	center := view(screen, sideWidth, 0, centerWidth, versusHeight)
	r := &versusRenderer{
		screen:     screen,
		center:     center,
		logo:       view(center, 0, 18, centerWidth, 44),
		attacks:    view(center, 12, 196, 200, 156),
		action:     skyPatch{area: view(center, 50, 538, 124, 44)},
		pausePanel: view(center, 4, 196, 216, dialogHeight),
		countdown:  view(center, 4, 196, 216, resultHeight),
		menu:       view(center, 50, 590, 124, 44),
	}
	// Mirror the sidebars, keeping both fields in local board coordinates.
	for i, ink := range [...]graphics.Color{0x59eedb, 0xff907c} {
		side := view(screen, i*(sideWidth+centerWidth), 0, sideWidth, versusHeight)
		frameX, panelX, headerX := 168, 16, 16
		if i == 1 {
			frameX, panelX, headerX = 0, 316, 0
		}
		hold := view(side, panelX, 64, 136, 100)
		next := view(side, panelX, 176, 136, 380)
		p := &r.sides[i]
		p.boardViews = newBoardViews(side, frameX, 64, next, hold)
		p.header = view(side, headerX, 16, 452, 36)
		p.stats = view(side, panelX, 568, 136, 76)
		p.accent = newFont(ink, "PLAYERCOMUTSYIHD0123456789")
		p.portrait.area = view(center, i*portraitWidth, 96, portraitWidth, portraitHeight)
		if i == 1 {
			p.portrait.flip = graphics.FlipHorizontal
		}
		p.holdSlot = slot(hold, 62, holdPreview)
		p.nextSlots[0] = slot(next, 72, 28)
		for j := 1; j < previewCount; j++ {
			p.nextSlots[j] = slot(next, 140+(j-1)*52, smallPreview)
		}
	}
	return r
}

func (r *versusRenderer) backdrop() {
	drawLandscape(r.screen, sunset, versusWidth/2, []point{
		{20, 460}, {130, 486}, {502, 458}, {640, 483}, {692, 442}, {1060, 484}, {1150, 466},
	})
	r.action.saveSky(sunset)
	drawLogo(r.logo, sunset, 5)
	label(r.center, centerWidth/2, 75, 2, "VERSUS", ivoryFont)
	r.center.FillRectangle(30, 81, 62, 83, r.sides[0].accent.ink)
	r.center.FillRectangle(161, 81, 193, 83, r.sides[1].accent.ink)
	drawButton(r.menu, "R", padY, "MENU", r.padPlayer != 0)
	for i := range r.sides {
		p := &r.sides[i]
		p.portrait.saveSky(sunset)
		drawFrame(p.frame)
		panel(p.holdPanel)
		panel(p.nextPanel)
		label(p.nextPanel, 68, 18, 2, nextLabel, goldFont)
		p.nextPanel.Line(16, 110, 119, 110, 0x38375f)
	}
}

// Compare against the last presented match. Both fields need refreshing
// when the result appears or disappears, including the winner's field.
func (r *versusRenderer) draw(m *match) {
	prev := &r.drawn
	a, old := &m.players[0], &prev.players[0]
	// Help uses both playfields. The other pause pages cover the attack counters.
	paused := a.paused && !a.dialog.showingHelp()
	full := !r.painted || paused != (old.paused && !old.dialog.showingHelp())
	if full {
		r.backdrop()
	}
	if action := pauseLabel(a, m.over()); full || action != pauseLabel(old, prev.over()) {
		drawPauseButton(&r.action, action, r.padPlayer != 0)
	}
	if paused {
		if full || a.dialog != old.dialog {
			a.dialog.draw(r.pausePanel, r.padPlayer != 0, a.muted)
		} else if a.dialog.showingOptions() && a.muted != old.muted {
			drawMuteState(r.pausePanel, a.muted)
		}
	} else if full || m.sent != prev.sent || a.incoming != old.incoming || m.players[1].incoming != prev.players[1].incoming {
		r.drawAttacks(m)
	}
	for i := range r.sides {
		p := &r.sides[i]
		frames := &blueGopher
		if i == 1 {
			frames = &coralGopher
			if m.cpu != noCPU {
				frames = &robotGopher
			}
		}
		p.portrait.draw(m.pose(i), frames, a.paused, full || m.cpu != prev.cpu)
		assigned := i+1 == r.padPlayer
		g, before := &m.players[i], &prev.players[i]
		before.syncTimers(g)
		if full || m.cpu != prev.cpu || m.over() != prev.over() {
			before = nil
		} else if *before == *g || muteOnly(g, before) {
			continue
		}
		p.drawStats(g, before, i, m.cpu, assigned)
		p.drawPreviewPanels(g, before)
		drawField(p.field, g, before)
		p.drawOverlay(m, i, assigned)
	}
	r.drawn = *m
	r.painted = true
}

func (p *playerViews) drawStats(g, prev *game, i int, cpu difficulty, assigned bool) {
	var buf scoreText
	if prev == nil || g.score != prev.score {
		s := p.header
		s.Clear(night)
		name := "PLAYER 1"
		if i == 1 {
			name = "PLAYER 2"
			if cpu != noCPU {
				name = "CPU " + cpuLevels[cpu].name
			}
		}
		s.FillRectangle(0, 0, 5, 35, p.accent.ink)
		label(s, 19+textWidth(name)*3/2, 8, 3, name, p.accent)
		if assigned {
			s.DrawSprite(170, 7, gamepadIcon, 2)
		}
		label(s, 251, 12, 2, scoreLabel, lilacFont)
		scoreField(s, 372, 8, 3, 144, string(buf.number(g.score, 6)), ivoryFont)
	}
	if prev == nil || g.lines != prev.lines {
		s := p.stats
		panel(s)
		label(s, 38, 16, 2, rowsLabel, lilacFont)
		label(s, 101, 16, 2, "LV", lilacFont)
		scoreField(s, 38, 40, 3, 57, string(buf.number(g.lines, 2)), ivoryFont)
		scoreField(s, 101, 40, 3, 54, string(buf.number(g.level(), 2)), goldFont)
	}
}

func (r *versusRenderer) drawAttacks(m *match) {
	s := r.attacks
	panel(s)
	label(s, 100, 15, 2, "SENT", lilacFont)
	s.Line(18, 77, 181, 77, 0x38375f)
	label(s, 100, 91, 2, "INCOMING", lilacFont)
	var buf scoreText
	for i, g := range m.players {
		x := 44 + i*112
		scoreField(s, x, 39, 3, 64, string(buf.number(m.sent[i], 2)), r.sides[i].accent)
		font := r.sides[i].accent
		if g.incoming > 0 {
			font = goldFont
		}
		scoreField(s, x, 116, 3, 64, string(buf.number(g.incoming, 2)), font)
	}
}

func (p *playerViews) drawOverlay(m *match, i int, assigned bool) {
	g := &m.players[i]
	switch {
	case g.dialog.showingHelp() && assigned:
		drawPadHelp(p.helpOverlay, i+1)
	case g.dialog.showingHelp():
		p.drawInstructions(i, m.cpu)
	case m.over() && !g.paused:
		result := "WINNER"
		if g.over {
			result = "TOP OUT"
			if m.players[1-i].over {
				result = "DRAW"
			}
		}
		g.dialog.drawResult(p.result, result, assigned)
	}
}

func (p *playerViews) drawInstructions(i int, cpu difficulty) {
	s := p.helpOverlay
	panel(s)
	const center = cols * cell / 2
	if i == 1 && cpu != noCPU {
		label(s, center, 40, 3, "CPU "+cpuLevels[cpu].name, p.accent)
		label(s, center, 112, 2, "CLEAR ROWS TO SEND", ivoryFont)
		label(s, center, 138, 2, "GARBAGE TO THE CPU", ivoryFont)
		for j, text := range [...]string{"DOUBLE  +1", "TRIPLE  +2", "QUAD    +4"} {
			label(s, center, 194+j*36, 2, text, goldFont)
		}
	} else {
		label(s, center, 40, 3, helpTitle, goldFont)
		for j, hint := range controlHints[:6] {
			key := hint.left
			if i == 1 {
				key = hint.right
			}
			label(s, 64, 108+j*36, 2, key, goldFont)
			label(s, 180, 108+j*36, 2, hint.action, ivoryFont)
		}
	}
	s.Line(32, 83, 247, 83, 0x38375f)
	s.Line(32, 326, 247, 326, 0x38375f)
	label(s, center, 346, 2, "R MENU   ESC QUIT", ivoryFont)
	label(s, center, 375, 2, "ENTER TO GO BACK", lilacFont)
}
