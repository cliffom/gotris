package main

import (
	"bytes"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/cliffom/turbo-graphics/graphicstest"
)

func TestResumeCountdown(t *testing.T) {
	for _, mode := range []gameMode{soloMode, pvpMode, cpuMode} {
		t.Run([]string{"Solo", "PvP", "CPU"}[mode], func(t *testing.T) {
			a, frame := testArcade(t, mode)
			pad := mode == pvpMode
			idle := graphicstest.Sample{Connected: pad}
			press := menuPress(frame, pad)
			press(graphics.KeyEnter, graphics.ButtonSouth)
			press(graphics.KeyP, graphics.ButtonStart)
			for range updateHz {
				frame(idle)
			}
			if mode == cpuMode {
				press(graphics.KeyEnter, graphics.ButtonSouth)
			} else {
				press(graphics.KeyP, graphics.ButtonStart)
			}
			portraits := []*playerPortrait{&a.solo.renderer.portrait}
			if mode != soloMode {
				sides := &a.versus.renderer.sides
				portraits = []*playerPortrait{&sides[0].portrait, &sides[1].portrait}
			}
			solo, versus, bot := a.solo.g, a.versus.m, a.versus.bot
			for tick := range 3 * updateHz {
				if a.resumeLeft != 3*updateHz-tick {
					t.Fatalf("tick %d has %d countdown ticks left", tick, a.resumeLeft)
				}
				if solo != a.solo.g || versus != a.versus.m || bot != a.versus.bot {
					t.Fatalf("game advanced during countdown at tick %d", tick)
				}
				if tick == 32 || tick == 92 || tick == 132 {
					want := [...]gopherFace{halfEyes, openEyes, cheering}[tick/updateHz]
					for _, p := range portraits {
						if p.drawn.face != want {
							t.Fatalf("tick %d has face %d, want %d", tick, p.drawn.face, want)
						}
					}
				}
				sample := idle
				if tick%2 == 0 {
					sample.Keys = []graphics.Key{graphics.KeySpace, graphics.KeyK, graphics.KeyC}
					sample.Buttons = []graphics.GamepadButton{graphics.ButtonDPadUp}
				}
				frame(sample)
			}
			if a.resumeLeft != 0 || solo != a.solo.g || versus != a.versus.m || bot != a.versus.bot {
				t.Fatal("the last countdown tick must restore the frozen frame")
			}
			before := a.currentGame().active
			frame(graphicstest.Sample{Connected: pad, Keys: []graphics.Key{graphics.KeyA}})
			if a.currentGame().active != before.shifted(-1, 0) {
				t.Fatal("missed the first movement after the countdown")
			}
		})
	}
}

func TestCancelMainMenuDuringCountdown(t *testing.T) {
	for _, mode := range []gameMode{soloMode, pvpMode, cpuMode} {
		t.Run([]string{"Solo", "PvP", "CPU"}[mode], func(t *testing.T) {
			app, frame := testArcade(t, mode)
			pad := mode == pvpMode
			idle := graphicstest.Sample{Connected: pad}
			press := menuPress(frame, pad)
			press(graphics.KeyEnter, graphics.ButtonSouth)
			press(graphics.KeyP, graphics.ButtonStart)
			press(graphics.KeyP, graphics.ButtonStart)
			for range updateHz {
				frame(idle)
			}
			solo, versus, bot := app.solo.g, app.versus.m, app.versus.bot
			press(graphics.KeyR, graphics.ButtonNorth)
			if app.currentGame().dialog.prompt != returnPrompt {
				t.Fatal("expected Main Menu confirmation during countdown")
			}
			press(graphics.KeyEnter, graphics.ButtonEast)
			// menuPress includes one idle frame before the shortcut.
			if app.resumeLeft != resumeTicks-updateHz-1 {
				t.Fatalf("Cancel restored %d countdown ticks", app.resumeLeft)
			}
			for range app.resumeLeft {
				frame(idle)
			}
			if app.resumeLeft != 0 || app.solo.g != solo || app.versus.m != versus || app.versus.bot != bot {
				t.Fatal("Cancel should finish the countdown with both boards and CPU frozen")
			}
			press(graphics.KeyP, graphics.ButtonStart)
			press(graphics.KeyP, graphics.ButtonStart)
			press(graphics.KeyR, graphics.ButtonNorth)
			press(graphics.KeyDown, graphics.ButtonDPadDown)
			press(graphics.KeyEnter, graphics.ButtonSouth)
			if app.playing || app.resumeLeft != 0 {
				t.Fatal("confirming Main Menu should discard the countdown")
			}
		})
	}
}

