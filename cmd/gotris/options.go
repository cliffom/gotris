package main

import graphics "github.com/cliffom/turbo-graphics"

// The title and pause screens share the same Options panel. In play, the
// first row of Pause is always Resume, including after an automatic pause.
type dialog struct {
	row  int
	page dialogPage

	// Keep the previous menu and its selection intact under the prompt.
	prompt         confirmation
	actionSelected bool
	resumeOnCancel bool
}

type dialogPage uint8

const (
	rootPage dialogPage = iota
	optionsPage
	titleOptionsPage
	creditsPage
	helpPage
)

type confirmation uint8

const (
	noPrompt confirmation = iota
	returnPrompt
	restartPrompt
	quitPrompt
)

const (
	resumeRow = iota
	optionsRow
	helpRow
	restartRow
	mainMenuRow
)

type menuCommand uint8

const (
	menuUp menuCommand = iota + 1
	menuDown
	menuAccept
	menuBack
	menuOptions
	menuToggle
	menuReturn
)

func readMenu(pressed func(graphics.Key) bool, b padButtons) menuCommand {
	switch {
	case pressed(graphics.KeyBackspace) || b&padB != 0:
		return menuBack
	case pressed(graphics.KeyO) || b&padX != 0:
		return menuOptions
	case pressed(graphics.KeyUp) || pressed(graphics.KeyW) || b&padUp != 0:
		return menuUp
	case pressed(graphics.KeyDown) || pressed(graphics.KeyS) || b&padDown != 0:
		return menuDown
	case pressed(graphics.KeyEnter) || b&padA != 0:
		return menuAccept
	case pressed(graphics.KeyLeft) || pressed(graphics.KeyRight) || b&(padLeft|padRight) != 0:
		return menuToggle
	}
	return 0
}

// A direct shortcut or focus change takes priority over menu navigation.
func (g *game) resolveMenu(c controls, over bool) controls {
	if c.pause || c.restart || c.interrupted {
		c.menu = 0
		return c
	}
	if over {
		switch c.menu {
		case menuUp, menuDown:
			// Either direction switches between Restart and Main Menu.
			g.dialog.row = 1 - g.dialog.row
		case menuAccept:
			return controls{restart: true, start: g.dialog.row == 0}
		case menuReturn:
			return controls{restart: true}
		}
		return controls{}
	}
	if c.menu == menuReturn {
		if g.dialog.prompt != noPrompt {
			return controls{}
		}
		g.dialog.prompt = returnPrompt
		g.dialog.resumeOnCancel = !g.paused
		return controls{pause: !g.paused}
	}
	if !g.paused {
		return controls{}
	}
	return g.dialog.choose(c.menu)
}

func (d *dialog) confirm(cmd menuCommand) controls {
	switch cmd {
	case menuUp, menuDown:
		d.actionSelected = !d.actionSelected
	case menuAccept, menuBack:
		if cmd == menuAccept && d.actionSelected {
			// Both actions reset the game. Only Restart deals the next
			// piece immediately, without entering the ready screen.
			return controls{restart: true, start: d.prompt == restartPrompt}
		}
		resume := d.resumeOnCancel
		d.prompt, d.actionSelected, d.resumeOnCancel = noPrompt, false, false
		return controls{pause: resume}
	}
	return controls{}
}

func (d dialog) showingOptions() bool {
	return (d.page == optionsPage || d.page == titleOptionsPage) && d.prompt == noPrompt
}

func (d dialog) showingHelp() bool {
	return d.page == helpPage && d.prompt == noPrompt
}

// Return the underlying action so that the normal pause, sound and restart
// paths handle confirmation, including both boards and the computer.
func (d *dialog) choose(cmd menuCommand) controls {
	if d.prompt != noPrompt {
		return d.confirm(cmd)
	}
	if d.page == helpPage {
		if cmd == menuBack || cmd == menuAccept {
			d.page = rootPage
		}
		return controls{}
	}
	if d.page == creditsPage {
		if cmd == menuBack || cmd == menuAccept || cmd == menuOptions {
			d.page = titleOptionsPage
		}
		return controls{}
	}
	rows := mainMenuRow + 1
	switch d.page {
	case titleOptionsPage:
		rows = 3
	case optionsPage:
		rows = 2
	}
	switch cmd {
	case menuUp:
		d.row = (d.row + rows - 1) % rows
	case menuDown:
		d.row = (d.row + 1) % rows
	case menuToggle:
		return controls{mute: d.showingOptions() && d.row == 0}
	case menuOptions:
		if d.showingOptions() {
			*d = dialog{row: optionsRow}
		} else {
			*d = dialog{page: optionsPage}
		}
	case menuBack, menuAccept:
		if d.showingOptions() {
			if cmd == menuAccept && d.row == 0 {
				return controls{mute: true}
			}
			if cmd == menuAccept && d.page == titleOptionsPage && d.row == 1 {
				d.page = creditsPage
				return controls{}
			}
			*d = dialog{row: optionsRow}
		} else if cmd == menuBack || d.row == resumeRow {
			return controls{pause: true}
		} else if d.row == optionsRow {
			*d = dialog{page: optionsPage}
		} else if d.row == helpRow {
			d.page = helpPage
		} else if d.row == restartRow {
			d.prompt = restartPrompt
		} else {
			d.prompt = returnPrompt
		}
	}
	return controls{}
}

