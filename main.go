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

func (g *game) frame(screen *graphics.Canvas, input controls, dt time.Duration) bool {
	before := *g
	g.update(input, dt)
	// The canvas retains the last frame between moves.
	before.fall, before.placement = g.fall, g.placement
	if before == *g {
		return false
	}
	drawChanges(screen, g, &before)
	return true
}

// Turbo Graphics reports physical key states. Repeat held arrows on a timer
// so movement feels the same on different displays.
type repeatKey struct {
	wait time.Duration
}

func (k *repeatKey) pressed(in graphics.Input, key graphics.Key, dt, delay, interval time.Duration) bool {
	if in.KeyPressed(key) {
		k.wait = delay
		return true
	}
	if !in.KeyDown(key) {
		return false
	}
	return k.repeat(dt, interval)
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

func main() {
	screen, err := graphics.New(width, height)
	if err != nil {
		log.Fatal(err)
	}
	g := newGame()
	backdrop(screen)
	draw(screen, &g)
	previous := time.Now()
	var clock frameClock
	var left, right, down repeatKey
	err = screen.Animate(func(in graphics.Input) bool {
		now := clock.wait()
		// Animate skips frames while the window is unfocused.
		dt := min(now.Sub(previous), maxFrameDelta)
		previous = now
		c := controls{
			start:   in.KeyPressed(graphics.KeyEnter),
			down:    down.pressed(in, graphics.KeyDown, dt, softDropRepeat, softDropRepeat),
			drop:    in.KeyPressed(graphics.KeySpace),
			hold:    in.KeyPressed(graphics.KeyC),
			pause:   in.KeyPressed(graphics.KeyP),
			restart: in.KeyPressed(graphics.KeyR),
		}
		if in.KeyPressed(graphics.KeyUp) || in.KeyPressed(graphics.KeyX) {
			c.rotate = clockwise
		}
		if in.KeyPressed(graphics.KeyZ) {
			c.rotate += counterclockwise
		}
		if left.pressed(in, graphics.KeyLeft, dt, horizontalDelay, horizontalRepeat) {
			c.dx--
		}
		if right.pressed(in, graphics.KeyRight, dt, horizontalDelay, horizontalRepeat) {
			c.dx++
		}
		g.frame(screen, c, dt)
		return true
	})
	if err != nil {
		log.Fatal(err)
	}
}
