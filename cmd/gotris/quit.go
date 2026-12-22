package main

import graphics "github.com/cliffom/turbo-graphics"

func (a *arcade) updateQuit(in graphics.Input) bool {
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