func TestInterruptResume(t *testing.T) {
	a, frame := testArcade(t, cpuMode)
	idle := graphicstest.Sample{Connected: true}
	start := graphicstest.Sample{Connected: true, Buttons: []graphics.GamepadButton{graphics.ButtonStart}}
	frame(idle)
	frame(start)
	frame(idle)
	frame(start)
	for _, interrupt := range []graphicstest.Sample{start, {Unfocused: true}, {}} {
		frame(idle)
		frame(start)
		frame(idle)
		if a.resumeLeft != resumeTicks-1 {
			t.Fatal("expected a fresh countdown")
		}
		frame(interrupt)
		frame(idle)
		if a.resumeLeft != 0 || !a.versus.m.players[0].paused || !a.versus.m.players[1].paused {
			t.Fatal("interruption should pause both boards")
		}
	}
}

func TestCancelQuit(t *testing.T) {
	for _, mode := range []gameMode{soloMode, pvpMode, cpuMode} {
		t.Run([]string{"Solo", "PvP", "CPU"}[mode], func(t *testing.T) {
			a, frame := testArcade(t, mode)
			press := menuPress(frame, false)
			press(graphics.KeyEnter, graphics.ButtonSouth)
			press(graphics.KeyP, graphics.ButtonStart)
			press(graphics.KeyDown, graphics.ButtonDPadDown)
			press(graphics.KeyEnter, graphics.ButtonSouth)
			before := snapshot(a.title.screen)
			solo, versus, bot := a.solo.g, a.versus.m, a.versus.bot
			frame(graphicstest.Sample{CloseRequested: true, Keys: []graphics.Key{graphics.KeyEnter}})
			if a.quit.prompt != quitPrompt || a.quit.actionSelected || bytes.Equal(before, snapshot(a.title.screen)) {
				t.Fatal("a close request should open on Cancel and consume simultaneous input")
			}
			press(graphics.KeyDown, graphics.ButtonDPadDown)
			frame(graphicstest.Sample{CloseRequested: true, Keys: []graphics.Key{graphics.KeyEnter}})
			if a.quit.actionSelected || a.quit.prompt != quitPrompt {
				t.Fatal("repeating the shortcut should reset to Cancel")
			}
			press(graphics.KeyEnter, graphics.ButtonSouth)
			if a.quit.prompt != noPrompt || a.resumeLeft != 0 || !bytes.Equal(before, snapshot(a.title.screen)) ||
				solo != a.solo.g || versus != a.versus.m || bot != a.versus.bot {
				t.Fatal("Cancel should restore the exact paused Options screen")
			}
		})
	}
}

func TestQuitDuringPlay(t *testing.T) {
	a, frame := testArcade(t, cpuMode)
	idle := graphicstest.Sample{}
	frame(idle)
	a.start(false)
	m, bot := a.versus.m, a.versus.bot
	frame(graphicstest.Sample{CloseRequested: true})
	frame(graphicstest.Sample{Keys: []graphics.Key{graphics.KeySpace}})
	frame(graphicstest.Sample{Keys: []graphics.Key{graphics.KeyBackspace}})
	if a.quit.prompt != noPrompt || a.resumeLeft != resumeTicks || a.versus.m != m || a.versus.bot != bot {
		t.Fatal("cancelling Quit during play must give both players time to get ready")
	}
}

