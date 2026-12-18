// Command gotris runs a falling-block game with Turbo Graphics.
package main

import (
	"log"
	"time"

	"github.com/cliffom/turbo-go/graphics"
)

const (
	frameStep     = time.Second / 60
	maxFrameDelta = 100 * time.Millisecond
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

// Ebitengine refreshes the controller only between callbacks. With time to
// spare, return for another sample halfway to the next 60 Hz update. Never
// skip a callback carrying a fresh press from either device.
func (c *frameClock) pollDelay(now time.Time, pad padInput, pressed func(graphics.Key) bool) time.Duration {
	// Before the first frame, next is zero and Sub can return MinInt64.
	// Check the remaining time before subtracting the half-frame interval.
	remaining := c.next.Sub(now)
	if remaining <= frameStep/2 || pad.pressed != 0 || pad.disconnected {
		return 0
	}
	for key := graphics.KeyLeft; key <= graphics.Key9; key++ {
		if pressed(key) {
			return 0
		}
	}
	return remaining - frameStep/2
}

// The engine has already sampled the controller when Animate calls us.
// Handle new presses immediately without pushing back the next regular tick.
func (c *frameClock) controllerFrame(now time.Time, pad padInput) time.Time {
	if pad.pressed == 0 && !pad.disconnected {
		return c.wait()
	}
	if !now.Before(c.next) {
		c.advance(now)
	}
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

func main() {
	screen, err := graphics.New(width, height)
	if err != nil {
		log.Fatal(err)
	}
	g := newGame()
	draw(screen, &g)
	previous := time.Now()
	var clock frameClock
	var pad controller
	var display controllerDisplay
	defer display.update(false)
	var input playerInput
	sounds := make(soundQueue, 8)
	go sounds.run()
	defer close(sounds)
	input.shortcut.onUnlock = func() {
		if !g.muted {
			sounds.play(unlockSound)
		}
	}
	err = screen.Animate(func(in graphics.Input) bool {
		// Animate skips frames while the window is unfocused.
		sampled := time.Now()
		buttons := pad.poll(sampled.Sub(previous) > maxFrameDelta)
		display.update(pad.connected)
		if pad.connected {
			if delay := clock.pollDelay(sampled, buttons, in.KeyPressed); delay > 0 {
				time.Sleep(delay)
				return true
			}
		}
		now := clock.controllerFrame(sampled, buttons)
		dt := min(now.Sub(previous), maxFrameDelta)
		previous = now
		c := input.read(&g, dt, in.KeyPressed, in.KeyDown, buttons)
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
