package main

import graphics "github.com/cliffom/turbo-graphics"

type gameMode int

const (
	soloMode gameMode = iota
	pvpMode
	cpuMode
	modeCount
)

type menu struct {
	mode      gameMode
	level     difficulty
	muted     bool
	connected bool
	dialog    dialog
}

// The first standard controller belongs to the second human in local PvP.
// Return a one-based player number for the menu and match headers.
func (m menu) padPlayer() int {
	if !m.connected {
		return 0
	}
	if m.mode == pvpMode {
		return 2
	}
	return 1
}

// Measure animation in menu ticks, independent of display frames and
// gameplay time. A zero selection tick leaves the initial portraits still.
type menuMotion struct {
	tick, selectedAt int
}

// One Turbo Graphics window owns all three modes. The menu and both game
// renderers share pixels, so changing screens invalidates the retained frame.
type arcade struct {
	menu    menu
	motion  menuMotion
	title   *menuRenderer
	solo    gameLoop
	versus  versusLoop
	playing bool
	repaint bool

	resumeLeft int
	quit       dialog
}

func newArcade(screen *graphics.Canvas, sounds soundQueue, mode gameMode) *arcade {
	a := &arcade{
		menu:    menu{mode: mode, level: medium},
		title:   newMenuRenderer(screen),
		solo:    gameLoop{renderer: newRenderer(screen), sounds: sounds},
		versus:  versusLoop{renderer: newVersusRenderer(screen), sounds: sounds},
		repaint: true,
	}
	a.solo.input.shortcut.onUnlock = func() {
		if !a.solo.g.muted {
			sounds.play(unlockSound)
		}
	}
	return a
}

func (a *arcade) update(in graphics.Input) bool {
	// A connection change affects prompts even without a button press.
	// Keep it separate from menu input so it never plays a selection sound.
	if connected := in.Gamepad().Connected(); connected != a.menu.connected {
		a.menu.connected = connected
		a.repaint = true
	}
	// A new close request always starts on Cancel, even if Quit was
	// highlighted. Consume this tick so it can't also confirm or turn.
	if in.CloseRequested() || (a.quit.prompt == noPrompt && !a.playing &&
		a.menu.dialog.page == rootPage && in.Gamepad().Pressed(graphics.ButtonEast)) {
		a.quit = dialog{prompt: quitPrompt}
		a.repaint = true
		return true
	}
	if a.quit.prompt != noPrompt {
		return a.updateQuit(in)
	}
	if !a.playing {
		a.choose(in)
		return true
	}
	if a.countingDown() && a.updateCountdown(in) {
		return true
	}
	g := a.currentGame()
	wasPaused, prompt := g.paused, g.dialog.prompt
	if a.menu.mode == soloMode {
		a.solo.update(in)
		a.solo.renderer.portrait.tickPause(g.paused)
	} else {
		a.versus.update(in)
		for i := range a.versus.renderer.sides {
			a.versus.renderer.sides[i].portrait.tickPause(g.paused)
		}
	}
	if g.paused && g.dialog.prompt == noPrompt {
		a.resumeLeft = 0 // Pausing again restarts the count on the next Resume.
	}
	if wasPaused && !g.paused && !g.ready {
		if prompt == noPrompt {
			a.startCountdown()
		} else if a.resumeLeft > 0 {
			a.repaint = true // Restore the countdown under a cancelled prompt.
		}
	}
	if g.ready {
		// Reset returns to the last selection, including difficulty and mute.
		a.resumeLeft = 0
		a.menu.muted = g.muted
		a.motion = menuMotion{}
		a.playing, a.repaint = false, true
		a.solo.display.update(false)
		a.versus.display.update(false)
	}
	return true
}

func (a *arcade) currentGame() *game {
	if a.menu.mode == soloMode {
		return &a.solo.g
	}
	return &a.versus.m.players[0]
}