func TestCloseBetweenTicks(t *testing.T) {
	a := newArcade(newSpriteCanvas(versusWidth, versusHeight), nil, soloMode)
	a.start(false)
	a.solo.g.enter(shapeT)
	driver, err := graphicstest.NewFixed(a.title.screen, updateHz, a.update, a.draw)
	if err != nil {
		t.Fatal(err)
	}
	var start time.Time
	driver.Reset(start)
	frame := func(ms int, sample graphicstest.Sample) {
		t.Helper()
		if !driver.Frame(start.Add(time.Duration(ms)*time.Millisecond), sample) {
			t.Fatal("unexpected exit")
		}
	}
	w := graphicstest.Sample{Keys: []graphics.Key{graphics.KeyW}}
	frame(17, w)
	if a.solo.g.active.facing != 1 || a.quit.prompt != noPrompt {
		t.Fatal("plain W should turn the piece")
	}
	before := a.solo.g
	frame(22, graphicstest.Sample{CloseRequested: true})
	if a.quit.prompt != noPrompt {
		t.Fatal("a close request changed state before the next fixed update")
	}
	frame(34, w)
	if a.quit.prompt != quitPrompt || a.quit.actionSelected || a.solo.g != before {
		t.Fatal("buffered close should take precedence over a simultaneous turn")
	}
	frame(50, graphicstest.Sample{Keys: []graphics.Key{graphics.KeyDown}})
	if !a.quit.actionSelected {
		t.Fatal("a single request must not keep resetting the selection")
	}
	frame(67, graphicstest.Sample{Unfocused: true})
	frame(84, graphicstest.Sample{Keys: []graphics.Key{graphics.KeyEnter}})
	if a.quit.prompt != quitPrompt || a.quit.actionSelected || a.solo.g != before {
		t.Fatal("focus recovery should reset to Cancel and ignore held Enter")
	}
	frame(101, graphicstest.Sample{Keys: []graphics.Key{graphics.KeyBackspace}})
	if a.quit.prompt != noPrompt || a.resumeLeft != resumeTicks || a.solo.g != before {
		t.Fatal("Cancel should restore the unmodified game with a full countdown")
	}
}

func TestCloseWhileUnfocused(t *testing.T) {
	a, frame := testArcade(t, pvpMode)
	frame(graphicstest.Sample{})
	a.start(false)
	before := a.versus.m
	frame(graphicstest.Sample{Unfocused: true, CloseRequested: true})
	if a.quit.prompt != noPrompt {
		t.Fatal("a background request should wait for focus")
	}
	frame(graphicstest.Sample{})
	if a.quit.prompt != quitPrompt || a.quit.actionSelected || a.versus.m != before {
		t.Fatal("a background close must open on Cancel without advancing or changing the match")
	}
}

func TestConfirmQuit(t *testing.T) {
	for _, pad := range []bool{false, true} {
		a := newArcade(newSpriteCanvas(versusWidth, versusHeight), nil, soloMode)
		driver, err := graphicstest.NewFixed(a.title.screen, updateHz, a.update, a.draw)
		if err != nil {
			t.Fatal(err)
		}
		tick := 0
		frame := func(sample graphicstest.Sample) bool {
			now := time.Unix(0, int64(tick)*int64(time.Second)/updateHz)
			tick++
			sample.Connected = pad
			return driver.Frame(now, sample)
		}
		frame(graphicstest.Sample{})
		open := graphicstest.Sample{CloseRequested: true}
		if pad {
			open = graphicstest.Sample{Buttons: []graphics.GamepadButton{graphics.ButtonEast}}
		}
		if !frame(open) || a.quit.prompt != quitPrompt || a.quit.actionSelected {
			t.Fatal("opening Quit on the title should default to Cancel")
		}
		if pad {
			frame(graphicstest.Sample{Buttons: []graphics.GamepadButton{graphics.ButtonDPadDown}})
			if frame(graphicstest.Sample{Buttons: []graphics.GamepadButton{graphics.ButtonSouth}}) {
				t.Fatal("controller confirmation should stop the window")
			}
		} else {
			frame(graphicstest.Sample{Keys: []graphics.Key{graphics.KeyDown}})
			if frame(graphicstest.Sample{Keys: []graphics.Key{graphics.KeyEnter}}) {
				t.Fatal("keyboard confirmation should stop the window")
			}
		}
	}
}
