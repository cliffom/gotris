package main

import (
	"time"

	graphics "github.com/cliffom/turbo-graphics"
)

const (
	horizontalDelay  = 175 * time.Millisecond
	horizontalRepeat = 75 * time.Millisecond
	softDropRepeat   = 55 * time.Millisecond

	// Allow the D-pad more time to return to neutral after a tap.
	// The first step is immediate and repeats use the keyboard rate.
	padHorizontalDelay = 240 * time.Millisecond
)

// Repeat held movement keys on a timer so movement feels the same on
// different displays.
type repeatKey struct {
	wait time.Duration
}

func (k *repeatKey) fire(pressed, held bool, dt, delay, interval time.Duration) bool {
	if pressed {
		k.wait = delay
		return true
	}
	return held && k.repeat(dt, interval)
}

func (k *repeatKey) repeat(dt, interval time.Duration) bool {
	k.wait -= dt
	if k.wait > 0 {
		return false
	}
	// Keep fractional frames so a 75 ms interval stays 75 ms on average.
	// Skip any missed repeats after a stall.
	k.wait = interval + k.wait%interval
	return true
}

var contraCode = [...]graphics.Key{
	graphics.KeyUp, graphics.KeyUp, graphics.KeyDown, graphics.KeyDown,
	graphics.KeyLeft, graphics.KeyRight, graphics.KeyLeft, graphics.KeyRight,
	graphics.KeyB, graphics.KeyA,
}

var codeButtons = map[padButtons]graphics.Key{
	padUp: graphics.KeyUp, padDown: graphics.KeyDown,
	padLeft: graphics.KeyLeft, padRight: graphics.KeyRight,
	padB: graphics.KeyB, padA: graphics.KeyA,
}

// Keep the unlock for the lifetime of the window, including restarts.
type skyShortcut struct {
	recent   [len(contraCode)]graphics.Key
	fromPad  bool
	unlocked bool
	onUnlock func()
}

func (s *skyShortcut) cycle(pressed func(graphics.Key) bool, buttons padButtons, playing bool) bool {
	if s.unlocked {
		// Keep B available for counterclockwise turns during play.
		return pressed(graphics.KeyB) || buttons&padRT != 0 || (!playing && buttons&padB != 0)
	}
	// Turbo reports new presses together, without ordering simultaneous keys.
	var key graphics.Key
	found := false
	for k := graphics.KeyLeft; k <= graphics.Key9; k++ {
		if !pressed(k) {
			continue
		}
		if found || buttons != 0 {
			clear(s.recent[:])
			return false
		}
		key, found = k, true
	}
	if buttons != 0 {
		// A chord or an unrelated button interrupts the sequence.
		key, found = codeButtons[buttons]
		if !found {
			clear(s.recent[:])
			return false
		}
	}
	if found {
		if s.fromPad != (buttons != 0) {
			clear(s.recent[:])
			s.fromPad = buttons != 0
		}
		copy(s.recent[:], s.recent[1:])
		s.recent[len(s.recent)-1] = key
		if s.recent == contraCode {
			s.unlocked = true
			if s.onUnlock != nil {
				s.onUnlock()
			}
		}
	}
	return false
}

type playerInput struct {
	left, right, down repeatKey
	shortcut          skyShortcut
	usingPad          bool
}

// Merge inputs before applying repeat timers so one action can only fire
// once per frame, even when both devices request it.
func (p *playerInput) read(g *game, dt time.Duration, pressed, held func(graphics.Key) bool, pad padInput) controls {
	playing := !g.ready && !g.paused && !g.help && !g.over
	autoPause := pad.disconnected && p.usingPad && playing
	if pad.disconnected {
		p.usingPad = false
		if p.shortcut.fromPad {
			clear(p.shortcut.recent[:])
		}
	}
	b := pad.pressed
	start := b&padStart != 0
	c := controls{
		cycleSky: p.shortcut.cycle(pressed, b, playing),
		help:     pressed(graphics.KeyH) || b&padBack != 0,
		mute:     pressed(graphics.KeyM) || b&padX != 0,
		start:    pressed(graphics.KeyEnter) || g.ready && start,
		drop:     pressed(graphics.KeySpace) || b&padUp != 0,
		hold:     pressed(graphics.KeyC) || b&(padLB|padRB) != 0,
		pause:    pressed(graphics.KeyP) || !g.ready && start || autoPause,
		restart:  pressed(graphics.KeyR) || b&padY != 0,
	}
	if pressed(graphics.KeyW) || pressed(graphics.KeyUp) || pressed(graphics.KeyRight) || b&padA != 0 {
		c.rotate = clockwise
	}
	if pressed(graphics.KeyZ) || pressed(graphics.KeyLeft) || b&padB != 0 {
		c.rotate += counterclockwise
	}
	c.down = p.down.fire(
		pressed(graphics.KeyS) || pressed(graphics.KeyDown) || b&padDown != 0,
		held(graphics.KeyS) || held(graphics.KeyDown) || pad.held&padDown != 0,
		dt, softDropRepeat, softDropRepeat)
	left := held(graphics.KeyA) || pad.held&padLeft != 0
	right := held(graphics.KeyD) || pad.held&padRight != 0
	delay := horizontalDelay
	if b&(padLeft|padRight) != 0 {
		delay = padHorizontalDelay
	}
	if p.left.fire(pressed(graphics.KeyA) || b&padLeft != 0, left, dt, delay, horizontalRepeat) {
		c.dx--
	}
	if p.right.fire(pressed(graphics.KeyD) || b&padRight != 0, right, dt, delay, horizontalRepeat) {
		c.dx++
	}
	// Cancel conflicting D-pad input, but allow overlapping A/D key strokes.
	if left && right && pad.held&(padLeft|padRight) != 0 {
		c.dx = 0
	}

	// Base disconnect pause on the last device used to play. Toggling
	// mute, help or the background doesn't switch the active device.
	if c.start || c.pause {
		p.usingPad = start
	} else if playing && (c.dx != 0 || c.down || c.rotate != 0 || c.drop || c.hold) {
		// A tap buffered between ticks can already be released.
		movement := b | pad.held
		p.usingPad = b&(padA|padB|padUp|padLB|padRB) != 0 ||
			c.dx != 0 && movement&(padLeft|padRight) != 0 ||
			c.down && movement&padDown != 0
	}
	return c
}
