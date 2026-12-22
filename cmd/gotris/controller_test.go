package main

import (
	"runtime"
	"testing"
	"testing/synctest"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
	"github.com/hajimehoshi/ebiten/v2"
)

func noKey(graphics.Key) bool { return false }

func TestControllerDisplay(t *testing.T) {
	if runtime.GOOS != "darwin" {
		t.Skip("macOS presentation")
	}
	defer ebiten.SetVsyncEnabled(ebiten.IsVsyncEnabled())
	ebiten.SetVsyncEnabled(true)
	synctest.Test(t, func(t *testing.T) {
		var display controllerDisplay
		defer display.update(false)
		display.update(false)
		if !ebiten.IsVsyncEnabled() {
			t.Fatal("keyboard-only play changed VSync")
		}
		for range 10 {
			display.update(true)
			time.Sleep(frameStep)
			synctest.Wait()
			if ebiten.IsVsyncEnabled() {
				t.Fatal("VSync enabled during focused controller play")
			}
		}
		time.Sleep(vsyncRestoreDelay)
		synctest.Wait()
		if !ebiten.IsVsyncEnabled() {
			t.Fatal("background rendering did not restore VSync")
		}
		display.update(true)
		if ebiten.IsVsyncEnabled() {
			t.Fatal("controller presentation did not resume")
		}
		display.update(false)
		if !ebiten.IsVsyncEnabled() {
			t.Fatal("disconnect did not restore VSync")
		}
	})
}

func TestControllerBindings(t *testing.T) {
	for _, tc := range []struct {
		button graphics.GamepadButton
		want   controls
	}{
		{graphics.ButtonDPadLeft, controls{dx: -1}},
		{graphics.ButtonDPadRight, controls{dx: 1}},
		{graphics.ButtonDPadDown, controls{down: true}},
		{graphics.ButtonDPadUp, controls{drop: true}},
		{graphics.ButtonSouth, controls{rotate: clockwise}},
		{graphics.ButtonEast, controls{rotate: counterclockwise}},
		{graphics.ButtonWest, controls{}},
		{graphics.ButtonNorth, controls{menu: menuReturn}},
		{graphics.ButtonLeftShoulder, controls{hold: true}},
		{graphics.ButtonRightShoulder, controls{hold: true}},
		{graphics.ButtonBack, controls{help: true}},
		{graphics.ButtonStart, controls{pause: true}},
		{graphics.ButtonRightTrigger, controls{}},
	} {
		var input playerInput
		g := benchmarkGame(0)
		pressed := func(b graphics.GamepadButton) bool { return b == tc.button }
		got := input.read(&g, frameStep, noKey, noKey, sampleButtons(pressed, pressed))
		if got != tc.want {
			t.Errorf("button %d: got %+v, want %+v", tc.button, got, tc.want)
		}
	}
}

func TestControllerHotPlug(t *testing.T) {
	var input playerInput
	g := newGame()
	step := func(in padInput) gameEvents {
		return g.update(input.read(&g, frameStep, noKey, noKey, in), frameStep)
	}
	absent := samplePad(graphics.Gamepad{})
	disconnect := padInput{disconnected: true}
	start := padInput{pressed: padStart, held: padStart}
	drop := padInput{pressed: padUp, held: padUp}
	if absent != (padInput{}) || step(absent) != (gameEvents{}) || step(padInput{}) != (gameEvents{}) {
		t.Fatal("connecting a controller should not start the game")
	}
	if !step(start).started || step(padInput{held: padStart}).paused {
		t.Fatal("holding Start should start once")
	}
	if !step(drop).hardDropped || step(padInput{held: padUp}).hardDropped {
		t.Fatal("hard drop must fire once per press")
	}
	if !step(disconnect).paused || !g.paused {
		t.Fatal("losing active controller should pause")
	}
	if step(absent) != (gameEvents{}) || step(padInput{}) != (gameEvents{}) || !g.paused {
		t.Fatal("replacement controller should start neutral")
	}
	if !step(start).resumed {
		t.Fatal("new controller failed to resume")
	}
	step(padInput{})
	step(start)
	if step(disconnect).resumed || !g.paused {
		t.Fatal("disconnect must not unpause")
	}
}

func (buttons padButtons) has(b graphics.GamepadButton) bool { return buttons&(1<<b) != 0 }

func TestControllerAndKeyboard(t *testing.T) {
	g := benchmarkGame(0)
	var input playerInput
	key := func(k graphics.Key) bool { return k == graphics.KeyA || k == graphics.KeyW }
	c := input.read(&g, frameStep, key, key, padInput{pressed: padLeft | padA, held: padLeft | padA})
	if c != (controls{dx: -1, rotate: clockwise}) {
		t.Fatalf("duplicate input: %+v", c)
	}
	c = input.read(&g, frameStep, key, key, padInput{pressed: padRight | padB, held: padRight | padB})
	if c != (controls{}) {
		t.Fatalf("opposing inputs: %+v", c)
	}
	input.read(&g, frameStep, key, key, padInput{})
	if input.read(&g, frameStep, noKey, noKey, padInput{disconnected: true}).pause {
		t.Fatal("unplugging an idle pad paused keyboard play")
	}
}

