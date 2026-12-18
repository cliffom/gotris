package main

import (
	"runtime"
	"testing"
	"testing/synctest"
	"time"

	"github.com/cliffom/turbo-go/graphics"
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
		time.Sleep(maxFrameDelta)
		synctest.Wait()
		if !ebiten.IsVsyncEnabled() {
			t.Fatal("background rendering left uncapped")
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

func TestControllerPressKeepsFrameDeadline(t *testing.T) {
	start := time.Unix(0, 0)
	deadline := start.Add(frameStep)
	clock := frameClock{next: deadline}
	press := padInput{pressed: padLeft, held: padLeft}
	for i, in := range []padInput{press, {pressed: padA}, {pressed: padUp}, {disconnected: true}} {
		at := start.Add(time.Duration(i+1) * time.Millisecond)
		if got := clock.controllerFrame(at, in); got != at || clock.next != deadline {
			t.Fatalf("early input %d waited or moved the deadline", i)
		}
	}
	if got := clock.controllerFrame(deadline, press); got != deadline || clock.next != deadline.Add(frameStep) {
		t.Fatal("a press on the deadline should consume one regular tick")
	}
	late := deadline.Add(time.Second)
	clock.controllerFrame(late, press)
	if clock.next != late.Add(frameStep) {
		t.Fatal("late input should skip missed frames")
	}
}

func TestControllerBindings(t *testing.T) {
	for _, tc := range []struct {
		button ebiten.StandardGamepadButton
		want   controls
	}{
		{ebiten.StandardGamepadButtonLeftLeft, controls{dx: -1}},
		{ebiten.StandardGamepadButtonLeftRight, controls{dx: 1}},
		{ebiten.StandardGamepadButtonLeftBottom, controls{down: true}},
		{ebiten.StandardGamepadButtonLeftTop, controls{drop: true}},
		{ebiten.StandardGamepadButtonRightBottom, controls{rotate: clockwise}},
		{ebiten.StandardGamepadButtonRightRight, controls{rotate: counterclockwise}},
		{ebiten.StandardGamepadButtonRightLeft, controls{mute: true}},
		{ebiten.StandardGamepadButtonRightTop, controls{restart: true}},
		{ebiten.StandardGamepadButtonFrontTopLeft, controls{hold: true}},
		{ebiten.StandardGamepadButtonFrontTopRight, controls{hold: true}},
		{ebiten.StandardGamepadButtonCenterLeft, controls{help: true}},
		{ebiten.StandardGamepadButtonCenterRight, controls{pause: true}},
		{ebiten.StandardGamepadButtonFrontBottomRight, controls{}},
	} {
		var input playerInput
		g := benchmarkGame(0)
		b := padButtons(1) << tc.button
		got := input.read(&g, frameStep, noKey, noKey, padInput{pressed: b, held: b})
		if got != tc.want {
			t.Errorf("button %d: got %+v, want %+v", tc.button, got, tc.want)
		}
	}
}

func TestControllerHotPlug(t *testing.T) {
	var pad controller
	var input playerInput
	g := newGame()
	ids := []ebiten.GamepadID{0}
	buttons := map[ebiten.GamepadID]padButtons{1: padY | padUp}
	mapped := func(id ebiten.GamepadID) bool { return id != 0 }
	read := func(id ebiten.GamepadID) padButtons { return buttons[id] }
	step := func(resync bool) gameEvents {
		in := pad.sample(ids, mapped, read, resync)
		return g.update(input.read(&g, frameStep, noKey, noKey, in), frameStep)
	}
	step(false)
	if pad.connected {
		t.Fatal("accepted an unmapped controller")
	}
	ids = append(ids, 1)
	if step(false) != (gameEvents{}) || !pad.connected {
		t.Fatal("buttons held on connection should be ignored")
	}
	buttons[1] = 0
	step(false)
	buttons[1] = padStart
	if !step(false).started || step(false).paused {
		t.Fatal("holding Start should start once")
	}
	ids = []ebiten.GamepadID{2, 1}
	buttons[2] = padY
	buttons[1] = padUp
	if step(true).hardDropped || step(false).hardDropped || pad.id != 1 {
		t.Fatal("unexpected drop or device switch after focus gap")
	}
	buttons[1] = 0
	step(false)
	buttons[1] = padUp
	if !step(false).hardDropped || step(false).hardDropped {
		t.Fatal("hard drop must fire once per press")
	}
	ids = []ebiten.GamepadID{2}
	if !step(false).paused || !g.paused {
		t.Fatal("losing active controller should pause")
	}
	if step(false).restarted || !g.paused || pad.id != 2 {
		t.Fatal("replacement controller should start neutral")
	}
	buttons[2] = 0
	step(false)
	buttons[2] = padStart
	if !step(false).resumed {
		t.Fatal("new controller failed to resume")
	}
	buttons[2] = 0
	step(false)
	buttons[2] = padStart
	step(false)
	ids = nil
	if step(false).resumed || !g.paused {
		t.Fatal("disconnect must not unpause")
	}
}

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
	mute := func(k graphics.Key) bool { return k == graphics.KeyM }
	left := func(k graphics.Key) bool { return k == graphics.KeyA }
	disconnect := padInput{disconnected: true}
	input.read(&g, frameStep, noKey, noKey, padInput{pressed: padA, held: padA})
	input.read(&g, frameStep, mute, mute, padInput{})
	if !input.read(&g, frameStep, noKey, noKey, disconnect).pause {
		t.Error("keyboard mute disabled controller disconnect pause")
	}
	input.read(&g, frameStep, left, left, padInput{})
	input.read(&g, frameStep, noKey, noKey, padInput{pressed: padX, held: padX})
	if input.read(&g, frameStep, noKey, noKey, disconnect).pause {
		t.Error("controller mute interrupted keyboard play on disconnect")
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

func TestControllerPollDelay(t *testing.T) {
	now := time.Unix(0, 0)
	var clock frameClock
	if delay := clock.pollDelay(now, padInput{}, noKey); delay != 0 {
		t.Fatalf("controller connected at launch delayed the first frame by %v", delay)
	}
	clock.advance(now)
	if clock.pollDelay(now, padInput{held: padLeft}, noKey) != frameStep/2 {
		t.Fatal("expected an extra sample while holding the D-pad")
	}
	key := func(k graphics.Key) bool { return k == graphics.KeyM }
	if clock.pollDelay(now, padInput{}, key) != 0 ||
		clock.pollDelay(now, padInput{pressed: padA}, noKey) != 0 ||
		clock.pollDelay(now, padInput{disconnected: true}, noKey) != 0 ||
		clock.pollDelay(now.Add(frameStep/2), padInput{}, noKey) != 0 {
		t.Fatal("extra polling must not defer a press, disconnect or scheduled update")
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

// Supply standard button snapshots without opening a window. This measures
// device selection, press detection, repeat timers and keyboard merging.
func BenchmarkControllerInput(b *testing.B) {
	var keyboard graphics.Input
	mapped := func(ebiten.GamepadID) bool { return true }
	for _, tc := range []struct {
		name    string
		ids     []ebiten.GamepadID
		buttons padButtons
	}{
		{"Disconnected", nil, 0},
		{"Idle", []ebiten.GamepadID{0}, 0},
		{"Moving", []ebiten.GamepadID{0}, padLeft | padDown},
	} {
		b.Run(tc.name, func(b *testing.B) {
			var input playerInput
			var p controller
			g := benchmarkGame(0)
			var held padButtons
			read := func(ebiten.GamepadID) padButtons { return held }
			p.sample(tc.ids, mapped, read, false)
			held = tc.buttons
			for b.Loop() {
				pad := p.sample(tc.ids, mapped, read, false)
				input.read(&g, frameStep, keyboard.KeyPressed, keyboard.KeyDown, pad)
			}
		})
	}
}
