package main

import (
	"slices"
	"testing"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
)

func TestKeyboardDirectionChange(t *testing.T) {
	g := benchmarkGame(0)
	var input playerInput
	left := func(k graphics.Key) bool { return k == graphics.KeyA }
	right := func(k graphics.Key) bool { return k == graphics.KeyD }
	both := func(k graphics.Key) bool { return left(k) || right(k) }
	if input.read(&g, frameStep, left, left, padInput{}).dx != -1 {
		t.Fatal("missing initial left step")
	}
	if input.read(&g, frameStep, right, both, padInput{}).dx != 1 {
		t.Fatal("pressing D before releasing A should step right immediately")
	}
}

func TestSkyShortcut(t *testing.T) {
	chimes := 0
	shortcut := skyShortcut{onUnlock: func() { chimes++ }}
	press := func(keys ...graphics.Key) bool {
		return shortcut.cycle(func(k graphics.Key) bool { return slices.Contains(keys, k) }, 0, true)
	}
	if press(graphics.KeyB) {
		t.Fatal("B cycled the sky before unlocking")
	}
	for i, key := range []graphics.Key{
		graphics.KeyUp, graphics.KeyUp, graphics.KeyDown, graphics.KeyDown,
		graphics.KeyLeft, graphics.KeyRight, graphics.KeyLeft, graphics.KeyRight,
		graphics.KeyB, graphics.KeyA,
	} {
		if press(key) || press() {
			t.Fatal("entering the code should only unlock the shortcut")
		}
		if i < len(contraCode)-1 && chimes != 0 {
			t.Fatal("chime played before the code was complete")
		}
	}
	if chimes != 1 {
		t.Fatalf("finishing the code played %d chimes, want 1", chimes)
	}
	if !press(graphics.KeyB) || press() || press(graphics.KeyR) || !press(graphics.KeyB) {
		t.Fatal("expected one sky change per B press, including after restart")
	}
	if chimes != 1 {
		t.Fatal("cycling or restarting replayed the unlock chime")
	}
}

func TestSkyShortcutRejectsInterruptedCode(t *testing.T) {
	for _, extra := range [][]graphics.Key{{graphics.KeyX}, {graphics.KeyLeft, graphics.KeyRight}} {
		shortcut := skyShortcut{onUnlock: func() { t.Fatal("interrupted code played the chime") }}
		for i, key := range contraCode {
			if i == 4 {
				shortcut.cycle(func(k graphics.Key) bool { return slices.Contains(extra, k) }, 0, true)
			}
			shortcut.cycle(func(k graphics.Key) bool { return k == key }, 0, true)
		}
		if shortcut.unlocked {
			t.Fatalf("unlocked after extra keys %v", extra)
		}
	}
}

func TestHeldKeyCadence(t *testing.T) {
	for _, tc := range []struct{ delay, interval time.Duration }{
		{horizontalDelay, horizontalRepeat},
		{softDropRepeat, softDropRepeat},
	} {
		k := repeatKey{wait: tc.delay}
		deadline := tc.delay
		for frame := 1; frame <= 120; frame++ {
			elapsed := time.Duration(frame) * frameStep
			want := elapsed >= deadline
			if got := k.repeat(frameStep, tc.interval); got != want {
				t.Fatalf("interval %v, frame %d at %v: repeat = %v, next deadline %v", tc.interval, frame, elapsed, got, deadline)
			}
			if want {
				deadline += tc.interval
			}
		}
	}
}

func TestHeldKeySkipsMissedRepeats(t *testing.T) {
	k := repeatKey{wait: time.Millisecond}
	if !k.repeat(3*horizontalRepeat, horizontalRepeat) || k.wait != time.Millisecond {
		t.Fatalf("expected one repeat and a 1 ms wait, got %v", k.wait)
	}
	if k.repeat(0, horizontalRepeat) {
		t.Fatal("a delayed frame caused an extra repeat")
	}
}
