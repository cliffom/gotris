package main

import (
	"bytes"
	"testing"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func TestReturnShortcut(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode gameMode
		pad  bool
	}{{"Solo", soloMode, false}, {"PvP", pvpMode, true}, {"CPU", cpuMode, true}} {
		t.Run(tc.name, func(t *testing.T) {
			app, frame := testArcade(t, tc.mode)
			idle := graphicstest.Sample{Connected: tc.pad}
			shortcut, down, accept, back := idle, idle, idle, idle
			if tc.pad {
				shortcut.Buttons = []graphics.GamepadButton{graphics.ButtonNorth}
				down.Buttons = []graphics.GamepadButton{graphics.ButtonDPadDown}
				accept.Buttons = []graphics.GamepadButton{graphics.ButtonSouth}
				back.Buttons = []graphics.GamepadButton{graphics.ButtonEast}
			} else {
				shortcut.Keys = []graphics.Key{graphics.KeyR}
				down.Keys = []graphics.Key{graphics.KeyDown}
				accept.Keys = []graphics.Key{graphics.KeyEnter}
				back.Keys = []graphics.Key{graphics.KeyBackspace}
			}
			frame(idle)
			frame(accept)
			frame(idle)
			g := &app.solo.g
			if tc.mode != soloMode {
				g = &app.versus.m.players[0]
			}
			before, match, bot := app.solo.g, app.versus.m, app.versus.bot
			pixels := snapshot(app.title.screen)
			frame(shortcut)
			frame(shortcut)
			frame(idle)
			frame(shortcut)
			if !app.playing || !g.paused || g.dialog.prompt != returnPrompt || g.dialog.actionSelected {
				t.Fatal("holding or repeating the shortcut should leave Cancel selected")
			}
			frame(accept)
			if app.solo.g != before || app.versus.m != match || app.versus.bot != bot ||
				!bytes.Equal(pixels, snapshot(app.title.screen)) {
				t.Fatal("Cancel did not restore the exact game, CPU plan and frame")
			}

			frame(shortcut)
			frame(down)
			frame(shortcut)
			if !app.playing || g.dialog.prompt != returnPrompt || !g.dialog.actionSelected {
				t.Fatal("the original shortcut must never confirm a selected exit")
			}
			frame(back)
			if !app.playing || g.paused || g.dialog != (dialog{}) {
				t.Fatal("Back should cancel even when Main Menu is highlighted")
			}
			frame(shortcut)
			frame(down)
			frame(accept)
			if app.playing || app.menu.mode != tc.mode {
				t.Fatal("explicit confirmation did not return to mode selection")
			}
		})
	}
}

func TestCancelReturnFromOptions(t *testing.T) {
	g := benchmarkGame(8)
	g.paused = true
	g.dialog = dialog{options: true, row: 1}
	before := g
	g.update(controls{menu: menuReturn}, frameStep)
	g.update(controls{menu: menuDown}, frameStep)
	g.update(controls{menu: menuAccept, interrupted: true}, frameStep)
	if !g.paused || g.dialog.prompt == noPrompt {
		t.Fatal("a focus change must not confirm the exit or resume play")
	}
	g.update(controls{menu: menuBack}, frameStep)
	if g != before {
		t.Fatal("Back should restore Options without resuming play")
	}
}

func TestCompletedGameReturnsDirectly(t *testing.T) {
	g := game{over: true}
	if event := g.update(controls{menu: menuReturn}, 0); !event.restarted {
		t.Fatal("a completed game does not require confirmation")
	}
	m := match{players: [2]game{{}, {over: true}}}
	if event := m.update([2]controls{{}, {menu: menuReturn}}, 0); !event.restarted {
		t.Fatal("a completed match should return even if only P2 topped out")
	}
}

func TestGameOverNavigation(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode gameMode
		pad  bool
	}{{"Solo", soloMode, false}, {"SoloPad", soloMode, true}, {"PvP", pvpMode, true}, {"CPU", cpuMode, false}} {
		t.Run(tc.name, func(t *testing.T) {
			app, frame := testArcade(t, tc.mode)
			idle := graphicstest.Sample{Connected: tc.pad}
			down := idle
			if tc.pad {
				down.Buttons = []graphics.GamepadButton{graphics.ButtonDPadDown}
			} else {
				down.Keys = []graphics.Key{graphics.KeyDown}
			}
			frame(idle)
			app.start(tc.pad)
			frame(down)
			boards := []*game{&app.solo.g}
			results := []*graphics.Canvas{app.solo.renderer.result}
			if tc.mode != soloMode {
				m, sides := &app.versus.m, &app.versus.renderer.sides
				boards = []*game{&m.players[0], &m.players[1]}
				results = []*graphics.Canvas{sides[0].result, sides[1].result}
			}
			boards[len(boards)-1].over = true
			check := func(row int) {
				t.Helper()
				for i, g := range boards {
					if !app.playing || g.dialog != (dialog{row: row}) ||
						results[i].GetPixel(15, 94+row*42) != gold {
						t.Fatalf("board %d should highlight row %d without confirming", i+1, row)
					}
				}
			}
			frame(down) // A soft drop held across game over must not move the cursor.
			check(0)
			frame(idle)
			frame(down)
			frame(down)
			check(1)
			press := menuPress(frame, tc.pad)
			press(graphics.KeyUp, graphics.ButtonDPadUp)
			check(0)
			press(graphics.KeyUp, graphics.ButtonDPadUp)
			check(1)
			press(graphics.KeyEnter, graphics.ButtonSouth)
			if app.playing || app.menu.mode != tc.mode {
				t.Fatal("choosing Main Menu should return directly to mode selection")
			}
		})
	}
}

