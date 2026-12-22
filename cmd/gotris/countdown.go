package main

import graphics "github.com/cliffom/turbo-graphics"

const resumeTicks = 3 * updateHz

func (a *arcade) startCountdown() {
	a.resumeLeft = resumeTicks
	a.repaint = true
}

// A Main Menu confirmation suspends the countdown at its current tick.
func (a *arcade) countingDown() bool {
	return a.resumeLeft > 0 && !a.currentGame().paused
}

// Reveal the frozen boards while withholding ticks from both players and
// the CPU. Only Pause and the Main Menu shortcut go through to the game.
func (a *arcade) updateCountdown(in graphics.Input) bool {
	pad := in.Gamepad()
	if a.menu.mode == soloMode {
		a.solo.display.update(pad.Connected())
	} else {
		a.versus.display.update(pad.Connected())
	}
	if in.Interrupted() || pad.Disconnected() {
		a.resumeLeft, a.repaint = 0, true
		if a.menu.mode == soloMode {
			a.solo.g.update(controls{pause: true}, 0)
		} else {
			a.versus.m.update([2]controls{{pause: true}}, 0)
		}
		if !a.currentGame().muted {
			a.solo.sounds.play(pauseSound)
		}
		return true
	}
	if in.KeyPressed(graphics.KeyP) || in.KeyPressed(graphics.KeyR) ||
		pad.Pressed(graphics.ButtonStart) || pad.Pressed(graphics.ButtonNorth) {
		a.repaint = true
		return false
	}
	a.resumeLeft--
	if a.resumeLeft == 0 {
		a.repaint = true // Remove the countdown even if no pieces moved.
	}
	return true
}

func (a *arcade) drawCountdown() {
	tick := resumeTicks - a.resumeLeft
	if a.menu.mode == soloMode {
		r := a.solo.renderer
		r.portrait.draw(wakePose(tick), &blueGopher, false, false)
		drawCountdownPanel(r.score, a.resumeLeft)
		return
	}
	r := a.versus.renderer
	right := &coralGopher
	if a.versus.m.cpu != noCPU {
		right = &robotGopher
	}
	r.sides[0].portrait.draw(wakePose(tick), &blueGopher, false, false)
	r.sides[1].portrait.draw(wakePose(max(0, tick-8)), right, false, false)
	drawCountdownPanel(r.countdown, a.resumeLeft)
}

func drawCountdownPanel(s *graphics.Canvas, left int) {
	panel(s)
	center, y := s.Size().X/2, s.Size().Y/2
	label(s, center, y-85, 3, "GET READY", goldFont)
	s.Line(18, y-48, s.Size().X-19, y-48, 0x38375f)
	digit := [...]string{"1", "2", "3"}[(left-1)/updateHz]
	label(s, center, y-24, 12, digit, goldFont)
	label(s, center, y-30, 12, digit, ivoryFont)
	// Three seconds, with a gap between each second on the progress bar.
	for i := range 3 {
		x := center - 84 + i*58
		s.FillRectangle(x, y+79, x+51, y+85, 0x38375f)
		if n := min(52, (left-i*updateHz)*52/updateHz); n > 0 {
			s.FillRectangle(x, y+79, x+n-1, y+85, gold)
		}
	}
}