const (
	dialogHeight  = 276
	resultHeight  = 216
	dialogCenterY = 147
	rowSpacing    = 48
)

// A sound change only replaces this badge. Its solid fill also removes
// the wider OFF label when switching to ON.
func drawMuteState(s *graphics.Canvas, muted bool) {
	drawMuteBadge(s, dialogCenterY-rowSpacing/2, muted)
}

func drawMuteBadge(s *graphics.Canvas, y int, muted bool) {
	x := s.Size().X/2 + 43
	state, ink := "OFF", lilac
	if muted {
		state, ink = "ON", gold
	}
	s.FillRectangle(x-25, y-12, x+25, y+12, ink)
	label(s, x, y-7, 2, state, nightFont)
}

func (d dialog) draw(s *graphics.Canvas, connected, muted bool) {
	center := s.Size().X / 2
	title := pausedTitle
	rows := []string{"RESUME", "OPTIONS", "HELP", "RESTART", "MAIN MENU"}
	selected, mid := d.row, dialogCenterY
	spacing, halfHeight := rowSpacing, 19
	switch {
	case d.prompt != noPrompt:
		action := "MAIN MENU"
		title = "END GAME?"
		if d.prompt == restartPrompt {
			title, action = "RESTART?", "RESTART"
		} else if d.prompt == quitPrompt {
			title, action = "QUIT GAME?", "QUIT"
		}
		rows = []string{"CANCEL", action}
		selected, mid = 0, 169
		if d.actionSelected {
			selected = 1
		}
	case d.page == optionsPage:
		title = "OPTIONS"
		rows = []string{"MUTE", "BACK"}
	case d.page == titleOptionsPage:
		title = "OPTIONS"
		rows = []string{"MUTE", "CREDITS", "BACK"}
	default:
		// Center the five pause choices between the header and footer.
		mid, spacing, halfHeight = 145, 30, 13
	}
	drawDialogFrame(s, title, connected)
	if d.prompt == quitPrompt {
		label(s, center, 87, 2, "ARE YOU SURE?", lilacFont)
	} else if d.prompt != noPrompt {
		label(s, center, 77, 2, "PROGRESS WILL", lilacFont)
		label(s, center, 97, 2, "BE LOST", lilacFont)
	}
	for i, text := range rows {
		y := mid + (2*i+1-len(rows))*spacing/2
		if d.showingOptions() && i == 0 {
			drawDialogRow(s, text, center-33, y, halfHeight, i == selected)
			drawMuteBadge(s, y, muted)
		} else {
			drawDialogRow(s, text, center, y, halfHeight, i == selected)
		}
	}
}

func (d dialog) drawResult(s *graphics.Canvas, title string, connected bool) {
	drawDialogFrame(s, title, connected)
	for i, text := range [...]string{"RESTART", "MAIN MENU"} {
		drawDialogRow(s, text, s.Size().X/2, 94+i*42, 16, d.row == i)
	}
}

func drawDialogRow(s *graphics.Canvas, text string, x, y, halfHeight int, selected bool) {
	font := ivoryFont
	if selected {
		s.FillRectangle(14, y-halfHeight, s.Size().X-15, y+halfHeight, selectedFill)
		s.FillRectangle(14, y-halfHeight, 17, y+halfHeight, gold)
		label(s, 32, y-7, 2, ">", goldFont)
		font = goldFont
	}
	label(s, x, y-7, 2, text, font)
}

func drawDialogFrame(s *graphics.Canvas, title string, connected bool) {
	panel(s)
	w, footer := s.Size().X, s.Size().Y-48
	center := w / 2
	label(s, center, 24, 3, title, goldFont)
	s.Line(18, 62, w-19, 62, 0x38375f)
	s.Line(18, footer, w-19, footer, 0x38375f)
	if connected {
		drawPadHint(s, center-43, footer+21, padUp|padDown, "MOVE")
		drawPadHint(s, center+55, footer+21, padA, "OK")
	} else {
		label(s, center-81, footer+14, 2, "^v", goldFont)
		label(s, center-37, footer+14, 2, "MOVE", lilacFont)
		label(s, center+33, footer+14, 2, "ENTER", goldFont)
		label(s, center+82, footer+14, 2, "OK", lilacFont)
	}
}