func TestRestartFromGameOver(t *testing.T) {
	for _, tc := range []struct {
		name string
		mode gameMode
		pad  bool
		over [2]bool
	}{
		{"SoloEnter", soloMode, false, [2]bool{true, false}},
		{"SoloPad", soloMode, true, [2]bool{true, false}},
		{"PvPWinnerPad", pvpMode, true, [2]bool{true, false}},
		{"PvPDraw", pvpMode, false, [2]bool{true, true}},
		{"CPUWin", cpuMode, true, [2]bool{false, true}},
		{"CPULoss", cpuMode, false, [2]bool{true, false}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app, frame := testArcade(t, tc.mode)
			app.menu.level = hard
			idle := graphicstest.Sample{Connected: tc.pad}
			accept := idle
			if tc.pad {
				accept.Buttons = []graphics.GamepadButton{graphics.ButtonSouth}
			} else {
				accept.Keys = []graphics.Key{graphics.KeyEnter}
			}
			frame(idle)
			frame(accept)
			boards := []*game{&app.solo.g}
			if tc.mode != soloMode {
				m := &app.versus.m
				boards = []*game{&m.players[0], &m.players[1]}
				m.sent = [2]int{4, 1}
			}
			for i, g := range boards {
				g.score, g.held, g.over = 900, shapeT, tc.over[i]
			}
			// Holding the button across the transition must leave results visible.
			frame(accept)
			for i, g := range boards {
				if g.over != tc.over[i] || g.score != 900 {
					t.Fatal("a held button skipped the result screen")
				}
			}
			frame(idle)
			frame(accept)
			if !app.playing || app.menu.mode != tc.mode {
				t.Fatal("Restart should stay in the current mode")
			}
			for _, g := range boards {
				if g.ready || g.paused || g.over || g.score != 0 || g.held != empty ||
					g.active.kind == empty || g.active != expectedEntry(g.active.kind) || g.dialog != (dialog{}) {
					t.Fatal("one press should start a fresh game without a confirmation or a turn")
				}
			}
			if tc.mode == cpuMode && app.versus.m.cpu != hard {
				t.Fatal("restart changed the CPU difficulty")
			}
			if app.versus.m.sent != [2]int{} || app.versus.bot != (computer{}) {
				t.Fatal("restart carried over attacks or the previous CPU plan")
			}
			if q := app.solo.sounds; len(q) != 2 || <-q != stopSounds || <-q != startSound {
				t.Fatal("restart should stop the fanfare and play one start cue")
			}
		})
	}
}

func menuPress(frame func(graphicstest.Sample), pad bool) func(graphics.Key, graphics.GamepadButton) {
	return func(key graphics.Key, button graphics.GamepadButton) {
		frame(graphicstest.Sample{Connected: pad})
		if pad {
			frame(graphicstest.Sample{Connected: true, Buttons: []graphics.GamepadButton{button}})
		} else {
			frame(graphicstest.Sample{Keys: []graphics.Key{key}})
		}
	}
}