func (a *arcade) choose(in graphics.Input) {
	a.motion.tick++
	m := &a.menu
	before := *m
	pad := samplePad(in.Gamepad()).pressed
	if m.dialog.page != rootPage || in.KeyPressed(graphics.KeyO) || pad&padX != 0 {
		if m.dialog.page == rootPage {
			m.dialog = dialog{page: titleOptionsPage}
		} else if m.dialog.choose(readMenu(in.KeyPressed, pad)).mute {
			m.muted = !m.muted
			if m.muted {
				a.solo.sounds.stop()
			}
		}
		if m.dialog.page == rootPage {
			m.dialog = dialog{}
		}
		if *m != before {
			a.menuChanged()
		}
		return
	}
	switch {
	case in.KeyPressed(graphics.KeyLeft) || in.KeyPressed(graphics.KeyA) || pad&padLeft != 0:
		m.mode = (m.mode + modeCount - 1) % modeCount
	case in.KeyPressed(graphics.KeyRight) || in.KeyPressed(graphics.KeyD) || pad&padRight != 0:
		m.mode = (m.mode + 1) % modeCount
	case in.KeyPressed(graphics.KeyTab):
		if m.mode == pvpMode {
			m.mode = cpuMode
		} else {
			m.mode = pvpMode
		}
	case m.mode == cpuMode:
		if in.KeyPressed(graphics.KeyUp) || in.KeyPressed(graphics.KeyW) || pad&padUp != 0 {
			m.level = min(hard, m.level+1)
		}
		if in.KeyPressed(graphics.KeyDown) || in.KeyPressed(graphics.KeyS) || pad&padDown != 0 {
			m.level = max(easy, m.level-1)
		}
	}
	if m.mode != before.mode {
		a.motion.selectedAt = a.motion.tick
	}
	if *m != before {
		a.menuChanged()
	}
	if in.KeyPressed(graphics.KeyEnter) || pad&(padStart|padA) != 0 {
		a.start(pad&(padStart|padA) != 0)
	}
}

func (a *arcade) menuChanged() {
	a.repaint = true
	if !a.menu.muted {
		a.solo.sounds.play(turnSound)
	}
}

// Consume the confirmation here so it can't also rotate or drop a piece.
func (a *arcade) start(usingPad bool) {
	a.playing, a.repaint = true, true
	m := a.menu
	if m.mode == soloMode {
		l := &a.solo
		l.g = newGame()
		l.g.muted = m.muted
		l.input = playerInput{shortcut: l.input.shortcut, usingPad: usingPad}
		l.g.update(controls{start: true}, 0)
	} else {
		l := &a.versus
		level := noCPU
		if m.mode == cpuMode {
			level = m.level
		}
		l.m = newMatch(level)
		l.m.players[0].muted, l.m.players[1].muted = m.muted, m.muted
		l.resetPlayers(usingPad)
		l.m.update([2]controls{{start: true}}, 0)
	}
	if !m.muted {
		a.solo.sounds.play(startSound)
	}
}

func (a *arcade) draw() {
	if a.quit.prompt != noPrompt {
		if a.repaint {
			a.drawQuit()
		}
	} else {
		counting := a.countingDown()
		if !counting || a.repaint {
			a.drawScreen()
		}
		if counting {
			a.drawCountdown()
		}
	}
	a.repaint = false
}

func (a *arcade) drawScreen() {
	switch {
	case !a.playing:
		a.title.draw(a.menu, a.motion, a.repaint)
	case a.menu.mode == soloMode:
		if a.repaint {
			a.solo.renderer.connected = a.menu.connected
			a.solo.renderer.draw(&a.solo.g)
			a.solo.drawn = a.solo.g
		} else {
			a.solo.draw()
		}
	default:
		if a.repaint {
			a.versus.renderer.padPlayer = a.menu.padPlayer()
			a.versus.renderer.painted = false
		}
		a.versus.draw()
	}
}