func TestDisconnectFollowsGameplayInput(t *testing.T) {
	g := benchmarkGame(0)
	var input playerInput
	unbound := func(k graphics.Key) bool { return k == graphics.KeyM }
	left := func(k graphics.Key) bool { return k == graphics.KeyA }
	disconnect := padInput{disconnected: true}
	input.read(&g, frameStep, noKey, noKey, padInput{pressed: padA, held: padA})
	input.read(&g, frameStep, unbound, unbound, padInput{})
	if !input.read(&g, frameStep, noKey, noKey, disconnect).pause {
		t.Error("an unbound keyboard key disabled controller disconnect pause")
	}
	input.read(&g, frameStep, left, left, padInput{})
	input.read(&g, frameStep, noKey, noKey, padInput{pressed: padX, held: padX})
	if input.read(&g, frameStep, noKey, noKey, disconnect).pause {
		t.Error("an unbound controller button interrupted keyboard play on disconnect")
	}
}

func TestControllerRepeat(t *testing.T) {
	g := benchmarkGame(0)
	for _, tc := range []struct {
		button          padButtons
		step            controls
		delay, interval time.Duration
	}{
		{padLeft, controls{dx: -1}, padHorizontalDelay, horizontalRepeat},
		{padRight, controls{dx: 1}, padHorizontalDelay, horizontalRepeat},
		{padDown, controls{down: true}, softDropRepeat, softDropRepeat},
	} {
		var input playerInput
		next := tc.delay
		for i := range 120 {
			pad := padInput{held: tc.button}
			want := controls{}
			if i == 0 {
				pad.pressed = tc.button
				want = tc.step
			} else if time.Duration(i)*frameStep >= next {
				want = tc.step
				next += tc.interval
			}
			if got := input.read(&g, frameStep, noKey, noKey, pad); got != want {
				t.Fatalf("button %d, frame %d: got %+v, want %+v", tc.button, i, got, want)
			}
		}
	}
}

func TestDPadTaps(t *testing.T) {
	var input playerInput
	g := benchmarkGame(0)
	// A short tap on the Bluetooth pad can span the keyboard repeat delay.
	for _, ms := range []int{184, 185, 186, 200} {
		for _, b := range []padButtons{padLeft, padRight} {
			tap := padInput{pressed: b, held: b}
			if input.read(&g, frameStep, noKey, noKey, tap).dx == 0 {
				t.Fatal("missed first step")
			}
			for elapsed := 10; elapsed <= ms; elapsed += 10 {
				if input.read(&g, 10*time.Millisecond, noKey, noKey, padInput{held: b}).dx != 0 {
					t.Fatalf("repeated during a %d ms tap", ms)
				}
			}
			input.read(&g, frameStep, noKey, noKey, padInput{})
		}
	}
}

func TestControllerSkyWhilePaused(t *testing.T) {
	app, frame := testArcade(t, soloMode)
	press := menuPress(frame, true)
	press(graphics.KeyEnter, graphics.ButtonSouth)
	press(graphics.KeyP, graphics.ButtonStart)
	app.solo.input.shortcut.unlocked = true
	want := app.solo.g
	want.sceneOffset++
	press(graphics.KeyB, graphics.ButtonEast)
	if app.solo.g != want || app.resumeLeft != 0 || app.solo.renderer.portrait.scene != want.scenery() {
		t.Fatal("B should change the sky while keeping Solo paused")
	}
	press(graphics.KeyO, graphics.ButtonWest)
	press(graphics.KeyBackspace, graphics.ButtonEast)
	if !app.solo.g.paused || app.solo.g.dialog.options || app.solo.g.sceneOffset != want.sceneOffset {
		t.Fatal("B inside Options should still go back without changing the sky")
	}
}

func TestControllerSkyShortcut(t *testing.T) {
	var input playerInput
	g := newGame()
	chimes := 0
	input.shortcut.onUnlock = func() { chimes++ }
	press := func(b padButtons) controls {
		return input.read(&g, frameStep, noKey, noKey, padInput{pressed: b, held: b})
	}
	code := []padButtons{padUp, padUp, padDown, padDown, padLeft, padRight, padLeft, padRight, padB, padA}
	for _, b := range code {
		if press(b).cycleSky {
			t.Fatal("code changed the background")
		}
	}
	if chimes != 1 || !press(padB).cycleSky {
		t.Fatal("missing chime or menu shortcut")
	}
	g.update(press(padStart), 0)
	if c := press(padB); c.cycleSky || c.rotate != counterclockwise {
		t.Fatal("shortcut interfered with rotation")
	}
	if !press(padRT).cycleSky || chimes != 1 {
		t.Fatal("expected trigger shortcut without another chime")
	}
	g.update(press(padStart), 0)
	if !press(padB).cycleSky {
		t.Fatal("paused shortcut failed")
	}
	for _, extra := range []padInput{{pressed: padX}, {pressed: padUp | padDown}, {disconnected: true}} {
		input = playerInput{}
		for i, b := range code {
			if i == 4 {
				input.read(&g, frameStep, noKey, noKey, extra)
			}
			press(b)
		}
		if input.shortcut.unlocked {
			t.Fatal("interrupted code unlocked shortcut")
		}
	}
}

// Measure how Gotris maps a sampled gamepad, merges keyboard input and
// applies repeat timers. Turbo Graphics samples the device before the callback.
func BenchmarkControllerInput(b *testing.B) {
	var keyboard graphics.Input
	for _, tc := range []struct {
		name      string
		connected bool
		buttons   padButtons
	}{
		{"Disconnected", false, 0},
		{"Idle", true, 0},
		{"Moving", true, padLeft | padDown},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var input playerInput
			g := benchmarkGame(0)
			for b.Loop() {
				var pad padInput
				if tc.connected {
					pad = sampleButtons(padButtons(0).has, tc.buttons.has)
				} else {
					pad = samplePad(keyboard.Gamepad())
				}
				input.read(&g, frameStep, keyboard.KeyPressed, keyboard.KeyDown, pad)
			}
		})
	}
}