func TestRestartFromPause(t *testing.T) {
	for _, tc := range []struct {
		name       string
		mode       gameMode
		pad, muted bool
	}{{"Solo", soloMode, false, false}, {"SoloPad", soloMode, true, true},
		{"PvP", pvpMode, true, false}, {"CPU", cpuMode, true, true}} {
		t.Run(tc.name, func(t *testing.T) {
			app, frame := testArcade(t, tc.mode)
			app.menu.level, app.menu.muted = hard, tc.muted
			press := menuPress(frame, tc.pad)
			accept := func() { press(graphics.KeyEnter, graphics.ButtonSouth) }
			down := func() { press(graphics.KeyDown, graphics.ButtonDPadDown) }
			accept()
			press(graphics.KeyC, graphics.ButtonLeftShoulder)
			press(graphics.KeySpace, graphics.ButtonDPadUp)
			press(graphics.KeyP, graphics.ButtonStart)
			g := &app.solo.g
			if tc.mode != soloMode {
				m := &app.versus.m
				m.sent = [2]int{3, 1}
				m.players[1].incoming = 2
				g = &m.players[0]
			}
			down()
			down()
			solo, versus, bot := app.solo.g, app.versus.m, app.versus.bot
			pixels := snapshot(app.title.screen)
			accept()
			if !g.paused || g.dialog.prompt != restartPrompt || g.dialog.actionSelected {
				t.Fatal("Restart must open its own prompt on Cancel")
			}
			accept()
			if solo != app.solo.g || versus != app.versus.m || bot != app.versus.bot ||
				!bytes.Equal(pixels, snapshot(app.title.screen)) {
				t.Fatal("Cancel should restore the exact paused match and selection")
			}
			accept()
			down()
			press(graphics.KeyR, graphics.ButtonNorth)
			if !app.playing || !g.paused || g.dialog.prompt != restartPrompt || !g.dialog.actionSelected {
				t.Fatal("the main menu shortcut must not confirm or replace Restart")
			}
			accept()
			if !app.playing || app.menu.mode != tc.mode {
				t.Fatal("Restart returned to the title or switched modes")
			}
			checkFresh := func(g game) {
				t.Helper()
				want := game{muted: tc.muted, bag: g.bag, next: g.next}
				want.enter(g.active.kind)
				if g.active.kind == empty || g != want {
					t.Fatal("expected an empty field and a fresh, unrotated piece in play")
				}
			}
			checkFresh(*g)
			if tc.mode == soloMode {
				if app.solo.input.usingPad != tc.pad {
					t.Fatal("restart lost the solo input device")
				}
			} else {
				m := &app.versus.m
				checkFresh(m.players[1])
				if m.sent != [2]int{} || app.versus.bot != (computer{}) {
					t.Fatal("Restart carried over attacks or a CPU plan")
				}
				if tc.mode == pvpMode && (m.cpu != noCPU || m.players[0] != m.players[1] || !app.versus.input[1].usingPad) {
					t.Fatal("PvP should restart with identical deals and the controller on P2")
				}
				if tc.mode == cpuMode && (m.cpu != hard || m.players[0].active.kind == m.players[1].active.kind || !app.versus.input[0].usingPad) {
					t.Fatal("CPU should keep Hard, independent deals and the controller on P1")
				}
			}
			q := app.solo.sounds
			if tc.muted && len(q) != 0 || !tc.muted && (len(q) != 2 || <-q != stopSounds || <-q != startSound) {
				t.Fatal("Restart should clear previous sounds and play one start cue unless muted")
			}
		})
	}
}

func TestPauseNavigation(t *testing.T) {
	for _, mode := range []gameMode{soloMode, pvpMode, cpuMode} {
		t.Run([]string{"Solo", "PvP", "CPU"}[mode], func(t *testing.T) {
			app, frame := testArcade(t, mode)
			pad := mode != soloMode
			press := menuPress(frame, pad)
			press(graphics.KeyO, graphics.ButtonWest)
			if !app.menu.dialog.options || app.menu.muted || app.playing {
				t.Fatal("Options should open without changing sound or starting a game")
			}
			press(graphics.KeyBackspace, graphics.ButtonEast)
			press(graphics.KeyEnter, graphics.ButtonSouth)
			frame(graphicstest.Sample{Connected: pad, Keys: []graphics.Key{graphics.KeyM}, Buttons: []graphics.GamepadButton{graphics.ButtonWest}})
			g := &app.solo.g
			if mode != soloMode {
				g = &app.versus.m.players[0]
			}
			if !app.playing || g.muted || g.paused {
				t.Fatal("the old mute shortcuts should be free during play")
			}
			press(graphics.KeyP, graphics.ButtonStart)
			if !g.paused || g.dialog != (dialog{}) {
				t.Fatal("Pause should start on Resume")
			}
			frozen, bot := *g, app.versus.bot
			press(graphics.KeyDown, graphics.ButtonDPadDown)
			press(graphics.KeyEnter, graphics.ButtonSouth)
			if !g.dialog.options || g.muted {
				t.Fatal("opening Options should consume the confirmation")
			}
			press(graphics.KeyEnter, graphics.ButtonSouth)
			if !g.muted || len(app.solo.sounds) != 1 || <-app.solo.sounds != stopSounds {
				t.Fatal("Mute must silence queued effects immediately")
			}
			if mode != soloMode && !app.versus.m.players[1].muted {
				t.Fatal("Mute should apply to both players")
			}
			press(graphics.KeyBackspace, graphics.ButtonEast)
			frozen.dialog.row, frozen.muted = optionsRow, true
			if *g != frozen || app.versus.bot != bot {
				t.Fatal("Options changed the frozen game or CPU plan")
			}
			press(graphics.KeyDown, graphics.ButtonDPadDown)
			press(graphics.KeyDown, graphics.ButtonDPadDown)
			press(graphics.KeyEnter, graphics.ButtonSouth)
			if !app.playing || !g.paused || g.dialog.prompt != returnPrompt || g.dialog.actionSelected {
				t.Fatal("Main Menu should ask for confirmation with Cancel selected")
			}
			press(graphics.KeyEnter, graphics.ButtonSouth)
			if !g.paused || g.dialog != (dialog{row: mainMenuRow}) {
				t.Fatal("cancel should restore the pause menu and its selection")
			}
			press(graphics.KeyEnter, graphics.ButtonSouth)
			press(graphics.KeyDown, graphics.ButtonDPadDown)
			press(graphics.KeyEnter, graphics.ButtonSouth)
			if app.playing || app.menu.mode != mode || !app.menu.muted || app.menu.dialog.options {
				t.Fatal("Main Menu should keep the game mode and mute setting")
			}
			press(graphics.KeyEnter, graphics.ButtonSouth)
			if !app.playing || !g.muted || g.paused || g.dialog != (dialog{}) {
				t.Fatal("starting another game should retain sound settings and clear Pause")
			}
		})
	}
}

