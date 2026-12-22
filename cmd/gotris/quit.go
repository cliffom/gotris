package main

import graphics "github.com/cliffom/turbo-graphics"

// RequestClose buffers Escape and native closes between fixed updates.
func (a *arcade) RequestClose() {
	a.quitRequested = true
}

func (a *arcade) updateQuit(in graphics.Input) bool {
	if a.quitRequested || a.quit.prompt == noPrompt {
		// Opening or repeating the shortcut never accepts a selection.
		a.quitRequested = false
		a.quit = dialog{prompt: quitPrompt}
		a.repaint = true
		return true
	}
	if in.Interrupted() {
		a.quit.actionSelected = false
		a.repaint = true
		return true
	}
	switch readMenu(in.KeyPressed, samplePad(in.Gamepad()).pressed) {
	case menuUp, menuDown:
		a.quit.actionSelected = !a.quit.actionSelected
		a.repaint = true
	case menuAccept:
		if a.quit.actionSelected {
			return false
		}
		fallthrough
	case menuBack:
		a.quit = dialog{}
		a.repaint = true
		if a.playing {
			g := a.currentGame()
			over := g.over || a.menu.mode != soloMode && a.versus.m.over()
			if !over && !g.paused && !g.help {
				a.startCountdown()
			}
		}
	}
	return true
}

// Draw from copies so Cancel preserves the previous screen, including
// a pause selection, a confirmation, Help or a completed match.
func (a *arcade) drawQuit() {
	switch {
	case !a.playing:
		m := a.menu
		m.dialog = a.quit
		a.title.draw(m, a.motion, true)
	case a.menu.mode == soloMode:
		g := a.solo.g
		g.paused, g.help, g.dialog = true, false, a.quit
		a.solo.renderer.connected = a.menu.connected
		a.solo.renderer.draw(&g)
	default:
		m := a.versus.m
		for i := range m.players {
			g := &m.players[i]
			g.paused, g.help, g.dialog = true, false, a.quit
		}
		r := a.versus.renderer
		r.padPlayer, r.painted = a.menu.padPlayer(), false
		r.draw(&m)
	}
}
