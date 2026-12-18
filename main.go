// Command gotris runs a falling-block game with Turbo Graphics.
package main

import (
	"log"
	"time"

	"github.com/cliffom/turbo-go/graphics"
)

const (
	frameStep        = time.Second / 60
	maxFrameDelta    = 100 * time.Millisecond
	horizontalDelay  = 175 * time.Millisecond
	horizontalRepeat = 75 * time.Millisecond
	softDropRepeat   = 55 * time.Millisecond
)

// Use absolute deadlines so rendering and display sync count toward the
// budget. After a missed frame (including focus loss), don't replay a burst.
type frameClock struct{ next time.Time }

func (c *frameClock) wait() time.Time {
	time.Sleep(time.Until(c.next))
	now := time.Now()
	c.advance(now)
	return now
}

func (c *frameClock) advance(now time.Time) {
	c.next = c.next.Add(frameStep)
	if !c.next.After(now) {
		c.next = now.Add(frameStep)
	}
}

func (g *game) frame(screen *graphics.Canvas, input controls, dt time.Duration) (bool, gameEvents) {
	before := *g
	events := g.update(input, dt)
	// The canvas retains the last frame between moves.
	before.fall, before.placement = g.fall, g.placement
	if before == *g {
		return false, events
	}
	drawChanges(screen, g, &before)
	return true, events
}

// Repeat held movement keys on a timer so movement feels the same on
// different displays.
type repeatKey struct {
	wait time.Duration
}

func (k *repeatKey) pressed(in graphics.Input, dt, delay, interval time.Duration, keys ...graphics.Key) bool {
	held := false
	for _, key := range keys {
		if in.KeyPressed(key) {
			k.wait = delay
			return true
		}
		held = held || in.KeyDown(key)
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

// Keep the unlock for the lifetime of the window, including restarts.
type skyShortcut struct {
	recent   [len(contraCode)]graphics.Key
	unlocked bool
	onUnlock func()
}

func (s *skyShortcut) cycle(pressed func(graphics.Key) bool) bool {
	if s.unlocked {
		return pressed(graphics.KeyB)
	}
	// Turbo reports new presses together, without ordering simultaneous keys.
	var key graphics.Key
	found := false
	for k := graphics.KeyLeft; k <= graphics.Key9; k++ {
		if !pressed(k) {
			continue
		}
		if found {
			clear(s.recent[:])
			return false
		}
		key, found = k, true
	}
	if found {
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

func main() {
	screen, err := graphics.New(width, height)
	if err != nil {
		log.Fatal(err)
	}
	g := newGame()
	draw(screen, &g)
	previous := time.Now()
	var clock frameClock
	var left, right, down repeatKey
	sounds := make(soundQueue, 8)
	go sounds.run()
	defer close(sounds)
	shortcut := skyShortcut{onUnlock: func() {
		if !g.muted {
			sounds.play(unlockSound)
		}
	}}
	err = screen.Animate(func(in graphics.Input) bool {
		now := clock.wait()
		// Animate skips frames while the window is unfocused.
		dt := min(now.Sub(previous), maxFrameDelta)
		previous = now
		c := controls{
			cycleSky: shortcut.cycle(in.KeyPressed),
			help:     in.KeyPressed(graphics.KeyH),
			mute:     in.KeyPressed(graphics.KeyM),
			start:    in.KeyPressed(graphics.KeyEnter),
			down:     down.pressed(in, dt, softDropRepeat, softDropRepeat, graphics.KeyS, graphics.KeyDown),
			drop:     in.KeyPressed(graphics.KeySpace),
			hold:     in.KeyPressed(graphics.KeyC),
			pause:    in.KeyPressed(graphics.KeyP),
			restart:  in.KeyPressed(graphics.KeyR),
		}
		if in.KeyPressed(graphics.KeyW) || in.KeyPressed(graphics.KeyUp) || in.KeyPressed(graphics.KeyRight) {
			c.rotate = clockwise
		}
		if in.KeyPressed(graphics.KeyZ) || in.KeyPressed(graphics.KeyLeft) {
			c.rotate += counterclockwise
		}
		if left.pressed(in, dt, horizontalDelay, horizontalRepeat, graphics.KeyA) {
			c.dx--
		}
		if right.pressed(in, dt, horizontalDelay, horizontalRepeat, graphics.KeyD) {
			c.dx++
		}
		_, events := g.frame(screen, c, dt)
		if !g.muted {
			sounds.playEvents(events)
		} else if c.mute {
			sounds.stop()
		}
		return true
	})
	if err != nil {
		log.Fatal(err)
	}
}