func TestPauseConcealsAndRestoresPieces(t *testing.T) {
	for _, mode := range []gameMode{soloMode, pvpMode, cpuMode} {
		t.Run([]string{"Solo", "PvP", "CPU"}[mode], func(t *testing.T) {
			app, frame := testArcade(t, mode)
			frame(graphicstest.Sample{})
			app.start(false)
			clearing := benchmarkGame(8)
			clearing.update(controls{rotate: clockwise, drop: true}, 0)
			if clearing.clearLeft == 0 {
				t.Fatal("expected a clear in progress")
			}
			boards := []*boardViews{&app.solo.renderer.boardViews}
			portraits := []*playerPortrait{&app.solo.renderer.portrait}
			if mode == soloMode {
				app.solo.g = clearing
			} else {
				app.versus.m.players = [2]game{clearing, benchmarkGame(9)}
				sides := &app.versus.renderer.sides
				boards = []*boardViews{&sides[0].boardViews, &sides[1].boardViews}
				portraits = []*playerPortrait{&sides[0].portrait, &sides[1].portrait}
			}
			app.draw()
			before := snapshot(app.title.screen)
			checkEmpty := func(s *graphics.Canvas, overlayHeight int) {
				t.Helper()
				for y := range s.Size().Y {
					top := (s.Size().Y - overlayHeight) / 2
					if y >= top && y < top+overlayHeight {
						continue
					}
					for x := range s.Size().X {
						if s.GetPixel(x, y) != night {
							t.Fatalf("piece visible at (%d,%d) in %v", x, y, s.Size())
						}
					}
				}
			}
			for _, k := range []graphics.Key{graphics.KeyP, graphics.KeyH, graphics.KeyH} {
				frame(graphicstest.Sample{Keys: []graphics.Key{k}})
				frame(graphicstest.Sample{})
				for _, board := range boards {
					overlay := 0
					if app.solo.g.help || app.versus.m.players[0].help {
						overlay = board.helpOverlay.Size().Y
					} else if mode == soloMode {
						overlay = dialogHeight
					}
					checkEmpty(board.field, overlay)
					checkEmpty(board.holdSlot, 0)
					for _, slot := range board.nextSlots {
						checkEmpty(slot, 0)
					}
				}
			}
			for _, p := range portraits {
				if p.drawn.face != halfEyes {
					t.Fatal("paused gophers should first lower their eyelids")
				}
			}
			solo, versus, bot := app.solo.g, app.versus.m, app.versus.bot
			for range updateHz {
				frame(graphicstest.Sample{})
			}
			for _, p := range portraits {
				if p.drawn.face != sleeping {
					t.Fatal("a paused gopher should fall asleep")
				}
			}
			asleep := snapshot(app.title.screen)
			for range updateHz / 2 {
				frame(graphicstest.Sample{})
			}
			if bytes.Equal(asleep, snapshot(app.title.screen)) {
				t.Fatal("the sleep animation stopped")
			}
			if solo != app.solo.g || versus != app.versus.m || bot != app.versus.bot {
				t.Fatal("the sleep animation advanced the game or the CPU")
			}
			frame(graphicstest.Sample{Keys: []graphics.Key{graphics.KeyEnter}})
			for range resumeTicks {
				frame(graphicstest.Sample{})
			}
			if !bytes.Equal(before, snapshot(app.title.screen)) {
				t.Fatal("Resume should restore the exact frame, including the flashing rows and previews")
			}
		})
	}
}
