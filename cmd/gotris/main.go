// Command gotris runs a falling-block game with Turbo Graphics.
package main

import (
	"log"
	"time"

	graphics "github.com/cliffom/turbo-graphics"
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

func (c *frameClock) advance(now time.Time) {
	c.next = c.next.Add(frameStep)
	if !c.next.After(now) {
		c.next = now.Add(frameStep)
	}
}

func (g *game) frame(screen *graphics.Canvas, input controls, dt time.Duration) (bool, gameEvents) {
	before := *g
	events := g.update(input, dt)
	return g.redrawSince(screen, &before), events
}

func (g *game) redrawSince(screen *graphics.Canvas, before *game) bool {
	// The canvas retains the last frame between moves.
	before.fall, before.placement = g.fall, g.placement
	if *before == *g {
		return false
	}
	drawChanges(screen, g, before)
	return true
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
	err = screen.AnimateWithOptions(func(in graphics.Input) bool {
		pad := in.Gamepad()
		display.update(pad.Connected())
		buttons := samplePad(pad)
		now := clock.wait()
		dt := min(now.Sub(previous), maxFrameDelta)
		previous = now
		c := input.read(&g, dt, in.KeyPressed, in.KeyDown, buttons)
		c.interrupted = in.Interrupted()
		_, events := g.frame(screen, c, dt)
		if !g.muted {
			sounds.playEvents(events)
		} else if c.mute {
			sounds.stop()
		}
		return true
	}, graphics.WindowOptions{Title: "Gotris"})
	if err != nil {
		log.Fatal(err)
	}
}
